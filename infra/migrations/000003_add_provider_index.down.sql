-- Remove index on (provider, provider_id)
DROP INDEX IF EXISTS idx_users_provider_providerid;
