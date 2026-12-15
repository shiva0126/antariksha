-- A nominee who may exercise a member's data rights on their death or
-- incapacity (DPDP Act 2023, s.14).
CREATE TABLE member_nominees (
 account_id TEXT PRIMARY KEY REFERENCES member_accounts(id) ON DELETE CASCADE,
 name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
 email TEXT NOT NULL CHECK (length(email) BETWEEN 3 AND 254),
 relation TEXT NOT NULL DEFAULT '' CHECK (length(relation) <= 60),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
