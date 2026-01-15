-- Create oauth_states table for OAuth state token storage
CREATE TABLE IF NOT EXISTS oauth_states (
    state_token VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255),
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL
);

-- Add index on expires_at for cleanup queries
CREATE INDEX IF NOT EXISTS idx_oauth_states_expires_at ON oauth_states(expires_at);

-- Optional: Add a comment
COMMENT ON TABLE oauth_states IS 'OAuth state tokens for CSRF protection';
