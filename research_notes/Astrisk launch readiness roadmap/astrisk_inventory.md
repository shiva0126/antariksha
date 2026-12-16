# Astrisk inventory: what exists today and gaps for going live

All sources are files in the repository `/home/shetty/panchang` (paths relative to it) or the installed user systemd units in `~/.config/systemd/user`. Snapshot taken read-only on 2026-12-15. Git HEAD: `96e288a` ("Training round 2..."); remote `github.com/shiva0126/antariksha`.

## 1. User-facing features by section, and public vs sign-in

### Takeaway
Astrisk is a hash-routed React single-page app with eight sections (Kundali, Panchang, Matching, Matrimony, Community, Me, Admin, Biodata print). The whole app, including Panchang, sits behind sign-in. Only the auth, places and grievance endpoints are public, so a signed-out visitor sees only the login screen.

### Cited Findings
- Sections: `kundali | panchang | matching | matrimony | community | me | admin | biodata`. Old routes redirect (`day`→`panchang/today`, `privacy`→`me/privacy`, etc.). See [web/src/lib/router.ts](web/src/lib/router.ts) and [web/src/App.tsx](web/src/App.tsx).
- Signed-out users get only `<LoginPage>`. `App.tsx` line 92: `if (!me) return <LoginPage .../>`. See [web/src/App.tsx](web/src/App.tsx).
- API gate: every `/api/*` path needs a member session except `/api/auth/register`, `/api/auth/login`, `/api/auth/recover`, `/api/auth/options`, `/api/auth/email/reset-request`, `/api/auth/email/reset`, `/api/auth/email/verify`, `/api/places` (GeoNames city search for sign-up) and `/api/grievance`. All `/api` responses get `Cache-Control: no-store`. See [api/auth_gate.go](api/auth_gate.go). `GET /healthz` is outside `/api` and public. See [api/server.go](api/server.go).
- **Kundali** tabs: Today (overview), Chart, Timing (dasha), Reading, Ask Astrisk, Planets, Library, Other systems. See [web/src/ui/kundali/KundaliPage.tsx](web/src/ui/kundali/KundaliPage.tsx). The components cover North/South Indian and circular charts ([web/src/chart2d/](web/src/chart2d/)), a 3D scene ([web/src/scene/](web/src/scene/)), Strength/Shadbala, Ashtakavarga, transits, the dasha timeline, a report view and the reading panel ([web/src/ui/kundali/](web/src/ui/kundali/)). APIs: `/api/chart`, `/api/chart/facts`, `/api/chart/varga`, `/api/chart/shadbala`, `/api/reading` (+`/status`, `/stream`), `/api/transits`, `/api/varshaphal`, `/api/today`. "Other systems": `POST /api/western`, `/api/numerology`, `/api/tarot`. Routes are listed in [api/*.go](api/).
- **Panchang** tabs: today, calendar, muhurta. See [web/src/features/panchang/PanchangSection.tsx](web/src/features/panchang/PanchangSection.tsx). APIs: `/api/panchang`, `/api/month`, `/api/festivals`, `/api/muhurta`, `/api/muhurta/events`, `/api/calendar.ics`.
- Known Panchang limits: Bhadra avoidance (Holika Dahan date can differ from Drik), Bhai Dooj aparahna, named Ekadashis and regional/Purnimanta variants are not implemented. See [docs/validation.md](docs/validation.md) line 72.
- **Matching**: guna matching via `POST /api/match` and follow-up chat via `POST /api/match/chat`. Porutham is in the engine. See [web/src/ui/match/](web/src/ui/match/), [engine/matching.go](engine/matching.go), [engine/porutham.go](engine/porutham.go) and [docs/match-explanations.md](docs/match-explanations.md).
- **Matrimony**: tabs start with "Today" (picks). Components: Discover, Picks, Interests, Compare, ProfileEditor, Safety, CommunityPicker, BiodataPrint. See [web/src/ui/matrimony/](web/src/ui/matrimony/). APIs cover discover, picks, likes, interests, shortlist/saved, messages, contact sharing, photos (private, with verification), drafts, delegates/family assistance, consents, compare plus explanation chat, reports, moderation, verification and feedback. See [api/matrimony.go](api/matrimony.go), [api/matrimony_v2.go](api/matrimony_v2.go), [api/matrimony_dating.go](api/matrimony_dating.go) and [docs/matrimony.md](docs/matrimony.md).
- **Community** tabs: feed, people, family. Components cover posts, comments, reactions, reports, follows, blocks, media, settings, family spaces/trees and "My character". See [web/src/ui/community/CommunityPage.tsx](web/src/ui/community/CommunityPage.tsx) and [api/community.go](api/community.go), [api/families.go](api/families.go), [api/character.go](api/character.go).
- **Me** tabs: profile, charts, notifications, security, privacy, settings. See [web/src/features/me/MePage.tsx](web/src/features/me/MePage.tsx). APIs: `/api/me/export`, sessions/revoke, logout-all, password, recovery key, phone OTP (Twilio Verify), email verification, nominee, transit alerts, forecast feedback, chart storage, admin TOTP and web push subscribe.
- **Admin**: superadmins get the full console (`AdminPage`: users, actions, audit, summary, operations, forecast accuracy, matrimony stats). Moderators get tabs `reports` and `verifications`. See [web/src/features/admin/AdminSection.tsx](web/src/features/admin/AdminSection.tsx), [api/admin.go](api/admin.go), [api/admin_operations.go](api/admin_operations.go), [api/admin_totp.go](api/admin_totp.go) and [docs/superadmin.md](docs/superadmin.md).
- **Ask Astrisk chat**: `POST /api/chat` is rate-limited to 20/min, with `GET /api/chat/history` and `DELETE /api/chat/session`. See [api/server.go](api/server.go) and [api/chat.go](api/chat.go). An LLM is optional. With `LLM_BASE_URL` set it uses a local OpenAI-compatible server, and on timeout "the grounded answer is served instead". See [cmd/panchang-api/main.go](cmd/panchang-api/main.go). The local LLM unit (llama.cpp, Qwen3-0.6B Q8_0, port 18092) is installed but **inactive and not enabled**. `LLM_BASE_URL` is not set in the installed drop-ins (`embedding.conf`, `production.conf`, `translate.conf` set only RAG/embedding, HTTP/cookie/proxy and TRANSLATE_URL). See `~/.config/systemd/user/astrisk-llm.service` and `~/.config/systemd/user/panchang.service.d/`. [docs/llm.md](docs/llm.md) records Qwen3-0.6B Q8_0 at "29–194 s, median 104 s; 4/6 pass (2 missing disclaimer); some garbled facts".
- **Translations**: the chat is translated by a local IndicTrans2 service (`astrisk-translate.service`, loopback port 18093, MemoryMax 2G). It is active and wired through `TRANSLATE_URL`. See [deploy/astrisk-translate.service](deploy/astrisk-translate.service), [api/translate.go](api/translate.go) and [scripts/translate-server.py](scripts/translate-server.py). UI strings go through an i18n layer with a language setting ([web/src/i18n/index.tsx](web/src/i18n/index.tsx)).
- **Library**: `GET /api/library` (60/min) and the Kundali Library tab are backed by the classical corpus in Postgres/pgvector with a local bge-small embedding service (`astrisk-embedding.service`, active). See [api/library.go](api/library.go), [docs/corpus.md](docs/corpus.md) and [deploy/astrisk-embedding.service](deploy/astrisk-embedding.service).

### Inferences
- There is no signed-out landing page, public Panchang or public kundali. Search engines and first-time visitors see only a login form, which bears on SEO and acquisition (see section 4).
- Chat currently runs in the "grounded / no-LLM" mode in production, because the LLM unit is not enabled and `LLM_BASE_URL` is unset.

### Gaps
- I did not verify whether `/api/auth/register` is open to anyone or invite-gated. `/api/auth/options` exists, so registration options may be configurable.
- Feature quality was not exercised; I ran no services.

## 2. Operations: hosting, backups, monitoring, email, secrets, rate limits

### Takeaway
Production is a single WSL2 laptop running user-level systemd. Cloudflare Tunnel exposes the app at astrisk.space, with a 5-minute self-healing healthcheck. Daily `pg_dump` backups are kept **only on the same disk**. The offsite script exists but is not scheduled or configured, and alerting, SMTP, the grievance contact and the admin TOTP key file are not wired in the installed units.

### Cited Findings
- **Topology**: `panchang.service` runs `bin/panchang-api` (Go), serving the API and the built SPA (`WEB_DIST=web/dist`). It uses a native Postgres 16 on a Unix socket in `.runtime` port 55432 (`postgres-native.service`, `listen_addresses=''`). See [deploy/panchang.service](deploy/panchang.service) and [deploy/postgres-native.service](deploy/postgres-native.service). The production drop-in sets `HTTP_ADDR=127.0.0.1:3000`, `COOKIE_SECURE=true` and `TRUSTED_PROXY_HEADER=CF-Connecting-IP`. See [deploy/astrisk-production.conf](deploy/astrisk-production.conf), installed as `panchang.service.d/production.conf`.
- **Public edge**: `astrisk-cloudflare.service` runs cloudflared (`--protocol http2`). Its ingress sends `astrisk.space` and `www.astrisk.space` to `http://127.0.0.1:3000` (`.runtime/cloudflared/config.yml`). See [deploy/astrisk-cloudflare.service](deploy/astrisk-cloudflare.service) and [deploy/cloudflared-config.example.yml](deploy/cloudflared-config.example.yml). Alternatives in the repo are a Caddy edge (`astrisk-edge.service`) and a localhost.run SSH tunnel (`astrisk-tunnel.service`). **Neither is installed** in `~/.config/systemd/user`.
- Enabled at boot (`default.target.wants`): astrisk-cloudflare, astrisk-embedding, astrisk-translate, panchang, postgres-native. Timers: astrisk-backup.timer, astrisk-health.timer. On 2026-12-15, `systemctl --user is-active` showed panchang, cloudflare, translate and embedding active, and astrisk-llm inactive.
- WSL autostart relies on [scripts/install-windows-startup.ps1](scripts/install-windows-startup.ps1), and [scripts/start-native.sh](scripts/start-native.sh) runs the migrations ([docs/matrimony.md](docs/matrimony.md) line 41).
- **Security headers** (X-Frame-Options and others) are set only in [deploy/Caddyfile](deploy/Caddyfile) and [deploy/Caddyfile.wsl](deploy/Caddyfile.wsl). Cloudflare goes straight to :3000 and the Go code sets no CSP, HSTS or X-Frame-Options (grep of api/ and cmd/ found none).
- **Healthcheck** ([scripts/healthcheck.sh](scripts/healthcheck.sh), every 5 min via [deploy/astrisk-health.timer](deploy/astrisk-health.timer)):
  - restarts the API if `127.0.0.1:3000/healthz` fails;
  - runs a plpgsql probe (added after a December 2026 Ubuntu postgresql-16 update silently broke triggers);
  - alerts on urgent matrimony reports past the 2-hour IT Rules deadline;
  - restarts the embedding and translate services;
  - restarts the tunnel if `https://astrisk.space/healthz` fails.
- **Alerting**: alerts are posted only `if [[ -n "${ALERT_URL:-}" ]]` (suggested: ntfy.sh). The installed `astrisk-health.service` is identical to the repo copy and sets **no `ALERT_URL`**, so alerts go only to the journal. The 2-hour matrimony deadline alert has nowhere to go. See [scripts/healthcheck.sh](scripts/healthcheck.sh) and [deploy/astrisk-health.service](deploy/astrisk-health.service).
- The plpgsql alert text says "See docs/operations.md", **but that file does not exist** (docs/ has no operations.md).
- **Backups**: [scripts/backup-native.sh](scripts/backup-native.sh) takes a `pg_dump --format=custom` into `.runtime/backups`, checks it with `pg_restore --list`, writes a sha256 and retains every dump ("Retain all backups by default"). The script itself notes: "These local archives need a separate protected off-device copy for disk failure."
  - Schedule: daily 03:00 UTC, `Persistent=true` ([deploy/astrisk-backup.timer](deploy/astrisk-backup.timer)).
  - On 2026-12-15: 29 local `.dump` files of about 1.2 MB each, the latest `astrisk-20261215T071643Z.dump`. Dec 13 is missing from the recent listing, because the timer catches up after the laptop was off. The next run is 2026-12-16 03:02 UTC.
- **Offsite**: [scripts/offsite-backup.sh](scripts/offsite-backup.sh) GPG-encrypts (AES256) the newest dump and copies it via `RCLONE_REMOTE` or `OFFSITE_DIR`. It has **no systemd unit or timer**. `rclone` is not installed (`which rclone` found nothing) and `.runtime/backups` holds no `.gpg` files. **All backups are on the same laptop disk as production.**
- **Restore testing**: [scripts/restore-native-test.sh](scripts/restore-native-test.sh) checks the sha256, restores into a throwaway database, counts `member_accounts` and `astro_corpus`, then drops it. It is manual only, with no schedule and no record of a recent run found.
- **Logging**: the server uses Go `slog.Default()` (`NewServerWithReading(..., nil, ...)` in [cmd/panchang-api/main.go](cmd/panchang-api/main.go), and [api/server.go](api/server.go) defaults a nil logger to `slog.Default()`). Output goes to stderr, which lands in the user journald. The breach runbook says to keep evidence from `journalctl --user` and Postgres logs ([docs/privacy-operations.md](docs/privacy-operations.md)). Postgres logs to `.runtime/postgres.log`. No log shipping or retention policy was found.
- **Monitoring**: besides the local healthcheck, the superadmin console has an Operations view (`GET /api/admin/operations`, [api/admin_operations.go](api/admin_operations.go)). [docs/non-ai-delivery-plan.md](docs/non-ai-delivery-plan.md) lines 21–22 describe it as covering sessions, active matrimony profiles, missing birthplaces, the interest cohort, old reports, pending photo-review age and provider readiness. No external uptime monitor was found.
- **Email**: SMTP comes from `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM` and `PUBLIC_ORIGIN` ([api/email.go](api/email.go)). STARTTLS with certificate validation is mandatory. The intended setup is a mode-600 EnvironmentFile ([deploy/email.env.example](deploy/email.env.example): "No delivery is enabled with missing values"). The installed `panchang.service.d` drop-ins have **no EnvironmentFile and no SMTP variables**, so email delivery (verification, password reset) appears unconfigured in production. [docs/superadmin.md](docs/superadmin.md) line 39 has a fallback (`scripts/recover-superadmin.mjs`) for when "email delivery is unavailable".
- **SMS**: phone OTP uses Twilio Verify (`TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_VERIFY_SERVICE_SID`). It is not present in the installed drop-ins.
- **Secrets handling**: everything is configured through environment variables (`DATABASE_URL`, `OPENAI_API_KEY`, `EMBEDDING_API_KEY`, `CONTACT_ENCRYPTION_KEY`, `ADMIN_TOTP_KEY_FILE`, SMTP and Twilio, per a grep of api/, cmd/, reading/ and corpus/). `.gitignore` excludes `.env` and `.runtime/`. Admin TOTP secrets and per-account secrets are AES-GCM encrypted with account-bound associated data ([docs/superadmin.md](docs/superadmin.md) line 16). The breach runbook mentions rotating secrets in an `app_secrets` table. The **`ADMIN_TOTP_KEY_FILE` drop-in ([deploy/panchang-admin-security.conf](deploy/panchang-admin-security.conf)) is not installed** in `panchang.service.d`, and I did not verify whether the code falls back to a DB-stored key. Session cookie `antariksha_session`: HttpOnly, SameSite=Strict, Path=/api, Secure behind the proxy ([api/accounts.go](api/accounts.go)).
- **Rate limits**: in-memory per-IP limiter ([api/features.go](api/features.go) `limit()`, `Retry-After: 20`), applied to:

  | Endpoint | Limit |
  |---|---|
  | chat | 20/min |
  | match, match/chat | 30/min |
  | muhurta | 30/min |
  | library | 60/min |
  | email reset-request | 5/min |
  | reset/verify | 10/min |
  | auth/recover | 5/min |
  | account routes | per-route ([api/accounts.go](api/accounts.go) line 58) |
  | community routes | wrapped ([api/community.go](api/community.go) line 25) |

  There are extra budgets for match (4), admin (20) and security (10) ([api/server.go](api/server.go)). `RATE_LIMIT_SCALE` env exists. The client IP comes from `CF-Connecting-IP` via `TRUSTED_PROXY_HEADER`.
- Hardware context: the laptop has no GPU and 5 GB RAM (user memory note). The memory caps are LLM 2600M, translate 2G and embedding 1G ([deploy/](deploy/), `~/.config/systemd/user/astrisk-llm.service`).

### Inferences
- **Single point of failure**: production, database and every backup live on one WSL laptop. Losing the disk or the laptop loses all member data. Offsite copy plus a scheduled restore test is the top ops gap.
- Uptime depends on the laptop being on and online. The healthcheck can't report an outage of the laptop itself, because it runs on the same machine. An external uptime monitor (and setting `ALERT_URL`) is needed.
- Enabling the LLM alongside translate and embedding (2.6 + 2 + 1 GB caps) on a 5 GB machine is risky.
- Email-dependent flows (verify, reset) likely don't work in production until SMTP is configured.

### Gaps
- I did not inspect the Cloudflare dashboard: WAF, HSTS, bot protection and caching rules are unknown.
- I did not read journald retention settings or any Postgres log rotation.
- Whether `GRIEVANCE_EMAIL`, SMTP or Twilio values are injected some other way (for example a global user environment) was not checked. Only the unit drop-ins were inspected, and secret values were deliberately not read.
- I found no evidence of when `restore-native-test.sh` last ran.

## 3. Legal and content pages

### Takeaway
There is a short privacy text inside Me → Privacy, a Grievance Officer endpoint and Safety page inside Matrimony, and a reading disclaimer. There is **no Terms of Service, no standalone public privacy policy, no cookie notice, and no legal links on the login screen**. The grievance contact has no real email configured.

### Cited Findings
- The privacy text is embedded in Me → Privacy and data ([web/src/ui/privacy/PrivacyPage.tsx](web/src/ui/privacy/PrivacyPage.tsx)). It covers:
  - "Free, with no payments"
  - what is stored on device and server
  - LLM provider disclosure ("If a language model is enabled, questions and chart facts are sent to that provider")
  - the SMS provider
  - admin visibility
  - adult opt-in for community and matrimony
  - deletion
  - credits: Swiss Ephemeris (AGPL), GeoNames CC BY 4.0, and the Brihat Jataka translation (public domain).
- That page is reachable only after sign-in (the whole app is gated; see section 1).
- The login page has no privacy, terms or age text (grep of [web/src/ui/LoginPage.tsx](web/src/ui/LoginPage.tsx) for privacy/terms/grievance/adult found nothing).
- No Terms of Service or Terms of Use page or text was found in web/src (grep for "terms of").
- **Grievance**: `GET /api/grievance` (public) returns `GRIEVANCE_NAME` (default "Grievance Officer, Astrisk") and `GRIEVANCE_EMAIL` (no default) ([api/matrimony_dating.go](api/matrimony_dating.go) lines 465–470). It is shown in Matrimony → Safety ([web/src/ui/matrimony/Safety.tsx](web/src/ui/matrimony/Safety.tsx)). [docs/privacy-operations.md](docs/privacy-operations.md) marks it "**needs a real contact**". `GRIEVANCE_EMAIL` is not set in the installed drop-ins.
- **Disclaimers**: the reading panel renders a server-supplied `r.disclaimer` ([web/src/ui/kundali/ReadingPanel.tsx](web/src/ui/kundali/ReadingPanel.tsx) line 45). The LLM evaluation flagged answers that were "missing disclaimer" ([docs/llm.md](docs/llm.md)). Forecasting policy: "Future predictions are windows and themes, never events" ([docs/forecasting.md](docs/forecasting.md) line 92).
- **Cookies**: there is one first-party, strictly necessary session cookie, `antariksha_session` ([api/accounts.go](api/accounts.go) line 147). There is no cookie banner, and none was found in web/src. Google Fonts are loaded from fonts.googleapis.com ([web/index.html](web/index.html)), a third-party request that the privacy text doesn't mention.
- **DPDP/IT Rules status table** ([docs/privacy-operations.md](docs/privacy-operations.md)): done for per-purpose consents, the marriage-intent declaration, ages 21+ (matrimony) and 18+ (community), export, erasure, correction, the 2-hour takedown auto-hide and IP retention for account life plus 1 year. The breach notice is a "process" (runbook: 72h to the Data Protection Board, 6h to CERT-In). Nominee is listed as "not yet / todo before May 2027". **However, the code now has nominee support**: migration [db/migrations/000027_member_nominee.up.sql](db/migrations/000027_member_nominee.up.sql) and `GET/PUT/DELETE /api/me/nominee`. The doc is stale on this row.

### Inferences
- Before a public launch: a public Privacy Policy and Terms (with astrology "for guidance, not professional advice" and matrimony-specific terms), links to them on the login and sign-up page, an age gate statement at sign-up, and a real Grievance Officer email. The IT Rules and the matrimonial advisory expect the grievance contact to be published prominently, not only inside a signed-in tab.
- Self-hosting fonts would remove the undisclosed third-party transfer.

### Gaps
- Whether a disclaimer string is always populated server-side was not verified in `reading/`.
- I found no DPO or contact page and no "About" page.

## 4. SEO and PWA

### Takeaway
It is an installable PWA with a manifest, icons and a minimal service worker for push only. It is a client-rendered SPA with hash routing, no SSR, no robots.txt and no sitemap, and every content route sits behind login. It has effectively no SEO surface beyond one meta description.

### Cited Findings
- [web/index.html](web/index.html) has a meta description, canonical `https://astrisk.space/`, theme-color, apple-touch-icon, and og:site_name, og:title, og:type and og:url. There is **no og:image or Twitter card**. The body is an empty `<div id="root">`, with the script at `/src/main.tsx` (Vite SPA, no SSR).
- [web/public/manifest.webmanifest](web/public/manifest.webmanifest): name "Astrisk · Kundali, Panchang & Matrimony", `start_url: /#kundali`, standalone, 192, 512 and maskable icons.
- [web/public/sw.js](web/public/sw.js) (27 lines) handles push and notificationclick. It has a no-op fetch handler "makes the app installable" and "deliberately does not cache API responses", so there is no offline mode.
- `web/public` holds no robots.txt or sitemap, and grep of web/src, api and deploy found no reference to either.
- Routing is hash-based (`#section/sub`) ([web/src/lib/router.ts](web/src/lib/router.ts)), so crawlers can't index distinct pages.
- Sections are lazy-loaded "so the first screen is small on mobile data" ([web/src/App.tsx](web/src/App.tsx)).

### Inferences
- An SEO strategy (for example public, crawlable Panchang or festival pages with path URLs and pre-rendering) would be new work.

### Gaps
- Lighthouse and performance scores were not measured.

## 5. Analytics and error tracking

### Takeaway
There is none: no product analytics and no client or server error tracking.

### Cited Findings
- I grepped web/src, web/index.html, web/package.json, api, cmd and go.mod for sentry, posthog, plausible, google-analytics, gtag, umami, matomo, datadog, newrelic and opentelemetry. **There were no matches.** The web runtime dependencies are only react, react-dom, three and react-three ([web/package.json](web/package.json)).
- The client has a React `ErrorBoundary` per section ([web/src/ui/common/ErrorBoundary.tsx](web/src/ui/common/ErrorBoundary.tsx), used in [web/src/App.tsx](web/src/App.tsx)). The server has a `recoverer` middleware ([api/server.go](api/server.go) `Handler()`). Both are local only.
- The only built-in metrics are the admin summary, operations, forecast-accuracy and matrimony-stats endpoints ([api/admin.go](api/admin.go), [api/admin_operations.go](api/admin_operations.go), [api/forecast_feedback.go](api/forecast_feedback.go)).

### Inferences
- A privacy-respecting analytics tool (self-hosted or cookieless) and error reporting would be needed to run a launch and measure the funnel. The privacy text would need updating to match.

### Gaps
- None beyond the above.

## 6. Tests and CI

### Takeaway
There is a substantial test suite: about 134 Go test functions, 14 Playwright specs with about 38 tests, and 4 vitest files. There is **no CI**: no `.github/` directory, so tests run only by hand.

### Cited Findings
- Go `_test.go` files: api 22, api/places 1, corpus 5, divination 1, engine 12, reading 5. That is 134 `func Test*`. `make test` runs `go test ./...` ([Makefile](Makefile)). The engine has reference tests against known charts and panchang ([engine/chart_reference_test.go](engine/chart_reference_test.go), [engine/panchang_reference_test.go](engine/panchang_reference_test.go)).
- DB-backed tests need `ACCOUNT_TEST_DATABASE_URL` or `CORPUS_TEST_DATABASE_URL` and the helper [scripts/test-db.sh](scripts/test-db.sh).
- Playwright: 14 specs in [web/tests/](web/tests/): app, account, account-access, admin, admin-entry, ask-astrisk, assistance, biodata, chart-storage, character, community, match-explanation, matrimony, readings. About 38 `test(` calls. Run via `npm run test:e2e` and [scripts/test-browser.sh](scripts/test-browser.sh).
- Vitest: 4 `*.test.ts*` files in web/src, including [web/src/ui-rules.test.ts](web/src/ui-rules.test.ts). Plus [scripts/recover-superadmin.test.mjs](scripts/recover-superadmin.test.mjs).
- No CI: `ls -a` shows no `.github`, and no GitLab, Drone or Woodpecker config exists. Remote is `github.com/shiva0126/antariksha`.
- Releases appear to be staged as copies under `.runtime/releases/` (for example `access-security`, `birth-time-accuracy-d10a2fb`), each holding its own copy of the test files.

### Inferences
- Add a GitHub Actions workflow (go test, vitest, tsc build, and Playwright against a disposable Postgres) as a cheap launch-hardening step. Deploys appear to be manual builds on the laptop.

### Gaps
- I did not run the tests, so I don't know the current pass or fail state. The deploy procedure for `.runtime/releases` was not documented in the files I read.

## 7. Known open items in docs and reports

### Takeaway
Docs list a modest set of open items: social OAuth, video and stories, some panchang variants, Tajika and Sahams, nominee (now actually built) and a real grievance contact. The matrimony discovery report's P0 and P1 list appears largely implemented in migrations 24–26.

### Cited Findings
- [docs/privacy-operations.md](docs/privacy-operations.md): "Grievance Officer ... **needs a real contact**". Nominee is "not yet / todo before May 2027" (stale; see section 3). Most DPDP Rules 2025 duties apply from about 13 May 2027. The IT (Amendment) Rules 2026 apply now.
- [docs/community-matrimony-plan.md](docs/community-matrimony-plan.md) line 61: "Remaining roadmap (not implemented): provider OAuth/imports and automated public-profile discovery, video/stories, push notifications, advanced..." Push notifications now exist (`/api/push/*`, sw.js), so that part is stale. Line 235: "Proposed table groups (versioned migrations, not yet applied)".
- [README.md](README.md) line 24: "external social OAuth connections remain pending".
- [docs/community-operations.md](docs/community-operations.md) line 42: some family-assistance notifications "are not yet emitted; pending grants appear in the Family assistance tab".
- [docs/frontend.md](docs/frontend.md) line 15: Kundali, Matching, Matrimony and Community pages are "not yet moved to `features/`" (code-organisation debt).
- [docs/forecasting.md](docs/forecasting.md) line 118: "Not yet: Sahams, Tajika yogas (Ithasala, Isharaffa)".
- [docs/validation.md](docs/validation.md) line 72: the panchang variants listed in section 1.
- [docs/llm.md](docs/llm.md): the local 0.6B model is slow (median 104 s), with 2 of 6 answers missing the disclaimer and some garbled facts.
- [reports/Dating style matrimony discovery.md](reports/Dating%20style%20matrimony%20discovery.md) has a 19-item change list:
  - P0 (about 8–10 dev-days): auto-match on reciprocal like, marriage-intent plus unbundled consents, a 21+ matrimony floor, IT-Rules-timed reporting, publishing the Grievance Officer/DPO with 24h and 7-day SLAs, and fixing moderator photo access.
  - P1 (about 4–5 weeks): a "looking for" gate, daily picks, a card UI, "Likes you", interest expiry, horoscope on cards, and chat read receipts plus scam nudges.
  - P2 (about 4–6 weeks): phone and other verification badges, photo privacy, interest controls, family introductions, DPDP ops by May 2027, and duplicate-photo detection.
  - Its conclusion: "Without a price barrier, verification, rate limits, scam nudges and fast reporting are the only spam filter."
- Evidence that much of the report is implemented:
  - migrations `000024_matrimony_dating`, `000025_matrimony_privacy`, `000026_matrimony_alerts_feedback` and `000027_member_nominee`;
  - routes `/api/matrimony/picks`, `/likes`, `/report/{subject}`, `/verification`, `/consents` and `/feedback`;
  - the `expires_at` column in `000024`;
  - [api/photo_privacy.go](api/photo_privacy.go);
  - healthcheck enforcement of the 2-hour deadline;
  - the privacy-operations table marking consents, intent, 21+ and 2-hour takedown as done.

  Only the Grievance contact remains flagged as open.

### Inferences
- The remaining legal-compliance blocker from the report is operational (a named grievance and DPO email), not code.
- I didn't verify item-by-item whether every P1 and P2 item shipped. Stale docs (nominee, push) suggest the docs trail the code.

### Gaps
- I did not trace the code for P1 and P2 items such as scam-keyword nudges, perceptual-hash duplicate detection and DigiLocker. Status is unknown.

## Summary list: gaps relevant to going live (from the findings above)
1. **Backups only on the production laptop.** Offsite script unscheduled, rclone not installed, and restore tests manual with no recorded run.
2. **No alerting destination.** `ALERT_URL` is unset, and there is no external uptime monitor. The healthcheck can't report the laptop being down, and the 2-hour matrimony deadline alerts go only to the journal.
3. **Single-host hosting** on WSL with 5 GB RAM and no GPU. Uptime depends on the laptop.
4. **Email (SMTP) and SMS (Twilio)** appear unconfigured in the installed units, so verification and password reset flows likely don't work.
5. **Grievance Officer email unset.** There are no public Terms of Service, no public privacy policy, no legal links or age statement on the login screen, and no cookie or third-party (Google Fonts) disclosure.
6. **No security headers on the live path.** Cloudflare connects straight to Go :3000, bypassing the Caddyfile headers.
7. **No analytics and no error tracking.**
8. **No CI.** Tests are manual.
9. **No SEO surface.** All content is login-gated, routing is hash-based, there is no SSR, robots.txt or sitemap, and there is no og:image.
10. **LLM chat disabled** in production. The local 0.6B model is slow and unreliable per docs/llm.md.
11. **Ops docs gaps.** `docs/operations.md` is referenced but missing. privacy-operations.md and community-matrimony-plan.md are stale (nominee, push). The `ADMIN_TOTP_KEY_FILE` drop-in is not installed.

## 8. Feature additions: what competitors offer that Astrisk lacks (added 2026-12-16 on user request)

### Takeaway
Astrisk already matches most of what the big Indian apps offer: varga charts to D60, Shadbala, Ashtakavarga, Varshaphal, Choghadiya/Hora, Sade Sati, Kaal Sarp, guna matching, nine UI languages, printable reports and biodata, and an AI chat. The clearest additions are the free retention and acquisition features the market expects:
- a daily rashi horoscope that works without a birth chart
- public Panchang and festival pages
- one-tap WhatsApp sharing
- downloadable PDF kundali
- a choice of ayanamsa and a KP system
- an eclipse/festival calendar with reminders

The paid features rivals rely on (astrologer calls, remedies, gemstones) conflict with Astrisk's stated "free, no remedies" stance.

### Cited Findings
- AstroSage Kundli's listing advertises:
  - Rasi and Navamsa charts, KP system charts and Varshphal
  - a choice of Lahiri, Raman, KP and Sayan ayanamsa
  - daily, weekly, monthly and yearly moon-sign horoscopes
  - reports on Mangal Dosh, Sade Sati, Kaal Sarp and Lal Kitab remedies
  - AI chat, free Kundli PDF downloads and cloud sync

  Sources: [App Store](https://apps.apple.com/app/id824705526); [The Quint 2026 roundup (brand studio)](https://www.thequint.com/brandstudio/top-best-astrology-apps-india-2026).
- Drik Panchang's app advertises:
  - festival, holiday and fasting lists (Ekadashi, Pradosham, Purnima)
  - all solar and lunar eclipse dates
  - Choghadiya, Shubh Hora and Udaya Lagna with a countdown timer for the running muhurta
  - Ashta Kuta matching
  - English and Hindi

  Source: [App Store](https://apps.apple.com/app/id1321271821).
- Roundups say the common daily-habit features are rashifal with lucky number and colour, daily Panchang and muhurat, multilingual janam kundli, and daily tarot. AstroTalk adds camera palmistry. Monetisation is through live astrologer chat or call and paid reports. Reviewers complain about ads and being pushed toward paid consultations. These are brand-studio or sponsored sources, not usage data. Sources: [The Week 2026](https://www.theweek.in/konnect/leisure/2026/10/08/best-astrology-apps-in-india.html); [Daily Excelsior](https://www.dailyexcelsior.com/best-astrology-app-in-india-comparing-10-apps-for-features-accuracy-and-consultation-options/); [ClickAstro listing](https://apps.apple.com/us/app/-/id1444986768).
- What Astrisk already has (repo grep):
  - Choghadiya (8 files) and Hora
  - Sade Sati (14 files)
  - Kaal Sarp ([engine/yogas.go](engine/yogas.go))
  - Mangal/Kuja dosha (34 files)
  - Navamsa/vargas
  - eclipses in transits ([engine/transit.go](engine/transit.go), [web/src/ui/kundali/TimingTab.tsx](web/src/ui/kundali/TimingTab.tsx))
  - Ekadashi in festivals
  - printable reports ([web/src/ui/kundali/ReportView.tsx](web/src/ui/kundali/ReportView.tsx), [web/src/ui/matrimony/BiodataPrint.tsx](web/src/ui/matrimony/BiodataPrint.tsx))
  - tarot and numerology (`POST /api/tarot`, `/api/numerology`)
  - nine languages: en, hi, mr, kn, ta, te, ml, gu, bn ([web/src/i18n/index.tsx](web/src/i18n/index.tsx))
- What Astrisk lacks (repo grep):
  - **Ayanamsa:** only Lahiri. `api/server.go` line 100–101 rejects others with "only lahiri ayanamsa is supported".
  - **KP:** no Krishnamurti/KP system.
  - **Daily horoscope:** no rashifal or daily rashi horoscope feature.
  - **Sharing:** no `navigator.share` or WhatsApp share in web/src.
  - **PDF download:** none. The "PDF" route is the browser print dialog.
  - **Muhurta countdown:** no "current muhurta" timer found.
  - **Palmistry and astrologer marketplace:** neither exists.
- The privacy page states Astrisk "takes no payment, has no premium tier and sells no remedies, gemstones or consultations" ([web/src/ui/privacy/PrivacyPage.tsx](web/src/ui/privacy/PrivacyPage.tsx)).

### Inferences (suggested additions, ordered by value against effort; grounded in the gaps above)
1. **Public, crawlable Panchang, festival and eclipse pages** (path URLs, pre-rendered daily) plus a **daily rashi horoscope** for the 12 moon signs, readable without signing in. These are the main free entry points for rivals. Today everything is login-gated (section 1), so this is also the SEO fix (section 4). The engine and festival code already exist. The work is a public route allow-list in `api/auth_gate.go` plus static pages.
2. **Share cards**: `navigator.share` or a WhatsApp link with an OG image for the kundali summary, match score, today's Panchang and biodata. This is cheap and drives growth, especially for matrimony and family use.
3. **Real PDF export** of the kundali report and biodata, generated server-side or client-side. Rivals advertise it as free.
4. **Daily habit loop**: push or email "today's Panchang plus your transit note" and festival or eclipse reminders. Push, transit alerts and `calendar.ics` already exist ([api/notifications.go](api/notifications.go), [api/transit_alerts.go](api/transit_alerts.go)). Add a live muhurta countdown on Panchang Today.
5. **Ayanamsa choice (Raman, KP, Sayana) and then a KP chart.** Swiss Ephemeris supports several ayanamsas. The API currently hard-rejects anything but Lahiri. This matters to serious users.
6. **Fix the docs/validation.md Panchang gaps** (Bhadra, named Ekadashis, Purnimanta and regional variants). A Panchang that matches Drik's dates matters more for trust than new features.
7. **Matrimony follow-ups** from the discovery report's P1 and P2 items not yet verified: scam nudges, verification badges, duplicate-photo detection.
8. **Defer**: palmistry (camera ML on a 5 GB, no-GPU laptop), live astrologer marketplace, remedies and gemstones. They conflict with the free, no-remedies positioning and the hardware limits (section 2).
- Launch-readiness items (backups, alerting, legal pages) should come before new features. A public launch with feature 1 increases traffic on the single laptop.

### Gaps
- No usage data shows which features Indian users actually value most. The sources are app-store listings and sponsored roundups.
- I did not check whether existing features are shown prominently enough to count. For example, Mangal dosha appears in 34 files, but I did not check its UI.
