# Astrisk matrimony today: code inventory (for dating-style discovery)

All citations are file:line in /home/shetty/panchang. Sources are the code and docs themselves (read-only review, 2026-12-15). "Source" links below are repo-relative paths.

## 1. Data model (db/migrations/*.up.sql)

### Takeaway
Matrimony is built on one profile row per account (details in JSONB), a directed `matrimony_interests` table (pending/accepted/declined), a separate `member_messages` table, private shortlist/skip, contacts, selfie verification, reports, family drafts and family helper grants. There is no "match" table, no like/pass event log, no daily-pick or expiry table; a "match" is simply an accepted interest row.

### Cited Findings
- `matrimony_profiles(account_id PK, active, details JSONB, updated_at)` — [000006_community.up.sql:83-87](db/migrations/000006_community.up.sql); `hidden` (moderation) added — [000012:1](db/migrations/000012_matrimony_biodata.up.sql); `horoscope_visible`, `verified_at`, `saved_search JSONB` added — [000015:11-13](db/migrations/000015_matrimony_v2.up.sql).
- `matrimony_interests(sender, recipient, status IN ('pending','accepted','declined'), created_at, PK(sender,recipient))` — [000006:88-94](db/migrations/000006_community.up.sql); `note` (<=300 chars) and index on (sender, created_at) — [000015:15-16](db/migrations/000015_matrimony_v2.up.sql). The PK is directed, so A->B and B->A can both exist as separate rows.
- `member_messages(id, sender, recipient, body, created_at)` — no conversation id, no read/delivered state, no attachments — [000006:95-99](db/migrations/000006_community.up.sql).
- `member_blocks(actor,target)` and `member_blocked(a,b)` symmetric function — [000006:13-17, 110-112](db/migrations/000006_community.up.sql); redefined so a suspended account counts as blocked — [000014_admin.up.sql:13-16](db/migrations/000014_admin.up.sql).
- `member_settings` holds the community opt-in flag, self-entered `birth_date`, avatar, accent, `interests TEXT[]`, links, preferences — [000006:2-12](db/migrations/000006_community.up.sql).
- `matrimony_photos(id, owner, draft_id, data BYTEA, alt, published, created_at)`; photos are stored in Postgres; draft photos cannot be published — [000012:17-28](db/migrations/000012_matrimony_biodata.up.sql).
- `matrimony_drafts` (family-prepared biodata: creator, recipient, relationship parent/sibling/relative/friend, status draft/pending) — [000012:3-15](db/migrations/000012_matrimony_biodata.up.sql).
- `matrimony_reports(reporter, subject, reason, status open/dismissed/hidden)` — [000012:30-37](db/migrations/000012_matrimony_biodata.up.sql); community has separate `community_reports` for posts — [000006:73-78](db/migrations/000006_community.up.sql).
- `matrimony_visible(subject, viewer)`: both profiles active and not hidden, both community opt-in, not blocked, both 18+, and **reciprocal** age-preference check (each one's age inside the other's min_age/max_age) — [000012:40-50](db/migrations/000012_matrimony_biodata.up.sql). This is the single eligibility gate used by cards and photo delivery.
- `matrimony_saved(owner, target, kind IN ('saved','skipped'))` = shortlist and "Not now" — [000015:19-25](db/migrations/000015_matrimony_v2.up.sql).
- `matrimony_contacts(owner, peer, contact 3-200 chars)` = per-peer contact sharing — [000015:28-34](db/migrations/000015_matrimony_v2.up.sql).
- `matrimony_verifications(account_id, photo BYTEA, status pending/approved/rejected, note, reviewer)` — [000015:37-45](db/migrations/000015_matrimony_v2.up.sql); trigger clears `verified_at` and rejects an approved verification whenever the published photo set changes — [000018_photo_review_scope.up.sql:2-27](db/migrations/000018_photo_review_scope.up.sql).
- `member_push_subscriptions`, `app_secrets`, `member_accounts.birth_place JSONB`, `email_alerts` — [000015:6-7, 47-55](db/migrations/000015_matrimony_v2.up.sql).
- Family: `family_groups`, `family_members` (viewer/editor), `family_people`, `family_edges` — [000006:24-45](db/migrations/000006_community.up.sql); `matrimony_delegates(owner, delegate, family_id, accepted, expires_at default now()+30 days)` and `matrimony_shortlist(owner, delegate, candidate, note)` — [000010_family_assistance.up.sql:1-18](db/migrations/000010_family_assistance.up.sql); `delegate_allowed()` requires accepted, unexpired grant, active+unhidden profile, shared family, no block, both adults — [000012:52-57](db/migrations/000012_matrimony_biodata.up.sql). Triggers revoke grants on family departure/block — [000010:28-39](db/migrations/000010_family_assistance.up.sql).
- Notifications: `member_notifications(kind IN follow,family,interest,message,accepted ...)` written by triggers on interests/messages, visibility rechecked by `notification_visible()` — [000009:1-53](db/migrations/000009_notifications.up.sql); `accepted` kind and `delivered_at` — [000015:58-101](db/migrations/000015_matrimony_v2.up.sql).
- Blocking triggers delete biodata drafts, saved/skipped rows and shared contacts for the pair — [000012:59-64](db/migrations/000012_matrimony_biodata.up.sql), [000015:104-110](db/migrations/000015_matrimony_v2.up.sql).
- Birth-time accuracy: `member_accounts.birth_time_accuracy IN ('exact','approximate','unknown')` default 'exact' — [000023_birth_time_accuracy.up.sql:4-6](db/migrations/000023_birth_time_accuracy.up.sql).
- Admin roles: `member_accounts.role IN (member, moderator, superadmin)`, `suspended` — [000014_admin.up.sql:7-10](db/migrations/000014_admin.up.sql).

