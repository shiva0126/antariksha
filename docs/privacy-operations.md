# Privacy operations (DPDP Act 2023, IT Rules, matrimonial-site advisory)

Most DPDP Rules 2025 duties apply from about **13 May 2027**; the IT (Amendment)
Rules 2026 apply now. Status of each duty in Astrisk:

| Duty | Where | Status |
|---|---|---|
| Separate, withdrawable consent per purpose | `matrimony_consents`; My matrimony profile → Visibility | done |
| Marriage-intent declaration (2016 advisory) | consent `intent` | done |
| Minimum age: matrimony 21+, community 18+ | `matrimony_visible`, `adultMatrimony` | done |
| Data export (access) | `GET /api/me/export` (includes consents, interests, reports, IP records) | done |
| Erasure | Me → Privacy → delete all my data (cascades) | done |
| Correction | profile editors | done |
| Grievance Officer, 24h acknowledgement, 7-day resolution | `GET /api/grievance` (set `GRIEVANCE_NAME`, `GRIEVANCE_EMAIL`), public page `/legal/grievance.html`, Matrimony → Safety | **needs a real contact** |
| Public Privacy, Terms, Disclaimer pages | `/legal/*.html`, linked from sign-in; 18+ stated at sign-up | drafted; owner or lawyer review pending |
| Ask Astrisk notice | first-use acknowledgement (`member_acknowledgements`, migration 28), persistent "automated, may be wrong" label; Tele-MANAS 14416 on self-harm messages | done |
| Deletion confirmation email | sent to verified emails on account deletion | done (needs email delivery configured) |
| Impersonation / intimate-image takedown within 2 hours | report categories auto-hide the profile; moderation queue sorted by deadline | done |
| Creator IP kept for account life + 1 year | `member_ip_log`, purged hourly by `matrimonyHousekeeping` | done |
| Breach notice to users "without delay", Board report within 72h | runbook below | process |
| Nominee (DPDP s.14) | Me → Privacy, `member_nominees` (migration 27), in the export | done |

## Breach runbook

1. Contain: stop the affected service; rotate secrets in `app_secrets` and the
   session key; keep the evidence (`journalctl --user`, Postgres logs).
2. Within hours: list affected accounts and data types from the logs.
3. Without delay: email affected members (what, when, what we did, what they
   should do). Within 72 hours: report to the Data Protection Board.
4. CERT-In: report cyber incidents within 6 hours (CERT-In directions, 2022).
5. Write up the cause and the fix in `docs/`.
