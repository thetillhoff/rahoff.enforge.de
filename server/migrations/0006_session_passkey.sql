-- A removed passkey takes the sign-ins that used it with it.
ALTER TABLE sessions ADD COLUMN credential_id INTEGER REFERENCES credentials(id) ON DELETE CASCADE;
