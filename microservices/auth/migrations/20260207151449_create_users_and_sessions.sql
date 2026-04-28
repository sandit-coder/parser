-- +goose Up

CREATE TABLE users (
                       id UUID PRIMARY KEY,
                       user_type TEXT NOT NULL
);


CREATE TABLE user_credentials (
                                  id              UUID PRIMARY KEY,
                                  user_id         UUID NOT NULL,
                                  credential_type TEXT NOT NULL,
                                  credential      TEXT NOT NULL,
                                  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

                                  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE refresh_sessions (
                                  id                  UUID PRIMARY KEY,
                                  user_id             UUID NOT NULL,
                                  refresh_token_hash  TEXT NOT NULL,
                                  user_type           TEXT NOT NULL,
                                  revoked             BOOLEAN NOT NULL DEFAULT false,

                                  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down

DROP TABLE IF EXISTS refresh_sessions CASCADE;
DROP TABLE IF EXISTS user_credentials CASCADE;
DROP TABLE IF EXISTS users CASCADE;