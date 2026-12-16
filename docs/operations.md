# Operations

Astrisk runs as systemd **user** services on one machine, reached through a
Cloudflare Tunnel. `scripts/healthcheck.sh` (every 5 minutes) restarts what is
down and posts alerts to `ALERT_URL` when set.

## Services

| Unit | What | Port |
|---|---|---|
| `postgres-native.service` | PostgreSQL 16 + pgvector, `.runtime/postgres`, socket in `.runtime` | 55432 (socket only) |
| `panchang.service` | Go API and web app (`bin/panchang-api`, `web/dist`) | 3000 |
| `astrisk-embedding.service` | library search model | 18091 |
| `astrisk-translate.service` | IndicTrans2 translation | 18093 |
| `astrisk-cloudflare.service` | tunnel to astrisk.space | — |
| `astrisk-health.timer` | health check every 5 minutes | — |
| `astrisk-backup.timer` | `pg_dump` at 03:00 UTC to `.runtime/backups` | — |
| `astrisk-offsite-backup.timer` | encrypted copy at 03:30 UTC to D: and OneDrive | — |

Status: `systemctl --user status 'astrisk-*' panchang postgres-native`.
Logs: `journalctl --user -u panchang -f`.

## Deploy

1. Commit, then build from a clean checkout (`git worktree add`), so local
   uncommitted work is never shipped.
2. Back up: `pg_dump -Fc` to `.runtime/full-before-<time>.dump`; copy
   `bin/panchang-api` and `web/dist` to `.runtime/*-before-<time>`.
3. Migrate: `PGHOST=$PWD/.runtime PGPORT=55432 PGUSER=panchang PSQL=<pgdist>/psql scripts/migrate.sh panchang`.
4. Swap `bin/panchang-api` and `web/dist`, `systemctl --user restart panchang`,
   check `https://astrisk.space/healthz`.
5. Roll back: restore the `*-before-<time>` binary and dist and restart; a
   migration is rolled back with its `.down.sql` or by restoring the dump.

Before deploying run the Go tests, `npm test`, `npx tsc -b` and
`scripts/test-browser.sh` (disposable `panchang_test` database, never the live
one). GitHub Actions runs the Go and web checks on every push.

## Backups and restore

- Daily dump: `.runtime/backups/astrisk-*.dump` with `.sha256`.
- Off-site: `scripts/offsite-backup.sh`, encrypted with AES-256 using
  `~/.config/astrisk/backup-passphrase`; destinations in
  `~/.config/astrisk/offsite.env` (`OFFSITE_DIR`, `RCLONE_REMOTE`, `KEEP`).
  **Keep a copy of the passphrase off this machine** (a password manager):
  without it the off-site copies cannot be read.
- Restore test (monthly): decrypt with
  `gpg --pinentry-mode loopback --passphrase-file ~/.config/astrisk/backup-passphrase -d -o x.dump <file>.gpg`,
  then `scripts/restore-native-test.sh /abs/path/x.dump` (restores into a new
  disposable database, never over production).
- Full restore: stop `panchang`, `pg_restore --clean --if-exists -d panchang x.dump`,
  start `panchang`.

## Alerts and the 2-hour rule

Set `ALERT_URL` (for example an ntfy.sh topic) in a drop-in for
`astrisk-health.service`. The health check alerts when:
- the API, translation or search model, or tunnel was down;
- database trigger functions fail (plpgsql), which silently breaks messages,
  interests and blocks;
- an urgent matrimony report (impersonation, intimate images, under 21) is past
  its 2-hour deadline (IT Rules 2026). Moderators also get an email/phone
  alert the moment such a report arrives.

## Incidents

- **Security incident:** report to CERT-In within **6 hours** (incident@cert-in.org.in).
- **Personal data breach:** tell affected members without delay; report to
  the Data Protection Board within **72 hours** (DPDP Rules). See
  `docs/privacy-operations.md`.
- **Secret rotation:** `app_secrets` (VAPID keys), the session signing key,
  the admin TOTP key file, the tunnel token, `email.env`, the backup
  passphrase (re-encrypt future backups; old ones need the old passphrase).

## Known single points of failure

Everything runs on one laptop. If it is off or asleep the site is down. The
plan to move to a server is in `reports/Astrisk launch readiness roadmap.md`.
