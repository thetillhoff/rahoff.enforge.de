-- A removed passkey takes the sign-ins that used it with it.
ALTER TABLE sessions ADD COLUMN credential_id INTEGER REFERENCES credentials(id) ON DELETE CASCADE;
-- Sign-ins from before do not know their passkey: they end once, so that removing a passkey is complete.
DELETE FROM sessions;
