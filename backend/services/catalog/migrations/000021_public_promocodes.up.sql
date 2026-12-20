ALTER TABLE catalog.promocode ADD COLUMN is_public boolean NOT NULL DEFAULT false;
UPDATE catalog.promocode SET is_public = true WHERE upper(code) = 'VIBE10';
