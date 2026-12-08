ALTER TABLE sessions ADD COLUMN address_hash TEXT NOT NULL DEFAULT '';
CREATE INDEX sessions_address ON sessions(address_hash);
