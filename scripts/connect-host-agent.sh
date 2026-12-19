#!/bin/sh
# One-command VPS host-agent setup for Njiwa-Mail ("Send from my VPS").
#
# Run as root from your Njiwa-Mail directory (where compose.yaml and .env live):
#   sudo sh scripts/connect-host-agent.sh
#
# What it does (idempotent — safe to re-run):
#   1. Extracts /usr/local/bin/njiwa-mail from the njiwa-mail Docker image.
#   2. Creates /etc/njiwa-mail/mta-agent.token and /etc/njiwa-mail/env from .env.
#   3. Installs and starts njiwa-mail-mta-agent.service (with -allow-install
#      enabled so the dashboard can scan, run preflight, and install Postfix +
#      OpenDKIM after you review and approve the plan). Pass --queue-only to
#      disable dashboard installation.
#   4. Adds MTA_AGENT_TOKEN to .env and restarts Docker Compose with
#      compose.mta-agent.yaml so the API connects to the Unix socket.
#   5. Runs a read-only server discovery scan so the dashboard updates at once.
set -eu

ALLOW_INSTALL=1
for arg in "$@"; do
	case "$arg" in
	--queue-only) ALLOW_INSTALL=0 ;;
	--allow-install) ALLOW_INSTALL=1 ;;
	-h|--help)
		echo "Usage: sudo sh scripts/connect-host-agent.sh [--allow-install | --queue-only]"
		exit 0
		;;
	*)
		echo "Unknown option: $arg" >&2
		exit 2
		;;
	esac
done

if [ "$(id -u)" -ne 0 ]; then
	echo "Please run as root: sudo sh scripts/connect-host-agent.sh" >&2
	exit 1
fi
if [ ! -f .env ] || [ ! -f compose.yaml ]; then
	echo "Run this script from your Njiwa-Mail directory (where compose.yaml and .env live)." >&2
	exit 1
fi
if ! command -v docker >/dev/null 2>&1; then
	echo "Docker is required on this host." >&2
	exit 1
fi
if ! command -v systemctl >/dev/null 2>&1; then
	echo "systemd (systemctl) is required to run the host agent." >&2
	exit 1
fi

IMAGE=${NJIWA_IMAGE:-njiwa-mail:local}
if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
	echo "Image $IMAGE not found locally — building it first..."
	docker build -t "$IMAGE" .
fi

env_get() {
	sed -n "s/^$1=//p" .env | tail -1
}

env_set() {
	key="$1"
	val="$2"
	tmp=$(mktemp)
	grep -v "^${key}=" .env > "$tmp" || true
	printf '%s=%s\n' "$key" "$val" >> "$tmp"
	mv "$tmp" .env
	chmod 600 .env 2>/dev/null || true
}

urlencode() {
	printf '%s' "$1" | od -An -tx1 -v | tr -d ' \n' | sed 's/../%&/g'
}

echo "[1/5] Installing /usr/local/bin/njiwa-mail from $IMAGE..."
cid=$(docker create "$IMAGE")
trap 'docker rm -f "$cid" >/dev/null 2>&1 || true' EXIT
docker cp "$cid:/usr/local/bin/njiwa-mail" /usr/local/bin/njiwa-mail.new
chmod 0755 /usr/local/bin/njiwa-mail.new
mv /usr/local/bin/njiwa-mail.new /usr/local/bin/njiwa-mail
docker rm -f "$cid" >/dev/null 2>&1 || true
trap - EXIT

echo "[2/5] Preparing /etc/njiwa-mail credentials and environment..."
install -d -m 0755 /etc/njiwa-mail
if [ ! -s /etc/njiwa-mail/mta-agent.token ]; then
	openssl rand -base64 36 > /etc/njiwa-mail/mta-agent.token
	chmod 0600 /etc/njiwa-mail/mta-agent.token
fi
TOKEN=$(tr -d '\r\n' < /etc/njiwa-mail/mta-agent.token)

PW=$(env_get POSTGRES_PASSWORD)
DBIP=$(env_get NJIWA_DB_IP)
ENC=$(env_get ENCRYPTION_KEY)
HMAC=$(env_get HMAC_KEY)
MHOST=$(env_get MAIL_HOSTNAME)
OIP=$(env_get OUTBOUND_IP)
BOUNCE=$(env_get BOUNCE_ADDRESS)

if [ -z "$PW" ] || [ -z "$ENC" ] || [ -z "$HMAC" ]; then
	echo "POSTGRES_PASSWORD, ENCRYPTION_KEY, and HMAC_KEY must be set in .env." >&2
	exit 1
fi

{
	printf 'DATABASE_URL=postgres://mail:%s@%s:5432/mail?sslmode=disable\n' "$(urlencode "$PW")" "${DBIP:-172.30.0.10}"
	printf 'ENCRYPTION_KEY=%s\n' "$ENC"
	printf 'HMAC_KEY=%s\n' "$HMAC"
	[ -n "$MHOST" ] && printf 'MAIL_HOSTNAME=%s\n' "$MHOST"
	[ -n "$OIP" ] && printf 'OUTBOUND_IP=%s\n' "$OIP"
	[ -n "$BOUNCE" ] && printf 'BOUNCE_ADDRESS=%s\n' "$BOUNCE"
} > /etc/njiwa-mail/env
chmod 0600 /etc/njiwa-mail/env

echo "[3/5] Installing and starting njiwa-mail-mta-agent.service..."
install -m 0644 deploy/njiwa-mail-mta-agent.service /etc/systemd/system/njiwa-mail-mta-agent.service
if [ "$ALLOW_INSTALL" = "1" ]; then
	install -D -m 0644 deploy/njiwa-mail-mta-agent.allow-install.conf \
		/etc/systemd/system/njiwa-mail-mta-agent.service.d/allow-install.conf
else
	rm -f /etc/systemd/system/njiwa-mail-mta-agent.service.d/allow-install.conf
fi
systemctl daemon-reload
systemctl enable --now njiwa-mail-mta-agent
systemctl restart njiwa-mail-mta-agent

ok=""
for i in $(seq 1 20); do
	if [ -S /run/njiwa-mail/mta-agent.sock ]; then
		ok=1
		break
	fi
	sleep 0.5
done
if [ -z "$ok" ]; then
	echo "Host agent socket /run/njiwa-mail/mta-agent.sock did not appear. Check: journalctl -u njiwa-mail-mta-agent -n 40" >&2
	exit 1
fi

echo "[4/5] Connecting Njiwa-Mail API container to the host agent..."
env_set MTA_AGENT_TOKEN "$TOKEN"
if [ -z "$(env_get INBOUND_ALLOWED_SOURCES)" ]; then
	env_set INBOUND_ALLOWED_SOURCES "172.30.0.1"
fi
if [ -n "$(env_get INBOUND_DOMAIN)$(env_get BOUNCE_ADDRESS)$(env_get IMAP_HOST)" ]; then
	docker compose -f compose.yaml -f compose.mta-agent.yaml --profile inbound up -d
else
	docker compose -f compose.yaml -f compose.mta-agent.yaml up -d
fi

echo "[5/5] Recording initial read-only server scan..."
sh -c 'set -a; . /etc/njiwa-mail/env; /usr/local/bin/njiwa-mail discover -record' || true

echo ""
echo "Host agent connected."
echo "Reload your Njiwa-Mail dashboard -> Delivery infrastructure (or Admin -> Mail host)"
echo "to run the server check and install Postfix + OpenDKIM from the browser."