### Inferences
- A dating-style "mutual like" could reuse `matrimony_interests` (send = like, accept = match), but the directed PK means a reciprocal send creates a second pending row instead of auto-matching (see section 2).
- `matrimony_saved.kind='skipped'` is the closest thing to a "pass"; it has no expiry/recycle semantics.
- Photos live as BYTEA in the main DB with no thumbnail/blurred variant column.

### Gaps
- No table for: match objects (with created_at / expires_at), like/pass event history, daily picks/batches, "likes you" read state, message read receipts, conversation metadata, photo moderation status per photo, gender/"seeking" preference, or women-first/family-first settings.

## 2. API routes and behaviour

### Takeaway
All matrimony routes are member-only (session + same-origin + 120 req/min per IP). Interest flow: send (with optional note, 20/day) -> recipient accepts/declines -> accepted = chat + contact sharing unlocked; either side can unmatch (sets declined). Declined is sticky.

### Cited Findings
- Route wrapper: every `memberRoute` is `limit(accountGuard(...), 120)` (120/min per client IP) — [api/community.go:24-32](api/community.go); `accountGuard` enforces same-origin and JSON content type on non-GET — [api/accounts.go:62-77](api/accounts.go).
- api/matrimony.go routes — [api/matrimony.go:78-89](api/matrimony.go):
  - `GET /api/matrimony/me` returns own profile, hidden flag, horoscope flag, verified, saved_search, verification status, has_birth_place, email_alerts — [:147-152].
  - `PUT /api/matrimony/me` saves details/active/horoscope and the explicit published photo set (max 6); activating requires `consent=true` and adult community membership — [:176-227]; validation: min_age>=18, max_age<=100, length caps, profile_kind in bride/groom/person, height 120-230, enum checks, https-only social links (max 5) — [:153-175]; enums for religion, mother tongue, diet, marital status, education, occupation, income band, family type, timeline, relocation, children — [:48-60].
  - `POST /api/matrimony/explanation/{peer}` "Compare our answers": compares city, timeline, children, relocation, lifestyle, values, hobbies as same/different/missing plus shared interests count; optional AI explanation rate-limited by `matchBudget` (4/min) and visibility rechecked after the AI call — [:91-146]; [api/server.go:54](api/server.go).
  - `GET /api/matrimony/interests` lists all interests involving me (both directions, all statuses) with last message time, excluding blocked — [:231-237].
  - `POST /api/matrimony/interests` actions — [:238-273]:
    - `send`: adult community required, note <=300 runes, **20 per rolling 24h** (`dailyInterestLimit`) — [:229, 257-262]; insert only if `matrimony_visible`; on conflict a declined row stays declined — [:263].
    - `accept`: only recipient, only from pending, only if still visible — [:265].
    - `decline`: recipient sets declined — [:267].
    - `unmatch`: sets both directions to declined — [:269].
  - `GET/POST /api/matrimony/messages/{peer}`: allowed only if `canMessage` = not blocked, both adult community members, and an accepted interest exists in either direction — [:274-278]; returns last 100 messages — [:285]; body 1-2000 chars — [:299-303].
