-- 0050: allow Grok (xAI) as an agent provider and store per-environment agent scopes.
ALTER TABLE agent_provider DROP CONSTRAINT IF EXISTS agent_provider_provider_check;
ALTER TABLE agent_provider ADD CONSTRAINT agent_provider_provider_check CHECK (provider IN ('openai', 'anthropic', 'grok'));

ALTER TABLE agent_settings ADD COLUMN IF NOT EXISTS scopes text[] NOT NULL DEFAULT '{}';
