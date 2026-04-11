-- +goose Up

CREATE TABLE device_codes (
    device_code  TEXT PRIMARY KEY,
    user_code    TEXT NOT NULL UNIQUE,
    user_id      TEXT,
    access_token TEXT,
    expires_at   TIMESTAMPTZ NOT NULL,
    approved_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_device_codes_expires_at ON device_codes (expires_at);

CREATE TABLE cli_sessions (
    token      TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL,
    label      TEXT NOT NULL DEFAULT 'strata-cli',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cli_sessions_user_id ON cli_sessions (user_id);
CREATE INDEX idx_cli_sessions_expires_at ON cli_sessions (expires_at);

-- +goose Down

DROP TABLE IF EXISTS cli_sessions;
DROP TABLE IF EXISTS device_codes;
