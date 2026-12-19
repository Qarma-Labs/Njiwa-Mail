// Kiswahili for the setup journey and host discovery. Keys are the exact English
// text passed to phrase(), including the server's step details and reasons.
// Needs a native-speaker review, like the rest of the Kiswahili.
export const swSetup: Record<string, string> = {
  "Continue to connect mail server": "Endelea kuunganisha seva ya barua",
  "Scan this server": "Chunguza seva hii",
  "Scanning server…": "Inachunguza seva…",
  "Scan recorded. The setup steps have been updated.":
    "Uchunguzi umehifadhiwa. Hatua za usanidi zimesasishwa.",
  "Some checks could not be completed": "Baadhi ya ukaguzi haukuweza kukamilishwa",
  "Before you continue": "Kabla ya kuendelea",
  "Go to this step": "Nenda kwenye hatua hii",
  "Mail ports in use": "Milango ya barua inayotumika",
  "Mail servers Njiwa-Mail can connect to": "Seva za barua ambazo Njiwa-Mail inaweza kuunganisha",
  "Mail services": "Huduma za barua",
  "Not possible on this server: it already runs a mail service or cannot run one. The installer will refuse and change nothing.":
    "Haiwezekani kwenye seva hii: tayari inaendesha huduma ya barua au haiwezi kuendesha moja. Kisakinishi kitakataa na hakitabadilisha chochote.",
  "Nothing on this server is changed or replaced.":
    "Hakuna kitu kwenye seva hii kinachobadilishwa wala kuondolewa.",
  Recommended: "Inapendekezwa",
  "Recommended for this server": "Inapendekezwa kwa seva hii",
  "Run the read-only scan on the server so Njiwa-Mail can recommend a delivery mode. It changes nothing.":
    "Endesha uchunguzi wa kusoma tu kwenye seva ili Njiwa-Mail ipendekeze njia ya kutuma. Haubadilishi chochote.",
  Scanned: "Ilichunguzwa",
  Server: "Seva",
  "Settings filled in. Enter the mailbox login, save, then test.":
    "Mipangilio imejazwa. Weka kuingia kwa sanduku la barua, hifadhi, kisha jaribu.",
  "Setup is complete.": "Usanidi umekamilika.",
  Step: "Hatua",
  "Use these settings": "Tumia mipangilio hii",
  "What is on this server": "Kilichopo kwenye seva hii",
  "Why Njiwa-Mail will not install its own mail server here":
    "Kwa nini Njiwa-Mail haitasakinisha seva yake ya barua hapa",
  "You can stop at any point and continue later, from any device.":
    "Unaweza kusimama wakati wowote na kuendelea baadaye, kutoka kifaa chochote.",
  "in use": "inatumika",
  "none found": "hakuna kilichopatikana",
  of: "kati ya",
  // Step titles and states.
  "Install Njiwa-Mail": "Sakinisha Njiwa-Mail",
  "Detect what is already on the server": "Gundua kilichopo tayari kwenye seva",
  "Choose how mail is sent": "Chagua jinsi barua zinavyotumwa",
  "Connect the mail server": "Unganisha seva ya barua",
  "Add and verify a sending domain": "Ongeza na thibitisha kikoa cha kutuma",
  "Publish the DNS records": "Chapisha rekodi za DNS",
  "Create a sender address": "Unda anwani ya mtumaji",
  "Create an API key": "Unda ufunguo wa API",
  "Send a test email": "Tuma barua pepe ya majaribio",
  "Open the dashboard": "Fungua dashibodi",
  Done: "Imekamilika",
  "To do": "Inasubiri",
  Skipped: "Imerukwa",
  // Server details shown in the steps.
  "The API and dashboard are running.": "API na dashibodi zinafanya kazi.",
  "Run the read-only scan on the server. It finds mail servers (Mailcow, Postfix, Exim), busy ports, proxies and certificates, and changes nothing.":
    "Endesha uchunguzi wa kusoma tu kwenye seva. Unatafuta seva za barua (Mailcow, Postfix, Exim), milango inayotumika, proksi na vyeti, na haubadilishi chochote.",
  "The server was scanned; the recommendation is shown below.":
    "Seva imechunguzwa; pendekezo linaonyeshwa hapa chini.",
  "Choose a delivery mode first.": "Chagua njia ya kutuma kwanza.",
  "Delivery is configured and its checks pass.": "Utumaji umesanidiwa na ukaguzi wake umepita.",
  "Create a project first (Projects page).": "Unda mradi kwanza (ukurasa wa Miradi).",
  "Add your domain and publish its ownership TXT record.":
    "Ongeza kikoa chako na uchapishe rekodi yake ya TXT ya umiliki.",
  "A sending domain is verified and claimed by this project.":
    "Kikoa cha kutuma kimethibitishwa na kinamilikiwa na mradi huu.",
  "SPF, DKIM and DMARC pass.": "SPF, DKIM na DMARC zimepita.",
  "Add a Live sender on the verified domain (for example noreply@your-domain).":
    "Ongeza mtumaji wa Live kwenye kikoa kilichothibitishwa (kwa mfano noreply@kikoa-chako).",
  "A Live sender address exists.": "Anwani ya mtumaji wa Live ipo.",
  "Create a Live API key for your application.": "Unda ufunguo wa API wa Live kwa programu yako.",
  "A Live API key exists.": "Ufunguo wa API wa Live upo.",
  "Finish the steps above.": "Kamilisha hatua zilizo juu.",
  "Setup is complete. Messages, delivery evidence and analytics are on the dashboard.":
    "Usanidi umekamilika. Ujumbe, ushahidi wa utumaji na takwimu ziko kwenye dashibodi.",
  "You were signed out. This happens when the session expires, or after a change to the password, role, operator access or two-step sign-in of this account, or a sign-in with a recovery code.":
    "Umetolewa. Hii hutokea muda wa kikao unapoisha, au baada ya kubadilisha nenosiri, jukumu, ruhusa ya mwendeshaji au uthibitishaji wa hatua mbili wa akaunti hii, au kuingia kwa msimbo wa kurejesha.",
  "Steps 5 to 9 are for project": "Hatua 5 hadi 9 ni za mradi",
  "Auto-detect from server": "Tambua kiotomatiki kutoka kwa seva",
  "Checking server…": "Inakagua seva…",
  "Connect the host agent once on your VPS to scan this server, run host checks, and install Postfix + OpenDKIM from the dashboard:":
    "Unganisha wakala wa seva mara moja kwenye VPS yako ili kuchanganua seva hii, kufanya ukaguzi wa seva, na kusakinisha Postfix + OpenDKIM kutoka kwenye dashibodi:",
  "Connect your VPS host agent (one command)": "Unganisha wakala wa seva ya VPS (amri moja)",
  "Connect the host agent on your VPS first": "Unganisha wakala wa seva kwenye VPS yako kwanza",
  "Enable dashboard installation on your host agent":
    "Washa usakinishaji wa dashibodi kwenye wakala wa seva yako",
  "Host agent connected": "Wakala wa seva ameunganishwa",
  "Host agent not connected": "Wakala wa seva hajaunganishwa",
  "Mail hostname (optional)": "Jina la seva ya barua (si lazima)",
  "Open Mail host installer": "Fungua kisakinishaji cha seva ya barua",
  "Or run a read-only scan without installing the host agent:":
    "Au endesha uchanganuzi wa kusoma tu bila kusakinisha wakala wa seva:",
  "Or run the host check manually via SSH": "Au endesha ukaguzi wa seva kwa mkono kupitia SSH",
  "Re-check connection": "Kagua muunganisho tena",
  "Run server check": "Endesha ukaguzi wa seva",
  "Run this once as root inside your Njiwa-Mail folder on the VPS. It connects the host agent so you can scan, run server checks, and install Postfix + OpenDKIM directly from this dashboard:":
    "Endesha hii mara moja kama root ndani ya folda yako ya Njiwa-Mail kwenye VPS. Inaunganisha wakala wa seva ili uweze kuchanganua, kufanya ukaguzi wa seva, na kusakinisha Postfix + OpenDKIM moja kwa moja kutoka kwenye dashibodi hii:",
  "Run this single command as root inside your Njiwa-Mail folder on the VPS, then click Re-check:":
    "Endesha amri hii moja kama root ndani ya folda yako ya Njiwa-Mail kwenye VPS, kisha bofya Kagua muunganisho tena:",
  "Sending IP (optional)": "IP ya kutuma (si lazima)",
  "The host agent is in queue-only mode. To enable one-click installation from the dashboard, re-run:":
    "Wakala wa seva yuko katika hali ya foleni pekee. Ili kuwezesha usakinishaji wa kubofya mara moja kutoka kwenye dashibodi, endesha tena:",
  // Interactive Mail Host Setup Wizard
  "Activate live delivery": "Washa utumaji wa moja kwa moja",
  "Activating…": "Inawasha…",
  "Connection test passed. You can now activate live delivery.":
    "Jaribio la muunganisho limefaulu. Sasa unaweza kuwasha utumaji wa moja kwa moja.",
  Digest: "Muhtasari",
  "FQDN with an A record and PTR pointing to this VPS (or leave empty for MAIL_HOSTNAME).":
    "FQDN yenye rekodi ya A na PTR zinazoelekeza kwenye VPS hii (au acha tupu kutumia MAIL_HOSTNAME).",
  "Installation plan ready": "Mpango wa usakinishaji uko tayari",
  "Installer stages": "Hatua za kisakinishaji",
  "Interactive mail server provisioning for this VPS: preflight checks, reviewable plan, live Postfix + OpenDKIM installation, DNS setup, and one-click activation.":
    "Usanidi shirikishi wa seva ya barua kwa VPS hii: ukaguzi wa awali, mpango wa kukagua, usakinishaji wa moja kwa moja wa Postfix + OpenDKIM, usanidi wa DNS, na uwashaji wa kubofya mara moja.",
  "Live host output": "Matokeo ya moja kwa moja ya seva",
  "Live server preflight checks": "Ukaguzi wa awali wa moja kwa moja wa seva",
  "Managed mail server is now active for live delivery.":
    "Seva ya barua inayosimamiwa sasa inafanya kazi kwa utumaji wa moja kwa moja.",
  "Plan ready — review and approve below.": "Mpango uko tayari — kagua na uidhinishe hapa chini.",
  "Planning…": "Inapanga…",
  "Postfix & OpenDKIM installed on your VPS": "Postfix na OpenDKIM zimesakinishwa kwenye VPS yako",
  "Return-Path domain for bounce processing (optional).":
    "Kikoa cha Return-Path kwa uchakataji wa barua zilizorudishwa (si lazima).",
  "Show manual SSH commands (only needed if the host agent is offline)":
    "Onyesha amri za SSH za mkono (zinahitajika tu ikiwa wakala wa seva hayuko mtandaoni)",
  "Use suggested:": "Tumia pendekezo:",
  "Verify these DNS records for your mail host:":
    "Thibitisha rekodi hizi za DNS kwa seva yako ya barua:",
  "Waiting for host output…": "Inasubiri matokeo ya seva…",
  // Wizard stages, stack preview, and live install phases
  "Server & preflight": "Seva na ukaguzi",
  "Configure host": "Sanidi seva",
  "Plan & install": "Panga na sakinisha",
  "DNS & activate": "DNS na uwashaji",
  "Host agent ready": "Wakala wa seva yuko tayari",
  "Host agent (install disabled)": "Wakala wa seva (usakinishaji umezimwa)",
  "Host agent offline": "Wakala wa seva hayuko mtandaoni",
  "Postfix MTA": "Postfix MTA",
  "Outbound SMTP & mTLS submission": "SMTP ya kutuma na uwasilishaji wa mTLS",
  OpenDKIM: "OpenDKIM",
  "2048-bit RSA signing per domain": "Usaini wa RSA biti 2048 kwa kila kikoa",
  "Mutual TLS": "TLS ya pande zote",
  "Dedicated CA & client cert": "CA maalum na cheti cha mteja",
  "Firewall & backup": "Ngome na nakala rudufu",
  "nftables lock + 1-click rollback": "Kufuli ya nftables na kurejesha kwa kubofya mara moja",
  "Stop managed services": "Simamisha huduma zinazosimamiwa",
  "Restore backups & firewall": "Rejesha nakala rudufu na ngome",
  "Verify host state": "Thibitisha hali ya seva",
  "Refresh package index & dry-run": "Sasisha orodha ya vifurushi na majaribio",
  "Install Postfix & OpenDKIM": "Sakinisha Postfix na OpenDKIM",
  "Build lookup maps, DKIM & mTLS certs": "Jenga ramani, DKIM na vyeti vya mTLS",
  "Validate config & nftables firewall": "Thibitisha usanidi na ngome ya nftables",
  "Start & verify mail services": "Anzisha na thibitisha huduma za barua",
  // Guided first-run setup shortcuts
  "Choose how this installation sends email": "Chagua jinsi usakinishaji huu unavyotuma barua pepe",
  "New VPS with no mail server? Njiwa-Mail installs Postfix + OpenDKIM for you:":
    "VPS mpya bila seva ya barua? Njiwa-Mail inakusakinishia Postfix + OpenDKIM:",
  "Open VPS mail installer": "Fungua kisakinishaji cha barua cha VPS",
  "Opening…": "Inafungua…",
  "Set up mail server on this VPS": "Sanidi seva ya barua kwenye VPS hii",
  "Start by picking whether Njiwa-Mail should install Postfix + OpenDKIM on this VPS or connect to a mail server you already operate.":
    "Anza kwa kuchagua iwapo Njiwa-Mail isakinishe Postfix + OpenDKIM kwenye VPS hii au iunganishe na seva ya barua unayotumia tayari.",
  "Starting setup…": "Inaanza usanidi…",
};
