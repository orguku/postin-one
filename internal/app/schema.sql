CREATE TABLE IF NOT EXISTS users (
  id            bigserial PRIMARY KEY,
  email         text NOT NULL UNIQUE,
  password_hash bytea NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS sessions (
  token_hash bytea PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  expires_at timestamptz NOT NULL
);
CREATE TABLE IF NOT EXISTS oauth_states (
  state      text PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  platform   text NOT NULL,
  expires_at timestamptz NOT NULL
);
-- Disconnecting deletes the row, so no token outlives the connection.
CREATE TABLE IF NOT EXISTS channels (
  id            bigserial PRIMARY KEY,
  user_id       bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  platform      text NOT NULL,
  account_id    text NOT NULL,
  name          text NOT NULL,
  avatar        text NOT NULL DEFAULT '',
  access_token  bytea NOT NULL,
  refresh_token bytea NOT NULL,
  expires_at    timestamptz NOT NULL,
  UNIQUE (user_id, platform, account_id)
);
CREATE TABLE IF NOT EXISTS media (
  id         bigserial PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  file       text NOT NULL,
  name       text NOT NULL,
  size       bigint NOT NULL,
  duration   double precision NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
-- This table is also the publishing queue.
CREATE TABLE IF NOT EXISTS posts (
  id           bigserial PRIMARY KEY,
  user_id      bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  request_id   text NOT NULL, -- set by the client, so a repeated request creates nothing
  channel_id   bigint REFERENCES channels ON DELETE SET NULL,
  media_id     bigint REFERENCES media ON DELETE SET NULL,
  caption      text NOT NULL,
  settings     jsonb NOT NULL,
  publish_at   timestamptz NOT NULL,
  status       text NOT NULL DEFAULT 'scheduled'
    CHECK (status IN ('scheduled','publishing','published','inbox','failed','canceled')),
  reason       text NOT NULL DEFAULT '',
  ref          text NOT NULL DEFAULT '',
  attempts     int NOT NULL DEFAULT 0,
  next_run_at  timestamptz NOT NULL,
  lease        text NOT NULL DEFAULT '',
  locked_until timestamptz,
  started_at   timestamptz,
  finished_at  timestamptz,
  UNIQUE (user_id, request_id)
);
CREATE INDEX IF NOT EXISTS posts_due ON posts (next_run_at) WHERE status IN ('scheduled','publishing');
CREATE INDEX IF NOT EXISTS posts_user ON posts (user_id, publish_at);

-- The default applies only when the column is first added: accounts created
-- before verification existed count as verified and are never cleaned up.
ALTER TABLE users ADD COLUMN IF NOT EXISTS verified_at timestamptz DEFAULT now();
ALTER TABLE users ALTER COLUMN verified_at DROP DEFAULT;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS notified boolean NOT NULL DEFAULT false;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS notify_attempts int NOT NULL DEFAULT 0;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS notify_after timestamptz;
-- one-time codes mailed to confirm an address or reset a password
CREATE TABLE IF NOT EXISTS email_tokens (
  token_hash bytea PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  kind       text NOT NULL CHECK (kind IN ('verify','reset')),
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- when the platform last confirmed that access still works
ALTER TABLE channels ADD COLUMN IF NOT EXISTS checked_at timestamptz NOT NULL DEFAULT now();
-- the last time the platform really confirmed access; checked_at is only the schedule
ALTER TABLE channels ADD COLUMN IF NOT EXISTS confirmed_at timestamptz NOT NULL DEFAULT now();
-- A shared link may be finished in a browser that is not signed in.
ALTER TABLE oauth_states ADD COLUMN IF NOT EXISTS shared boolean NOT NULL DEFAULT false;
