-- Matrimony privacy and trust (P2 of reports/Dating style matrimony discovery.md):
--   * who sees your photos clearly: everyone eligible, people you liked, or
--     only matches; others see a blurred version;
--   * who may send you interests (verified members only, horoscope shared);
--   * a perceptual hash per photo, to flag the same photo on two accounts.
ALTER TABLE matrimony_profiles ADD COLUMN photo_visibility TEXT NOT NULL DEFAULT 'all' CHECK (photo_visibility IN ('all','liked','matched'));
ALTER TABLE matrimony_profiles ADD COLUMN contact_rules JSONB NOT NULL DEFAULT '{}';
ALTER TABLE matrimony_photos ADD COLUMN phash BIGINT;
ALTER TABLE matrimony_photos ADD COLUMN blurred BYTEA;

-- Whether viewer may see owner's photos unblurred.
CREATE OR REPLACE FUNCTION matrimony_photo_clear(owner TEXT, viewer TEXT) RETURNS BOOLEAN LANGUAGE SQL STABLE AS $$
 SELECT owner=viewer OR COALESCE((SELECT CASE p.photo_visibility
  WHEN 'all' THEN true
  WHEN 'liked' THEN EXISTS(SELECT 1 FROM matrimony_interests i WHERE i.sender=owner AND i.recipient=viewer AND i.status IN ('pending','accepted'))
    OR EXISTS(SELECT 1 FROM matrimony_interests i WHERE i.status='accepted' AND i.sender=viewer AND i.recipient=owner)
  ELSE EXISTS(SELECT 1 FROM matrimony_interests i WHERE i.status='accepted' AND ((i.sender=owner AND i.recipient=viewer) OR (i.sender=viewer AND i.recipient=owner)))
  END FROM matrimony_profiles p WHERE p.account_id=owner), false)
$$;
