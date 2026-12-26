-- +goose Up

-- users: identity and credentials
CREATE TABLE users
(
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, -- int64, matches proto user_id
    username      text        NOT NULL UNIQUE,                     -- case-sensitive: "Igor" != "igor"
    password_hash text        NOT NULL,                            -- PHC string: $argon2id$v=19$m=...,t=...,p=...$salt$hash
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_username_format CHECK (username ~ '^[A-Za-z0-9_]{3,32}$')
);

-- refresh_tokens: one row per issued refresh token (a "session")
CREATE TABLE refresh_tokens
(
    id          uuid PRIMARY KEY     DEFAULT uuidv7(),                  -- PG18 built-in, time-ordered
    user_id     bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    family_id   uuid        NOT NULL,                                   -- all rotations of one login
    token_hash  bytea       NOT NULL UNIQUE,                            -- SHA-256(token), never the token
    expires_at  timestamptz NOT NULL,                                   -- idle limit: now() + 30d on each rotation
    session_expires_at timestamptz NOT NULL,                            -- absolute limit: login + 90d, copied on rotation
    revoked_at  timestamptz,                                            -- NULL = active
    replaced_by uuid REFERENCES refresh_tokens (id) ON DELETE SET NULL, -- next token in the rotation chain
    created_at  timestamptz NOT NULL DEFAULT now(),
    user_agent  text                                                    -- for a future "active sessions" page
);
CREATE INDEX refresh_tokens_user_id_idx ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_family_id_idx ON refresh_tokens (family_id);

-- +goose Down

-- reverse order: refresh_tokens references users
DROP TABLE refresh_tokens;
DROP TABLE users;
