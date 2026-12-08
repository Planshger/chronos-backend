CREATE UNIQUE INDEX users_email_lower_idx ON chronos.users (lower(email));

CREATE TABLE chronos.refresh_tokens (
    id          BIGSERIAL       PRIMARY KEY,
    user_id     INTEGER         NOT NULL REFERENCES chronos.users(id) ON DELETE CASCADE,
    token_hash  BYTEA           NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ     NOT NULL,
    revoked_at  TIMESTAMPTZ,

    CHECK (expires_at > created_at)
);

CREATE INDEX refresh_tokens_user_id_idx ON chronos.refresh_tokens (user_id);
