-- Add index on (provider, provider_id) for faster OAuth user lookups
CREATE INDEX IF NOT EXISTS idx_users_provider_providerid ON users(provider, provider_id);
