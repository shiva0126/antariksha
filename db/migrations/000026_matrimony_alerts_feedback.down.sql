DROP TABLE IF EXISTS matrimony_feedback;
DELETE FROM member_notifications WHERE kind IN ('picks','report');
ALTER TABLE member_notifications DROP CONSTRAINT member_notifications_kind_check;
ALTER TABLE member_notifications ADD CONSTRAINT member_notifications_kind_check CHECK (kind IN ('follow','family','interest','message','accepted','transit'));
