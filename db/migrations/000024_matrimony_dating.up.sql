-- Matrimony discovery, dating-style but marriage-minded (see
-- reports/Dating style matrimony discovery.md):
--   * matrimony is 21+ for everyone (marriage age for men; one simple rule),
--     and cards follow each side's "looking for";
--   * interests expire after 30 days unanswered; a like-back is a match;
--   * separate, withdrawable consents and a marriage-intent declaration;
--   * reports with categories and response deadlines (IT Rules 2026);
--   * read receipts, daily picks, and the creator IP kept for the account's
--     life plus a year (2016 matrimonial-site advisory).

-- seeks(d, kind): whether a profile with details d wants to see a profile of
-- the given kind. An explicit "seeking" is followed exactly; without one,
-- brides and grooms are simply not shown their own kind.
CREATE OR REPLACE FUNCTION matrimony_seeks(d JSONB, kind TEXT) RETURNS BOOLEAN LANGUAGE SQL IMMUTABLE AS $$
 SELECT CASE WHEN NULLIF(d->>'seeking','') IS NOT NULL THEN d->>'seeking'='any' OR COALESCE(kind,'')=d->>'seeking'
 ELSE NOT (d->>'profile_kind' IN ('bride','groom') AND COALESCE(kind,'')=d->>'profile_kind') END
$$;

CREATE OR REPLACE FUNCTION matrimony_visible(subject TEXT,viewer TEXT) RETURNS BOOLEAN LANGUAGE SQL STABLE AS $$
 SELECT EXISTS(
 SELECT 1 FROM matrimony_profiles p JOIN member_settings c ON c.account_id=p.account_id
 JOIN matrimony_profiles mine ON mine.account_id=viewer JOIN member_settings me ON me.account_id=viewer
 WHERE p.account_id=subject AND subject<>viewer AND p.active AND mine.active AND NOT p.hidden AND NOT mine.hidden
 AND c.community AND me.community AND NOT member_blocked(subject,viewer)
 AND c.birth_date<=CURRENT_DATE-INTERVAL '21 years' AND me.birth_date<=CURRENT_DATE-INTERVAL '21 years'
 AND date_part('year',age(c.birth_date)) BETWEEN (mine.details->>'min_age')::int AND (mine.details->>'max_age')::int
 AND date_part('year',age(me.birth_date)) BETWEEN (p.details->>'min_age')::int AND (p.details->>'max_age')::int
 AND matrimony_seeks(mine.details, p.details->>'profile_kind') AND matrimony_seeks(p.details, mine.details->>'profile_kind')
 )
$$;

-- Interests: unanswered ones expire (the sender sees "no reply"); declines
-- and unmatches stay final.
ALTER TABLE matrimony_interests DROP CONSTRAINT matrimony_interests_status_check;
ALTER TABLE matrimony_interests ADD CONSTRAINT matrimony_interests_status_check CHECK (status IN ('pending','accepted','declined','expired'));
ALTER TABLE matrimony_interests ADD COLUMN expires_at TIMESTAMPTZ NOT NULL DEFAULT now()+INTERVAL '30 days';
ALTER TABLE matrimony_interests ADD COLUMN responded_at TIMESTAMPTZ;
UPDATE matrimony_interests SET expires_at=created_at+INTERVAL '30 days';
UPDATE matrimony_interests SET responded_at=created_at WHERE status IN ('accepted','declined');
CREATE INDEX matrimony_interests_open ON matrimony_interests(recipient, expires_at) WHERE status='pending';

-- Consents, one row per purpose, each withdrawable on its own (DPDP Act).
CREATE TABLE matrimony_consents (
 account_id TEXT NOT NULL REFERENCES member_accounts(id) ON DELETE CASCADE,
 purpose TEXT NOT NULL CHECK (purpose IN ('publish','community_details','horoscope','photos','intent')),
 notice_version TEXT NOT NULL,
 given_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 withdrawn_at TIMESTAMPTZ,
 PRIMARY KEY (account_id, purpose)
);
-- Existing published profiles consented under the earlier single notice.
INSERT INTO matrimony_consents(account_id,purpose,notice_version)
 SELECT account_id,purpose,'private-profile-v2' FROM matrimony_profiles, unnest(ARRAY['publish','intent','community_details','photos']) purpose WHERE active;
INSERT INTO matrimony_consents(account_id,purpose,notice_version)
 SELECT account_id,'horoscope','private-profile-v2' FROM matrimony_profiles WHERE active AND horoscope_visible;

-- Reports: a category, deadlines, and reports about anyone you were ever in
-- contact with (also after unmatch or block).
ALTER TABLE matrimony_reports ADD COLUMN category TEXT NOT NULL DEFAULT 'other'
 CHECK (category IN ('impersonation','intimate_images','harassment','scam','underage','fake','married','other'));
ALTER TABLE matrimony_reports ADD COLUMN due_at TIMESTAMPTZ;
ALTER TABLE matrimony_reports ADD COLUMN resolved_at TIMESTAMPTZ;
ALTER TABLE matrimony_reports ADD COLUMN auto_hidden BOOLEAN NOT NULL DEFAULT false;
UPDATE matrimony_reports SET due_at=created_at+INTERVAL '7 days';

-- Where each account was created from, kept for the account's life plus one
-- year (2016 advisory); purged by the retention job.
CREATE TABLE member_ip_log (
 id BIGSERIAL PRIMARY KEY,
 account_id TEXT NOT NULL,
 event TEXT NOT NULL CHECK (event IN ('register','matrimony_publish')),
 ip TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 account_deleted_at TIMESTAMPTZ
);
CREATE INDEX member_ip_log_account ON member_ip_log(account_id);

-- Read receipts for chat.
ALTER TABLE member_messages ADD COLUMN read_at TIMESTAMPTZ;
CREATE INDEX member_messages_unread ON member_messages(recipient) WHERE read_at IS NULL;

-- Daily picks: a small set per member per day, with the reasons shown.
CREATE TABLE matrimony_daily_picks (
 owner TEXT NOT NULL REFERENCES member_accounts(id) ON DELETE CASCADE,
 day DATE NOT NULL,
 candidate TEXT NOT NULL REFERENCES member_accounts(id) ON DELETE CASCADE,
 rank INTEGER NOT NULL,
 source TEXT NOT NULL DEFAULT 'compatibility' CHECK (source IN ('compatibility','beyond_horoscope','family')),
 reasons JSONB NOT NULL DEFAULT '[]',
 PRIMARY KEY (owner, day, candidate)
);
CREATE INDEX matrimony_daily_picks_candidate ON matrimony_daily_picks(day, candidate);
