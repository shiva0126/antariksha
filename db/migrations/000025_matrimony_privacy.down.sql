DROP FUNCTION IF EXISTS matrimony_photo_clear(TEXT,TEXT);
ALTER TABLE matrimony_photos DROP COLUMN IF EXISTS phash, DROP COLUMN IF EXISTS blurred;
ALTER TABLE matrimony_profiles DROP COLUMN IF EXISTS photo_visibility, DROP COLUMN IF EXISTS contact_rules;
