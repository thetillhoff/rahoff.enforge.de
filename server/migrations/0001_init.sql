CREATE TABLE users (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL
);

CREATE TABLE credentials (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  cred_json TEXT NOT NULL,
  created_at INTEGER NOT NULL
);

CREATE TABLE invites (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,
  expires_at INTEGER NOT NULL,
  used_at INTEGER
);

CREATE TABLE sessions (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
);

-- A trashed child keeps its parent_id; a purged parent leaves NULL (restore puts it under the root).
CREATE TABLE pages (
  id INTEGER PRIMARY KEY,
  parent_id INTEGER REFERENCES pages(id) ON DELETE SET NULL,
  kind TEXT NOT NULL CHECK (kind IN ('category', 'piece')),
  title TEXT NOT NULL,
  slug TEXT NOT NULL,
  position INTEGER NOT NULL,
  visible INTEGER NOT NULL DEFAULT 0,
  cover_photo_id INTEGER REFERENCES photos(id) ON DELETE SET NULL,
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER
);

CREATE TABLE blocks (
  id INTEGER PRIMARY KEY,
  page_id INTEGER NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
  type TEXT NOT NULL,
  position INTEGER NOT NULL,
  data TEXT NOT NULL,
  deleted_at INTEGER
);

CREATE TABLE photos (
  id INTEGER PRIMARY KEY,
  page_id INTEGER NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
  role TEXT NOT NULL CHECK (role IN ('gallery', 'custom')),
  position INTEGER NOT NULL,
  rotation INTEGER NOT NULL DEFAULT 0,
  crop_json TEXT,
  deleted_with_block INTEGER, -- set when a block trashed this photo; a block restore brings it back
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER
);

-- A file row outlives its photo row until the file is gone from disk (photo_id becomes NULL).
CREATE TABLE files (
  id INTEGER PRIMARY KEY,
  photo_id INTEGER REFERENCES photos(id) ON DELETE SET NULL,
  path TEXT NOT NULL UNIQUE,
  width INTEGER NOT NULL DEFAULT 0, -- 0 is the source version
  height INTEGER NOT NULL DEFAULT 0,
  state TEXT NOT NULL CHECK (state IN ('pending', 'ready', 'deleting')),
  created_at INTEGER NOT NULL
);

CREATE TABLE locks (
  page_id INTEGER PRIMARY KEY REFERENCES pages(id) ON DELETE CASCADE,
  session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  created_at INTEGER NOT NULL
);

CREATE TABLE views (
  id INTEGER PRIMARY KEY,
  ts INTEGER NOT NULL,
  page_id INTEGER,
  path TEXT NOT NULL,
  client_kind TEXT NOT NULL,
  client_name TEXT NOT NULL DEFAULT '',
  country TEXT NOT NULL DEFAULT '',
  referrer TEXT,
  visitor_hash TEXT
);

CREATE INDEX views_ts ON views(ts);
CREATE INDEX pages_parent ON pages(parent_id, position);
CREATE INDEX blocks_page ON blocks(page_id, position);
CREATE INDEX photos_page ON photos(page_id, position);

INSERT INTO pages(id, parent_id, kind, title, slug, position, visible, updated_at)
VALUES (1, NULL, 'category', 'Start', '', 0, 1, 0);

INSERT INTO blocks(page_id, type, position, data) VALUES
  (1, 'text', 0, '{"html":""}'),
  (1, 'grid', 1, '{"desktop":3,"phone":2,"align":"left","source":"children","page_ids":null}');
