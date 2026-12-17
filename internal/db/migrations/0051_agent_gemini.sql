-- 0051: allow Gemini (Google) as an agent provider via its OpenAI-compatible endpoint.
ALTER TABLE agent_provider DROP CONSTRAINT IF EXISTS agent_provider_provider_check;
ALTER TABLE agent_provider ADD CONSTRAINT agent_provider_provider_check CHECK (provider IN ('openai', 'anthropic', 'grok', 'gemini'));
