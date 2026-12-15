#!/usr/bin/env bash
# Checks Astrisk every few minutes (astrisk-health.timer) and restarts what is
# down: the API, the local embedding model and the Cloudflare tunnel. With
# ALERT_URL set (for example a free https://ntfy.sh/<your-topic>), it also
# posts a one-line alert when something had to be restarted or stays down.
set -uo pipefail
PUBLIC_URL="${PUBLIC_URL:-https://astrisk.space/healthz}"
alert() {
  echo "$1"
  if [[ -n "${ALERT_URL:-}" ]]; then curl -fsS -m 10 -d "Astrisk: $1" "$ALERT_URL" >/dev/null || true; fi
}
ok() { curl -fsS -m 10 -o /dev/null "$1"; }
restart() { systemctl --user restart "$1"; sleep "${2:-5}"; }

if ! ok http://127.0.0.1:3000/healthz; then
  restart panchang.service 8
  if ok http://127.0.0.1:3000/healthz; then alert "API was down and has been restarted."; else alert "API is down and did not recover after a restart."; exit 1; fi
fi
# Database functions (triggers on messages, interests, follows, blocks) need
# plpgsql; a server whose libraries no longer match its binary fails them
# silently while /healthz stays green (seen after an Ubuntu postgresql-16
# update in December 2026).
PG="$HOME/panchang/.runtime/pgdist/usr/lib/postgresql/16/bin/psql"
if [[ -x "$PG" ]] && ! "$PG" -h "$HOME/panchang/.runtime" -p 55432 -U panchang panchang -Atqc 'DO $$ BEGIN PERFORM 1; END $$' >/dev/null 2>&1; then
  alert "Database functions (plpgsql) are failing: messages and interests cannot be saved. See docs/operations.md."
fi
# Urgent matrimony reports must be acted on within 2 hours (IT Rules 2026).
if [[ -x "$PG" ]]; then
  overdue=$("$PG" -h "$HOME/panchang/.runtime" -p 55432 -U panchang panchang -Atqc "SELECT count(*) FROM matrimony_reports WHERE status='open' AND auto_hidden AND due_at < now()" 2>/dev/null || echo 0)
  if [[ "${overdue:-0}" -gt 0 ]]; then alert "$overdue urgent matrimony report(s) are past the 2-hour deadline. Review them in Admin > Moderation."; fi
fi
if systemctl --user is-enabled --quiet astrisk-embedding.service && ! ok http://127.0.0.1:18091/healthz; then
  restart astrisk-embedding.service 20
  ok http://127.0.0.1:18091/healthz && alert "Embedding model was down and has been restarted." || alert "Embedding model is down; chat still works without library search."
fi
if systemctl --user is-enabled --quiet astrisk-translate.service && ! ok http://127.0.0.1:18093/healthz; then
  restart astrisk-translate.service 60
  ok http://127.0.0.1:18093/healthz && alert "Translation model was down and has been restarted." || alert "Translation model is down; chat answers fall back to English."
fi
if systemctl --user is-enabled --quiet astrisk-cloudflare.service && ! ok "$PUBLIC_URL"; then
  sleep 20
  if ! ok "$PUBLIC_URL"; then
    restart astrisk-cloudflare.service 20
    ok "$PUBLIC_URL" && alert "Public site was unreachable; the tunnel was restarted." || alert "Public site is unreachable (internet or Cloudflare). The app is running locally."
  fi
fi
exit 0
