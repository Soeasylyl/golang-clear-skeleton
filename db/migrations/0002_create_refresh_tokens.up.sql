CREATE TABLE IF NOT EXISTS refresh_tokens (
    uuid       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token      text        NOT NULL,
    user_id    INT         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user
    ON refresh_tokens (user_id);