- api/matrimony_v2.go routes — [api/matrimony_v2.go:25-43](api/matrimony_v2.go):
  - `PUT /api/me/birth-place` (validated lat/lon/IANA tz) — [:47-74]; `PUT /api/me/birth-time-accuracy` (exact/approximate/unknown) — [:76-89]; `PUT /api/me/alerts` email toggle — [:91-99].
  - `GET /api/matrimony/discover` (see section 3) — [:337-458]; `PUT /api/matrimony/search` saves whitelisted filter keys — [:460-474].
  - `GET/POST /api/matrimony/saved`: saved / skipped / clear, insert only if visible — [:478-498].
  - `GET/PUT/DELETE /api/matrimony/contact/{peer}`: share a phone/email (3-200 chars, no `<>`) with one accepted match; reading/sharing gated by `canMessage` — [:502-535]. Deleting is not gated (owner deletes own row) — [:533-535].
  - `GET /api/matrimony/compare/{peer}` full kundali comparison; `POST .../chat` Ask Astrisk about the pair (history max 6 turns, 24 KB body) — both require mutual visibility and both `horoscope_visible` — [:539-631]. Not gated on an accepted interest.
  - Selfie verification: `GET/POST /api/matrimony/verification` (adult, consent, at least one published photo) — [:635-658]; moderator queue/photo/review — [:660-708]; review deletes the selfie, sets `verified_at`, writes `member_audit` — [:705-707].
- api/biodata.go routes — [api/biodata.go:14-26](api/biodata.go):
  - Photos: upload requires adult + consent; JPEG/PNG up to 8 MB / 16 MP, decoded and re-encoded to JPEG q82 (strips EXIF) — [:43-75]; max 6 per profile/draft and 100 MB total — [:108-117]; delivery allowed to owner, pending-draft recipient, or viewers for whom `matrimony_visible` holds (or an allowed delegate) — [:127-145]. Published photos are served full-resolution, no blur variant.
  - Biodata drafts (family-prepared): create (max 10), send to a handle, recipient accepts with consent which imports details + photos into a **paused, unpublished** profile — [:151-264].
  - `POST /api/matrimony/report/{subject}` (reason <=1000, one open report per reporter/subject, only if visible) — [:266-278]; moderator list/hide/dismiss, hide sets `matrimony_profiles.hidden` and audits — [:280-301].
- api/delegates.go: grant (owner must have active profile; helper must share family group, be adult community member), accept, revoke, leave; `GET /api/matrimony/assistance/{owner}` runs discovery as the owner for the helper; helper shortlist with notes (<=500) — [api/delegates.go:9-92](api/delegates.go).
- api/families.go: family groups, members, people, edges CRUD — [api/families.go:9-18](api/families.go).
- api/community.go: settings (opt-in + birth date), people search, follows, **blocks** (block also deletes follows and all matrimony_interests for the pair in one tx) — [api/community.go:216-246](api/community.go); posts/media/reactions/comments/reports/moderation — [:34-54].
- api/notifications.go: inbox list (cursor, 50) and read/dismiss — [api/notifications.go:9-37](api/notifications.go). Delivery worker sends email/web push 90 s after creation, never with message text — [api/alerts.go:17-23, 99-105](api/alerts.go).
- Interest states surfaced to discovery cards: "", sent, received, accepted, declined — [api/matrimony_v2.go:266, 363](api/matrimony_v2.go).

