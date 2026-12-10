-- 0049: one agent per project environment. Open work is a grant over a single
-- live inbound message or sent message. The provider key is an installation
-- secret. Additive.
CREATE TABLE IF NOT EXISTS agent_provider (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  provider text NOT NULL CHECK (provider IN ('openai', 'anthropic')),
  model text NOT NULL,
  key_enc bytea NOT NULL,
  key_hint text NOT NULL DEFAULT '',
  input_micros_per_million bigint NOT NULL DEFAULT 0 CHECK (input_micros_per_million >= 0),
  output_micros_per_million bigint NOT NULL DEFAULT 0 CHECK (output_micros_per_million >= 0),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS agent_provider_singleton ON agent_provider ((true));

CREATE TABLE IF NOT EXISTS agent_settings (
  environment_id uuid PRIMARY KEY REFERENCES environments(id) ON DELETE CASCADE,
  spend_cap_micros bigint NOT NULL DEFAULT 0 CHECK (spend_cap_micros >= 0),
  stopped boolean NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS agent_work (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL,
  environment_id uuid NOT NULL,
  kind text NOT NULL CHECK (kind IN ('inbound', 'message')),
  object_id uuid NOT NULL,
  title text NOT NULL DEFAULT '',
  actions text NOT NULL CHECK (actions IN ('read', 'read,send')),
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'done')),
  created_by uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (environment_id, project_id) REFERENCES environments(id, project_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX IF NOT EXISTS agent_work_open_object ON agent_work (environment_id, object_id) WHERE status = 'open';
CREATE INDEX IF NOT EXISTS agent_work_env ON agent_work (environment_id, status, created_at DESC);

CREATE TABLE IF NOT EXISTS agent_messages (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL,
  environment_id uuid NOT NULL,
  role text NOT NULL CHECK (role IN ('member', 'agent')),
  body text NOT NULL,
  created_by uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (environment_id, project_id) REFERENCES environments(id, project_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS agent_messages_env ON agent_messages (environment_id, created_at);

CREATE TABLE IF NOT EXISTS agent_usage (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  environment_id uuid REFERENCES environments(id) ON DELETE SET NULL,
  model text NOT NULL DEFAULT '',
  input_tokens int NOT NULL DEFAULT 0,
  output_tokens int NOT NULL DEFAULT 0,
  cost_micros bigint NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS agent_usage_env ON agent_usage (environment_id, created_at DESC);
