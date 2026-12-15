-- Alerts for today's picks and, to moderators, for urgent reports (the IT
-- Rules give two hours); and private feedback on how a match is going, so
-- picks can be judged by conversations rather than by time spent scrolling.
ALTER TABLE member_notifications DROP CONSTRAINT member_notifications_kind_check;
ALTER TABLE member_notifications ADD CONSTRAINT member_notifications_kind_check CHECK (kind IN ('follow','family','interest','message','accepted','transit','picks','report'));

CREATE OR REPLACE FUNCTION notification_visible(n member_notifications,u TEXT) RETURNS BOOLEAN LANGUAGE SQL STABLE AS $$
 SELECT n.recipient=u AND NOT n.dismissed AND NOT member_blocked(n.actor,u) AND CASE n.kind
 WHEN 'family' THEN EXISTS(SELECT 1 FROM family_members m JOIN family_groups f ON f.id=m.group_id WHERE m.group_id=n.subject AND m.account_id=u AND NOT m.accepted AND f.owner=n.actor)
 WHEN 'follow' THEN EXISTS(SELECT 1 FROM member_follows f WHERE f.follower=n.actor AND f.target=u AND NOT f.accepted)
 WHEN 'interest' THEN EXISTS(SELECT 1 FROM matrimony_interests i WHERE i.sender=n.actor AND i.recipient=u AND i.status='pending')
 WHEN 'accepted' THEN EXISTS(SELECT 1 FROM matrimony_interests i WHERE i.sender=u AND i.recipient=n.actor AND i.status='accepted')
 WHEN 'message' THEN EXISTS(SELECT 1 FROM member_messages m WHERE m.id::text=n.subject AND m.sender=n.actor AND m.recipient=u) AND EXISTS(SELECT 1 FROM matrimony_interests i WHERE i.status='accepted' AND ((i.sender=n.actor AND i.recipient=u) OR (i.sender=u AND i.recipient=n.actor)))
 WHEN 'transit' THEN n.actor=u AND EXISTS(SELECT 1 FROM member_accounts a WHERE a.id=u AND a.transit_alerts)
 WHEN 'picks' THEN n.actor=u AND EXISTS(SELECT 1 FROM matrimony_profiles p WHERE p.account_id=u AND p.active AND NOT p.hidden)
 WHEN 'report' THEN n.actor=u AND EXISTS(SELECT 1 FROM member_accounts a WHERE a.id=u AND a.role IN ('moderator','superadmin') AND NOT a.suspended)
   AND EXISTS(SELECT 1 FROM matrimony_reports r WHERE r.id::text=n.subject AND r.status='open')
 ELSE false END
 AND (n.kind IN ('family','transit','picks','report') OR (SELECT count(*)=2 FROM member_settings s WHERE s.account_id IN(n.actor,u) AND s.community AND s.birth_date<=CURRENT_DATE-INTERVAL '18 years'))
$$;

CREATE TABLE matrimony_feedback (
 account_id TEXT NOT NULL REFERENCES member_accounts(id) ON DELETE CASCADE,
 peer TEXT NOT NULL REFERENCES member_accounts(id) ON DELETE CASCADE,
 rating TEXT NOT NULL CHECK (rating IN ('going_well','talking','not_right')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY (account_id, peer)
);