### Inferences
- **No auto-match on reciprocal interest**: if B already sent to A, A's `send` inserts a new A->B pending row ([api/matrimony.go:263](api/matrimony.go)); A must instead "accept" from the Interests tab. Dating-style mutual likes need a send handler that accepts an existing reverse pending row.
- **Declined is permanent and silent**: re-sending keeps `declined` ([api/matrimony.go:263](api/matrimony.go)); unmatch is irreversible for both parties ([:269]).
- Pending interests never expire; there is no `expires_at` on interests or matches.
- The 20/day cap counts all sends including those to people who already liked you ([api/matrimony.go:259](api/matrimony.go)).
- Chat has no unread counts or receipts; the web client polls every 10 s ([web/src/ui/matrimony/Interests.tsx:8, 23-27](web/src/ui/matrimony/Interests.tsx)).
- Possible bug: the moderator verification UI loads published photos via `/api/matrimony/photos/{id}` ([web/src/ui/community/MatrimonyModeration.tsx:18](web/src/ui/community/MatrimonyModeration.tsx)), but `matrimonyPhoto` has no moderator exception ([api/biodata.go:133-137](api/biodata.go)); a moderator who is not mutually visible with the subject would get 404s. Not verified at runtime.

### Gaps
- No message rate limit beyond the global 120/min IP limiter; no per-conversation cap found.
- No endpoint for: likes-received list separate from interests, match expiry, daily picks, rewind, read receipts.

## 3. Discovery and ranking

### Takeaway
Discovery loads up to 500 eligible profiles (most recently updated first), computes a horoscope match per candidate in Go when both opted in, filters in memory, scores "Best match" with a fixed additive formula whose terms double as the "Why suggested" chips, then pages 12 at a time. Guna and Mangal feed ranking and filters; poruthams do not.

### Cited Findings
- Candidate query: `matrimony_visible(a.id, owner)` and not blocked with viewer, delegate check, `ORDER BY p.updated_at DESC LIMIT 500` — [api/matrimony_v2.go:358-369](api/matrimony_v2.go).
- Horoscope per candidate only if both `horoscope_visible`; otherwise a note ("Turn on horoscope matching..." / "has not shared" / "needs exact birth time and confirmed birthplace") — [:397-408].
- `chartOf` refuses charts unless date, time, `birth_time_accuracy == 'exact'` and valid birthplace exist; charts cached in-process (4096 cap) — [:132-156].
- `compareMembers` runs `engine.MatchCharts` (Ashtakoota guna /36, doshas, exceptions), Moon (rashi, nakshatra, pada), Mangal dosha, numerology root number relation; orientation groom/bride from profile_kind — [:209-251]; Moon string format — [engine/matching.go:193](engine/matching.go).
- `MatchCharts` also computes ten poruthams (`Poruthams`, `PoruthamGood`) — [engine/matching.go:34-36, 255-258](engine/matching.go), but `horoscopeMatch` copies only guna, kootas, doshas, exceptions, moons — [api/matrimony_v2.go:230-243](api/matrimony_v2.go); poruthams reach users only via the full Compare endpoint's raw `match` — [:580].
- "Best match" score (= "Why suggested" reasons): guna/36*3; same city +1; same mother tongue +1; same religion +1; same diet +0.5; same marriage timeline +0.5; shared interests +0.5 each; photo verified +0.5; plus a non-scoring "Discuss: relocation preferences differ" chip — [:306-335].
- Filters (query params): kind (bride/groom), city, religion, mother_tongue, diet, marital_status, education_level, mangal (yes/no), age_min/max, min_guna, verified, saved (shortlist only), skipped (show skipped) — [:274-295, 414-435]. Skipped hidden by default — [:418].
- Sorts: default score, `guna`, `recent` — [:436-452]; page size 12 — [:453-457].
- Saved search persisted per profile and preloaded in the UI — [:460-474]; [web/src/ui/matrimony/MatrimonyPage.tsx:40](web/src/ui/matrimony/MatrimonyPage.tsx).
- Design intent: horoscope "never becomes a hidden exclusion rule"; avoid attractiveness/popularity rankings — [docs/community-matrimony-plan.md:208-212](docs/community-matrimony-plan.md).

