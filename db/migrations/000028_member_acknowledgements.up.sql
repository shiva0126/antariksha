-- Notices a member has acknowledged, e.g. that Ask Astrisk answers are
-- automated and may be wrong (MeitY advisory on AI tools, March 2024).
CREATE TABLE member_acknowledgements (
 account_id TEXT NOT NULL REFERENCES member_accounts(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK (kind IN ('ask_astrisk')),
 version TEXT NOT NULL,
 acknowledged_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY (account_id, kind, version)
);
