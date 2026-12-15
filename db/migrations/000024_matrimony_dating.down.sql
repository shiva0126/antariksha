DROP TABLE IF EXISTS matrimony_daily_picks;
ALTER TABLE member_messages DROP COLUMN IF EXISTS read_at;
DROP TABLE IF EXISTS member_ip_log;
ALTER TABLE matrimony_reports DROP COLUMN IF EXISTS category, DROP COLUMN IF EXISTS due_at, DROP COLUMN IF EXISTS resolved_at, DROP COLUMN IF EXISTS auto_hidden;
DROP TABLE IF EXISTS matrimony_consents;
UPDATE matrimony_interests SET status='declined' WHERE status='expired';
ALTER TABLE matrimony_interests DROP COLUMN IF EXISTS expires_at, DROP COLUMN IF EXISTS responded_at;
ALTER TABLE matrimony_interests DROP CONSTRAINT matrimony_interests_status_check;
ALTER TABLE matrimony_interests ADD CONSTRAINT matrimony_interests_status_check CHECK (status IN ('pending','accepted','declined'));
CREATE OR REPLACE FUNCTION matrimony_visible(subject TEXT,viewer TEXT) RETURNS BOOLEAN LANGUAGE SQL STABLE AS $$
 SELECT EXISTS(
 SELECT 1 FROM matrimony_profiles p JOIN member_settings c ON c.account_id=p.account_id
 JOIN matrimony_profiles mine ON mine.account_id=viewer JOIN member_settings me ON me.account_id=viewer
 WHERE p.account_id=subject AND subject<>viewer AND p.active AND mine.active AND NOT p.hidden AND NOT mine.hidden
 AND c.community AND me.community AND NOT member_blocked(subject,viewer)
 AND c.birth_date<=CURRENT_DATE-INTERVAL '18 years' AND me.birth_date<=CURRENT_DATE-INTERVAL '18 years'
 AND date_part('year',age(c.birth_date)) BETWEEN (mine.details->>'min_age')::int AND (mine.details->>'max_age')::int
 AND date_part('year',age(me.birth_date)) BETWEEN (p.details->>'min_age')::int AND (p.details->>'max_age')::int
 )
$$;
DROP FUNCTION IF EXISTS matrimony_seeks(JSONB,TEXT);