### Inferences
- Ranking is recomputed per request over at most 500 rows with chart computation per pair; there is no precomputed candidate pool, so "daily picks" would need a new job/table or a deterministic per-day selection.
- No gender/orientation field beyond `profile_kind`, and `kind` is only an optional filter, not part of `matrimony_visible`; a bride can see other brides unless she filters.
- `mangalWord` "unknown" branch is effectively unreachable in discovery because `chartOf` already requires a birthplace ([api/matrimony_v2.go:133, 199-207](api/matrimony_v2.go)).
- The Mangal and min_guna filters exclude everyone without a horoscope match ([:429-431]), which is a hard exclusion when the user applies them (opt-in, so consistent with the plan).

### Gaps
- No behavioural signals (likes received, response rate, recency of activity) in ranking; no exposure balancing/fairness logic.

## 4. Safety

### Takeaway
Safety relies on adult self-declared DOB, community opt-in, reciprocal visibility, blocks (symmetric, also hides suspended accounts), profile reports with moderator hide, selfie-vs-photo review, contact sharing only after acceptance, a 20/day interest cap, IP rate limits, and a safety guide. There is no ID verification, no in-chat report, no photo pre-moderation and no message scanning.

### Cited Findings
- Age: `adultCommunity` requires community opt-in and birth_date <= today-18y — [api/community.go:96-104](api/community.go); `adultMember` for uploads/verification/drafts — [api/biodata.go:28-36](api/biodata.go); both parties 18+ in `matrimony_visible` — [000012:46](db/migrations/000012_matrimony_biodata.up.sql). DOB is self-entered in community settings — [000006:5](db/migrations/000006_community.up.sql).
- Block: symmetric; removes follows and interests (tx) — [api/community.go:216-246](api/community.go); triggers remove saved/contacts/drafts/delegate grants — [000015:104-110], [000012:59-64], [000010:38-39]; suspended accounts treated as blocked — [000014:13-16](db/migrations/000014_admin.up.sql).
- Report: profile reports only from a visible card — [api/biodata.go:266-278](api/biodata.go); UI reasons: fake, asking for money, harassment, underage, inappropriate photos, other — [web/src/ui/matrimony/Discover.tsx:70-80](web/src/ui/matrimony/Discover.tsx). Moderators can hide (profile + photos) or dismiss — [api/biodata.go:288-301](api/biodata.go).
- Admin suspend deactivates community and matrimony profile — [api/admin.go:164-171](api/admin.go); ops metrics include open reports, pending photo reviews, interests created/accepted in 7 days — [api/admin_operations.go:18-24](api/admin_operations.go).
- Moderator role check — [api/community.go:496-499](api/community.go).
- Verification is a "Photo reviewed" badge; UI states it does not verify identity, income, occupation or character — [web/src/ui/matrimony/Discover.tsx:30](web/src/ui/matrimony/Discover.tsx); badge invalidated when photos change — [000018](db/migrations/000018_photo_review_scope.up.sql).
- Rate limits: 120/min per IP for member routes — [api/community.go:25-32](api/community.go); 20 interests/day — [api/matrimony.go:229](api/matrimony.go); AI explanation 4/min — [api/server.go:54](api/server.go).
- Safety tab: never send money, keep details private, verified badge meaning, video call first, meet in public, dowry illegal, astrology is one input; helplines 112, 181, 1930 — [web/src/ui/matrimony/Safety.tsx:3-24](web/src/ui/matrimony/Safety.tsx).
- Chat UI has Unmatch and Block, with "Never send money" banner — [web/src/ui/matrimony/Interests.tsx:33, 56-59](web/src/ui/matrimony/Interests.tsx).

### Inferences
- Reporting someone after unmatch/hide is impossible because report requires `matrimony_visible` ([api/biodata.go:277](api/biodata.go)); there is no report button in the conversation.
- Photos become visible the moment a profile is active and photos are published; moderation is reactive only.

### Gaps
- No ID/phone verification tied to matrimony (phone linking exists in schema `member_phone` [000006:100-104] but is not used in matrimony gates); no appeal flow; no message content moderation; no women-first or "who can message me" controls.

## 5. Web UI and current user flow

### Takeaway
`#matrimony` has five tabs: Discover, Interests, My matrimony profile, Family, Safety. The flow is: opt into community with adult DOB -> build biodata (or import a family draft) -> tick "discoverable" + consent -> browse a filtered grid of full cards -> Express interest with a note -> wait -> on acceptance chat, share contact, compare horoscopes.

