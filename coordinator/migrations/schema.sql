CREATE TABLE IF NOT EXISTS users (
  id               TEXT PRIMARY KEY,
  username         TEXT NOT NULL UNIQUE,
  password_hash    TEXT NOT NULL,
  role             TEXT NOT NULL,
  personal_bucket  TEXT,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Contact details asked at sign-up (columns added for databases created before they existed).
ALTER TABLE users ADD COLUMN IF NOT EXISTS email TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(lower(email));

-- Login sessions used by the web UI; API keys are only for programmatic access.
CREATE TABLE IF NOT EXISTS sessions (
  id          TEXT PRIMARY KEY,
  user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash  TEXT NOT NULL UNIQUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS api_keys (
  id          TEXT PRIMARY KEY,
  user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  key_hash    TEXT NOT NULL UNIQUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at  TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS buckets (
  name         TEXT PRIMARY KEY,
  owner_id     TEXT REFERENCES users(id) ON DELETE SET NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  quota_bytes  BIGINT,
  used_bytes   BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS bucket_permissions (
  bucket      TEXT NOT NULL REFERENCES buckets(name) ON DELETE CASCADE,
  user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  permission  TEXT NOT NULL,
  PRIMARY KEY (bucket, user_id)
);

CREATE TABLE IF NOT EXISTS objects (
  id            TEXT PRIMARY KEY,
  bucket        TEXT NOT NULL REFERENCES buckets(name),
  name          TEXT NOT NULL,
  size          BIGINT NOT NULL DEFAULT 0,
  content_type  TEXT NOT NULL,
  checksum      TEXT,
  num_chunks    INTEGER NOT NULL DEFAULT 0,
  status        TEXT NOT NULL,
  uploaded_by   TEXT REFERENCES users(id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Names are unique among visible objects. A replacement uploads as PENDING under the same name and
-- takes over when it completes (FR-U43). The old index also covered PENDING rows.
DROP INDEX IF EXISTS idx_objects_bucket_name;
CREATE UNIQUE INDEX IF NOT EXISTS idx_objects_bucket_name_visible
  ON objects(bucket, name) WHERE status = 'COMPLETE';
CREATE INDEX IF NOT EXISTS idx_objects_list ON objects(bucket, status, created_at, id);

CREATE TABLE IF NOT EXISTS object_custom_metadata (
  object_id  TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
  key        TEXT NOT NULL,
  value      TEXT NOT NULL,
  PRIMARY KEY (object_id, key)
);

CREATE TABLE IF NOT EXISTS chunks (
  id               TEXT PRIMARY KEY,
  object_id        TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
  idx              INTEGER NOT NULL,
  version          BIGINT NOT NULL DEFAULT 1,
  size             INTEGER NOT NULL,
  stored_size      INTEGER NOT NULL,
  codec            TEXT NOT NULL,
  checksum         TEXT NOT NULL,
  stored_checksum  TEXT NOT NULL,
  UNIQUE (object_id, idx)
);

CREATE TABLE IF NOT EXISTS workers (
  id              TEXT PRIMARY KEY,
  address         TEXT NOT NULL,
  status          TEXT NOT NULL,
  last_heartbeat  TIMESTAMPTZ,
  used_bytes      BIGINT NOT NULL DEFAULT 0,
  capacity_bytes  BIGINT
);

CREATE TABLE IF NOT EXISTS replicas (
  chunk_id    TEXT NOT NULL REFERENCES chunks(id) ON DELETE CASCADE,
  worker_id   TEXT NOT NULL REFERENCES workers(id),
  version     BIGINT NOT NULL,
  status      TEXT NOT NULL,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (chunk_id, worker_id)
);

CREATE INDEX IF NOT EXISTS idx_replicas_worker ON replicas(worker_id);

-- Per-file sharing: access to one object without access to its whole bucket.
CREATE TABLE IF NOT EXISTS object_permissions (
  object_id   TEXT NOT NULL REFERENCES objects(id) ON DELETE CASCADE,
  user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  permission  TEXT NOT NULL,
  granted_by  TEXT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (object_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_object_permissions_user ON object_permissions(user_id);

-- Folder sharing: access to every object whose name starts with path (which ends in '/').
CREATE TABLE IF NOT EXISTS folder_permissions (
  bucket      TEXT NOT NULL REFERENCES buckets(name) ON DELETE CASCADE,
  path        TEXT NOT NULL,
  user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  permission  TEXT NOT NULL,
  granted_by  TEXT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (bucket, path, user_id)
);

CREATE INDEX IF NOT EXISTS idx_folder_permissions_user ON folder_permissions(user_id);