### Cited Findings
- Tabs and hash routing `#matrimony/<tab>` — [web/src/ui/matrimony/MatrimonyPage.tsx:14-32](web/src/ui/matrimony/MatrimonyPage.tsx); prompt to create biodata first — [:38]; disclaimer that suggestions are not predictions — [:45].
- Discover: grid of `ProfileCard`s with first photo, guna chip, age, "Photo reviewed", facts, intro, "Why suggested" chips, Moon/Mangal/root number line, collapsible full biodata with remaining photos and self-declared social links — [web/src/ui/matrimony/Discover.tsx:14-45](web/src/ui/matrimony/Discover.tsx). Actions: Express interest (dialog with 300-char note, "Conversations open when they accept"), Save, Not now, Compare horoscopes, Compare our answers, Report — [:46-66]. Filter sidebar, sort (Best match / Guna score / Newest), shortlist-only toggle, save search, pager — [:86-141].
- Interests tab: Received (Accept/Decline), Connected (Open chat), Sent (Waiting); declined rows are not shown — [web/src/ui/matrimony/Interests.tsx:65-96](web/src/ui/matrimony/Interests.tsx). Conversation with 10 s polling, contact share/stop sharing, Unmatch, Block — [:12-63].
- Profile editor: completeness meter, photo editor, horoscope opt-in + birthplace search, selfie verification, email alerts, "discoverable" + adult/accuracy consent — [web/src/ui/matrimony/ProfileEditor.tsx:13-16, 88-119](web/src/ui/matrimony/ProfileEditor.tsx).
- Family tab: family-prepared biodata + family assistance (grant helper, helper "Find suggestions" and "Suggest this profile"; helpers cannot message, see contacts, or send interests) — [web/src/ui/matrimony/MatrimonyPage.tsx:43](web/src/ui/matrimony/MatrimonyPage.tsx); [web/src/ui/community/FamilyAssistance.tsx:13-18](web/src/ui/community/FamilyAssistance.tsx).
- Moderation UIs: matrimony reports and selfie verification queue — [web/src/ui/community/MatrimonyModeration.tsx:3-21](web/src/ui/community/MatrimonyModeration.tsx).
- docs/matrimony.md describes the same v2 feature set (horoscope matching, discovery filters/sorts/12 per page, 20 interests/day, chat after mutual acceptance, contact sharing, photo review, biodata PDF, family, safety, email + web push alerts) — [docs/matrimony.md:9-36](docs/matrimony.md).
- docs/community-matrimony-plan.md: intended journey "enrollment -> private profile -> preview -> discovery -> interest -> mutual acceptance -> conversation -> optional family introduction" — [:201-203]; reciprocal eligibility first, explainable compatibility, missing answers unknown not negative, Kundali never a hidden exclusion — [:205-209]; avoid attractiveness/wealth/popularity rankings, contact exchange needs explicit permission, block/report/unmatch/spam limits/appeals from first release — [:211-215]; "do not rank people by popularity for matrimony" — [:157-158]; success metrics are mutual conversations, not scrolling time — [:293-295]; roadmap not implemented: verified family profile claiming, delegated edit suggestions, field-level visibility, ID verification — [:61-65, 54-59]; proposed (unapplied) tables include `matches`, `conversations`, `contact_share_grants`, `partner_preferences` — [:245-246].

### Inferences
- The plan doc is partly stale: it lists push notifications as not implemented ([docs/community-matrimony-plan.md:61](docs/community-matrimony-plan.md)) while web push exists ([api/alerts.go:25-27](api/alerts.go); [docs/matrimony.md:31-34](docs/matrimony.md)).
- docs/matrimony.md says cards show "Moon sign and nakshatra" — consistent with the Moon string containing rashi, nakshatra and pada ([engine/matching.go:193](engine/matching.go)).
- Current UX is browse-a-grid with full profiles visible, not one-card-at-a-time.

### Gaps
- No onboarding wizard specific to matrimony, no "preview publication" step (plan item [:201]) found in the editor beyond the consent checkbox.

## 6. Gaps for dating-style discovery

### Takeaway
Most building blocks exist (eligibility gate, interests with accept, chat gated on acceptance, skip list, verification, block/report, notifications), but every dating-specific mechanic is missing and a few current semantics conflict with it.

### Cited Findings (what exists that would be reused or changed)
- Like ~ `send` interest; match ~ `accepted` — [api/matrimony.go:263-265](api/matrimony.go); chat gate `canMessage` — [:274-278].
- Pass ~ `matrimony_saved.kind='skipped'` — [000015:19-25](db/migrations/000015_matrimony_v2.up.sql), hidden from discovery by default — [api/matrimony_v2.go:418](api/matrimony_v2.go).
- Daily cap 20 interests — [api/matrimony.go:229](api/matrimony.go).
- Notifications already include `interest` and `accepted` kinds with push/email — [000015:58-101](db/migrations/000015_matrimony_v2.up.sql).
- Family helpers' shortlist — [api/delegates.go:67-92](api/delegates.go).

### Inferences (what must change or be added)
- **Swipe/like UI**: none; Discover is a 12-card grid ([web/src/ui/matrimony/Discover.tsx:134](web/src/ui/matrimony/Discover.tsx)). Needs a single-card stack and like/pass actions mapped to interest send / skipped.
- **Mutual match**: needs auto-accept when the reverse pending interest exists (currently creates a second row, [api/matrimony.go:263](api/matrimony.go)) and a "It's a match" event/notification (currently only `accepted` on explicit acceptance, [000015:69-70]).
- **Likes-you list**: the data exists (received pending interests, [api/matrimony.go:231-237](api/matrimony.go); UI "Received", [Interests.tsx:83-86]); no separate ranked "Likes you" view or teaser.
- **Daily picks**: no table, job or deterministic daily selection; discovery is computed live over 500 rows ([api/matrimony_v2.go:369](api/matrimony_v2.go)).
- **Match/interest expiry**: no `expires_at` on interests/matches (only delegate grants expire, [000010:6](db/migrations/000010_family_assistance.up.sql)); no "first message within N days" rule.
- **Photo blur**: photos served full-resolution to any eligible viewer ([api/biodata.go:133-144](api/biodata.go)); no blurred variant, no "reveal after match" per-photo visibility.
- **Verification**: only moderator selfie-vs-photo review ([api/matrimony_v2.go:639-708](api/matrimony_v2.go)); no automated liveness, no ID, no phone check in the matrimony gate; badge filter exists ([:428]).
- **Women-first / who-can-message controls**: absent; any eligible adult can send an interest ([api/matrimony.go:248-263](api/matrimony.go)); no gender/seeking field beyond `profile_kind` ([api/matrimony.go:157](api/matrimony.go)).
- **Family-first controls**: helpers can only shortlist; they cannot send interests or see chats by design ([web/src/ui/community/FamilyAssistance.tsx:13](web/src/ui/community/FamilyAssistance.tsx); [docs/community-matrimony-plan.md:195-197](docs/community-matrimony-plan.md)); "request an introduction" is planned but not built ([docs/community-matrimony-plan.md:195-196](docs/community-matrimony-plan.md)).
- **Chat**: no read receipts, typing, media, unread counts, in-chat report; polling-based ([web/src/ui/matrimony/Interests.tsx:8-27](web/src/ui/matrimony/Interests.tsx)).
- **Undo/second chance**: declines and unmatches are permanent ([api/matrimony.go:263, 269](api/matrimony.go)).
- **Porutham** is computed but unused in cards/ranking; birth-time accuracy other than 'exact' disables all horoscope features rather than degrading to Moon-only, despite the migration comment saying Moon/date-only features should remain available ([000023:1-3](db/migrations/000023_birth_time_accuracy.up.sql) vs [api/matrimony_v2.go:133](api/matrimony_v2.go)).
- Plan-doc tension: dating-style mechanics such as likes-received and popularity must not become rankings ([docs/community-matrimony-plan.md:157-158, 212](docs/community-matrimony-plan.md)).

### Gaps
- Not checked: tests beyond grep (api/matrimony_v2_test.go exists), i18n strings, mobile CSS, Biodata PDF details, `reading.ExplainMatch` internals, and the exact `rateLimitScale` value ([api/features.go:53-55](api/features.go)). No runtime behaviour was exercised (read-only).
