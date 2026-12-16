# Hosting migration and launch readiness for Astrisk (Go/cgo + Postgres/pgvector + React/Vite + 2 Python ML services, India users)

Research date: 2026-12-15. Many search results were secondary blogs. Where the primary page was not retrieved, the note says so. **Big 2026 changes:** Oracle halved Always Free A1 (now 2 OCPU / 12 GB). Hetzner raised prices in April and June 2026. AWS replaced its 12-month free tier with credits in July 2025. Fly.io and Railway no longer offer a real free tier.

## 1. Always-free or cheap compute (which can run a 2-4 GB RAM ML service)

### Takeaway
Oracle Cloud Always Free (Ampere A1) is still the only always-free VM big enough for the whole stack. Since mid-2026 it is **2 OCPU / 12 GB, not 4 / 24**. That is still enough for Go API + Postgres + IndicTrans2 (~1.5 GB) + ONNX embedder, but there is only one VM and idle reclamation applies. The cheapest reliable paid fallback with an India region is Contabo Cloud VPS 10 in Mumbai (4 vCPU / 8 GB, about EUR 5.75-6.65/mo). GCP e2-micro, Render free and similar tiers are too small for the ML services.

### Cited Findings
**Oracle Cloud Always Free**
- Current official docs: A1 Flex = "1,500 OCPU hours and 9,000 GB hours per month", equal to 2 OCPUs + 12 GB. It can be one instance or two 1-OCPU instances. Also 2x AMD E2.1.Micro (1/8 OCPU, 1 GB RAM, 50 Mbps), 200 GB total boot+block storage, 5 volume backups, 20 GB object storage once the trial has expired, and 10 TB/month outbound transfer — [Oracle docs: Always Free Resources](https://docs.oracle.com/en-us/iaas/Content/FreeTier/resourceref.htm)
- The reduction from 4 OCPU/24 GB to 2 OCPU/12 GB took effect June 15, 2026 with no announcement; the docs were updated quietly. Free-only accounts whose instances exceed the limit have them shut down until resized. Support emails reportedly say Pay-As-You-Go accounts keep 4/24 free, but Oracle has not confirmed this — [InfoQ, Jul 2026](https://infoq.com/news/2026/07/oracle-cloud-free-tier-limits/)
- Conflicting date: Oracle community posts cite August 18, 2026 as the effective date of the reduction — [Oracle community (via search)](https://community.oracle.com/CustomerConnect/discussion/680560/oci-wants-to-reclaim-my-idle-always-free-instances-but-they-are-not-idle)
- Idle reclamation: an instance is idle if over 7 days its 95th-percentile CPU < 20%, network < 20%, and (A1 only) memory < 20% — [Oracle docs](https://docs.oracle.com/en-us/iaas/Content/FreeTier/resourceref.htm)
- Always Free compute and block volumes must be in the **home region**. "Out of host capacity" errors are a known issue; the workaround is to retry or upgrade to paid — [Oracle docs](https://docs.oracle.com/en-us/iaas/Content/FreeTier/resourceref.htm)
- If more A1 is provisioned than the free allowance, all A1 instances are disabled, then deleted after 30 days unless the account is upgraded — [Oracle free tier page (via search)](https://docs.oracle.com/iaas/Content/FreeTier/resourceref.htm)

**Google Cloud**
- Always free: one non-preemptible e2-micro (shared vCPU, 1 GB RAM) per month, only in us-west1, us-central1 or us-east1. A card is required, and budget alerts do not cap spending. Cloud Run always-free: 2M requests, 180k vCPU-s, 360k GB-s per month — [flaviocopes free-tier comparison, checked Dec 2026](https://flaviocopes.com/hosting-free-tiers/); [Google Cloud free docs](https://docs.cloud.google.com/free)
- 30 GB standard persistent disk and 1 GB North America egress (third-party, not confirmed on Google's page). New accounts also get a $300 / 90-day trial — [leanopstech](https://leanopstech.com/blog/gcp-e2-micro-free-tier/)

**AWS**
- Accounts created after July 15, 2025: up to $200 in credits ($100 at signup + up to $100 earned). The free plan ends after 6 months or when credits run out. The old 12-month t2/t3.micro free tier applies only to legacy accounts — [AWS What's New, Jul 2025](https://aws.amazon.com/about-aws/whats-new/2025/07/aws-free-tier-credits-month-free-plan); [AWS Billing docs](https://docs.aws.amazon.com/en_us/awsaccountbilling/latest/aboutv2/free-tier.html)
- Lightsail: Linux 2 GB = $12/mo, 4 GB = $24/mo (with IPv4). Mumbai is an exception on data-transfer allowance, with overage at $0.13/GB — [AWS Lightsail pricing](https://aws.amazon.com/lightsail/pricing); [Lightsail data transfer FAQ](https://docs.aws.amazon.com/lightsail/latest/userguide/amazon-lightsail-faq-data-transfer-allowance.html)

**PaaS (Render / Railway / Fly.io)**
- Render free web service: 512 MB RAM, from 750 instance-hours/month; it spins down after 15 min idle (about 1 min cold start). Free Postgres is 1 GB and **expires 30 days after creation**. Render itself says "Do not use them for production" — [flaviocopes](https://flaviocopes.com/hosting-free-tiers/); [Render article](https://render.com/articles/platforms-with-a-real-free-tier-for-developers-in-2026)
- Railway: $5 one-time trial credit; the free plan is $1 credit/month (0.5 GB RAM). Hobby is $5/mo usage-based and Pro is $20/mo — [flaviocopes](https://flaviocopes.com/hosting-free-tiers/); [dev.to comparison](https://dev.to/devtoolpicks/railway-vs-render-vs-flyio-for-solo-developers-in-2026-5ddf)
- Fly.io: no free tier for new users. Without a card you get $1 credit for 7 days; with a card, $5 usage/month for personal orgs — [flaviocopes](https://flaviocopes.com/hosting-free-tiers/)

**Cheap VPS**
- Hetzner raised prices for all customers, including existing servers, on April 1, 2026 (CX23 went from EUR 2.99 to 3.99). A second round on June 15, 2026 hit new orders and rescales: CPX +144-175%, CX/CAX +30-38%. Current EU prices: CX23 (2 vCPU/4 GB) about EUR 5.99, CAX11 (2 Arm/4 GB) EUR 6.49, CAX21 (4 Arm/8 GB) EUR 10.99, but these "cost-optimized" plans were listed as **unavailable**. CPX22 (4 GB) costs EUR 19.99 and CPX32 (8 GB) EUR 35.99 — [agentdeals.dev Hetzner 2026 (secondary, read 2026-10-31)](https://agentdeals.dev/hetzner-pricing-2026); [DCD](https://www.datacenterdynamics.com/en/news/german-cloud-firm-hetzner-hikes-prices-by-up-to-50-percent-due-to-drastic-component-price-increases); [Tom's Hardware](https://www.tomshardware.com/tech-industry/hetzner-to-raise-prices-by-up-to-37-percent-from-april-1)
- Hetzner Singapore averaged about +78%. Hetzner has no India region — [heise](https://heise.de/-11333037) (search snippet)
- Contabo India (Navi Mumbai): Cloud VPS 10 has 4 vCPU, 8 GB RAM, 75 GB NVMe, 200 Mbit/s and unlimited traffic for EUR 5.75/mo, probably on a 24-month term. A third-party source quotes EUR 6.65/mo — [Contabo India](https://www.contabo.com/en/locations/india); [positioniseverything](https://www.positioniseverything.net/cheapest-vps-hosting-in-india-april-2026-5-picks-compared/)
- DigitalOcean has a Bangalore (BLR1) region. Droplets start at $4/mo (512 MB). Prices are not BLR1-specific — [DO pricing](https://www.digitalocean.com/pricing/droplets); [DO BLR1 blog](https://www.digitalocean.com/blog/introducing-our-bangalore-region-blr1)

### Inferences
- **Recommended primary:** one Oracle A1 VM (2 OCPU / 12 GB, arm64) in an Indian home region (Mumbai or Hyderabad) running everything under Docker Compose or systemd. Rough RAM budget: Postgres about 1-2 GB, IndicTrans2 about 1.5-2 GB, ONNX embedder under 0.5 GB, Go API under 0.2 GB. That leaves headroom in 12 GB. The home region is chosen once at signup, so pick an Indian one.
- **Compile for arm64:** Swiss Ephemeris is plain C, so a cgo build for arm64 should work. Use PyTorch/ONNX Runtime aarch64 wheels for the ML services. Verify that IndicTrans2's dependencies (e.g. fairseq or ctranslate2 builds) install on aarch64 before migrating.
- **Oracle risks:** reclamation (low CPU on a small app could trip the 20% p95 rule), a quiet limit change already happened once, and capacity errors. Upgrading to PAYG (still $0 if usage stays within Always Free) is widely reported to reduce reclamation risk and keeps 4/24 according to unconfirmed support replies. Keep off-site backups and an infra-as-code script so you can move to Contabo Mumbai in hours.
- Lightsail Mumbai 4 GB ($24/mo, about INR 2,000) and DO BLR1 are low-latency but cost 3-4x Contabo for less RAM.
- **Latency:** a VM in Mumbai/Hyderabad or Contabo Navi Mumbai gives the lowest RTT for Indian users. Oracle with Cloudflare in front works because Cloudflare has Indian PoPs. GCP free (US-only) would add about 200-250 ms RTT (general knowledge; not measured here).

### Gaps
- Could not confirm in the retrieved text that Oracle Mumbai/Hyderabad home regions currently have A1 capacity; capacity is anecdotally scarce in popular regions.
- No measured India latency numbers were retrieved for any provider.
- Azure free tier (12-month B1s plus $200 credit) was not researched in this pass.
- The official Hetzner price table could not be fetched (404); figures come from secondary sources.

## 2. Managed Postgres with pgvector vs self-hosting

### Takeaway
Free managed Postgres is fine for prototypes but cramped for production: Neon gives 1 GB per project and 5 GB egress, and auto-suspends. Supabase gives 500 MB and pauses after a week of inactivity. Render free Postgres expires after 30 days. Self-hosting PG16 + pgvector on the same Oracle or Contabo VM, with nightly off-site backups, gives more room and lower latency at no extra cost, at the price of owning backups and upgrades.

### Cited Findings
- Neon Free: 100 CU-hours per project per month, 1 GB storage per project (20 GB total), 5 GB egress per project per month. It scales to zero after 5 min idle and this cannot be disabled. Autoscaling goes up to 2 CU (8 GB). Exceeding egress suspends compute (HTTP 402). Launch plan costs $0.106 per CU-hour plus $0.35/GB-month, with no minimum — [Neon plans](https://neon.com/docs/introduction/plans)
- Neon Free includes pgvector and HNSW. Going over storage blocks writes instead of billing — [Neon FAQ](https://neon.com/faqs/free-plan-limits-and-quotas)
- Supabase Free: 500 MB database per project, shared CPU / 500 MB RAM, 2 active projects. It pauses after about 1 week of low activity; paid plans never pause — [Supabase pricing](https://supabase.com/pricing); [Supabase pausing FAQ](https://supabase.com/kb/faqs/platform/free-project-pausing)
- Render free Postgres: 1 GB, expires 30 days after creation — [flaviocopes](https://flaviocopes.com/hosting-free-tiers/)

### Inferences
- A pgvector table of, say, 100k chunks x 384-dim float4 is about 150 MB plus HNSW index. That already approaches Supabase's 500 MB, and corpus plus user data will exceed Neon's 1 GB quickly.
- Scale-to-zero cold starts and a cross-region hop (Neon/Supabase do have Singapore/Mumbai regions per general knowledge; not verified here) add latency to every chart request.
- **Recommendation:** self-host PG16 + pgvector on the VM. Use `pg_dump`/WAL-G or pgBackRest to R2/B2 nightly and test restores monthly. Optionally keep a Neon free project as a disaster-recovery restore target.

### Gaps
- Aiven free PostgreSQL limits (and whether pgvector is enabled on the free plan) were not retrieved.
- Neon and Supabase India/Singapore region availability was not verified in fetched pages.

## 3. Static frontend hosting

### Takeaway
Cloudflare Pages (or Workers static assets) is the natural fit. Static requests are unlimited and free, commercial use is allowed, and you stay on Cloudflare's India edge. Vercel Hobby forbids commercial use. Netlify Free has a hard 300-credit cap that pauses every site when exceeded.

### Cited Findings
- Cloudflare Pages Free: static requests free and unlimited, 500 builds/month, 20,000 files per site, 100 custom domains per project. Workers/Pages Functions: 100k requests/day, 10 ms CPU each. No card needed and no personal-use restriction — [flaviocopes, checked Dec 2026](https://flaviocopes.com/hosting-free-tiers/)
- Vercel Hobby: 100 GB transfer, 1M edge requests, but "non-commercial, personal use only" — [flaviocopes](https://flaviocopes.com/hosting-free-tiers/)
- Netlify Free: 300 credits/month hard limit (1 GB bandwidth = 20 credits, production deploy = 15). Going over pauses all projects until the next cycle — [flaviocopes](https://flaviocopes.com/hosting-free-tiers/)

### Inferences
- Deploy the Vite `dist/` to Cloudflare Pages. Route `/api/*` to the VM via Cloudflare Tunnel (`cloudflared`, which the app already uses), so the VM needs no open inbound ports. The setup is: Pages on `app.domain`, Tunnel on `api.domain` (or same-origin routing via a Worker).

### Gaps
- No India-specific edge latency measurements retrieved.

## 4. Reliability: monitoring, backups, deploys, errors, analytics

### Takeaway
A $0 stack covers the basics: UptimeRobot (50 monitors, 5-min checks), Cloudflare R2 (10 GB free, zero egress) or Backblaze B2 (10 GB free) for backups, Sentry Developer (5k errors/month), and Cloudflare Web Analytics.

### Cited Findings
- UptimeRobot Free: 50 monitors at 5-min intervals. The official help center says commercial use is allowed. Third-party posts claim a late-2024 non-commercial restriction and a 10-monitor cap for new accounts. These **conflict**; check the ToS before relying on it — [UptimeRobot help](https://help.uptimerobot.com/en/articles/11604710-who-is-uptimerobot-s-free-plan-for); [dev.to claim](https://dev.to/r0tten0x/uptimerobot-free-plan-in-2026-the-limits-thatll-actually-bite-you-445g)
- Better Stack Free: 10 monitors and heartbeats, 1 status page, "free for personal projects". Check interval is unclear (3 min vs 30 s across sources) — [Better Stack pricing](https://betterstack.com/uptime/pricing) (via search)
- Cloudflare R2 Free: 10 GB-month Standard storage, 1M Class A and 10M Class B operations per month, zero egress fees. Reported increase of Standard storage to $0.0185/GB in 2027 — [Upstash R2 pricing 2026](https://upstash.com/kb/cloudflare-r2-pricing-in-2026-storage-operations-and-real-monthly-bills); [Cloudflare R2 calculator](https://r2-calculator.cloudflare.com/)
- Backblaze B2: 10 GB free, $6.95/TB-month after that. Free egress up to 3x average stored, and free via CDN partners such as Cloudflare — [Upstash B2 2026](https://upstash.com/blog/backblaze-b2-pricing-explained-2026)
- Sentry Developer: free forever, 1 user, 5k errors/month, about 5M spans, 50 replays, email-only alerts. Team plan about $26/mo — [Dupple review](https://dupple.com/learn/best-free-error-tracking-tools); [Sentry pricing](https://sentry.io/pricing/)

### Inferences
- **Backups:** nightly `pg_dump -Fc` encrypted with age or gpg, pushed to R2 via rclone, with 7 daily, 4 weekly and 6 monthly copies kept. A compressed dump of a small DB fits easily in 10 GB. Also snapshot the Oracle boot volume (5 free backups). Do a quarterly restore drill into a scratch Postgres and run smoke queries.
- **Zero-downtime deploys on one VM:** build the Go binary/container in CI (GitHub Actions). Start the new instance on an alternate port, health-check it, switch the cloudflared ingress or Caddy upstream, then drain the old one. Alternatively run `cloudflared` with two replicas of the API. Database migrations must be backward compatible (expand, then contract).
- Use an UptimeRobot heartbeat or keyword monitor on `/healthz`, which should check DB and ML-service reachability. A heartbeat on the backup cron catches silent backup failures.

### Gaps
- Plausible, Umami Cloud and Cloudflare Web Analytics limits and prices were not retrieved in this pass. From general knowledge: Cloudflare Web Analytics is free and cookieless, Plausible is paid only (about $9/mo) or free self-hosted, and Umami can be self-hosted free. Verify before citing.

## 5. Security basics and CERT-In

### Takeaway
On the Cloudflare free plan you get the Free Managed Ruleset, custom WAF rules and **one** rate-limiting rule. Put the rate-limit rule on auth/OTP and the expensive ML endpoints, and add app-level token-bucket limits in Go. CERT-In's April 2022 Directions require reporting incidents within 6 hours and keeping logs for 180 days within India. The scope ("any entity") is broad, so a small app should plan for both.

### Cited Findings
- Cloudflare Free: rate limiting rules = 1 (Pro 2, Business 5). WAF managed rules = Free Managed Ruleset only (auto-deployed). Custom rules are available on Free, but the numeric cap was not confirmed — [Cloudflare WAF docs](https://developers.cloudflare.com/waf/); [Cloudflare rate limiting docs](https://developers.cloudflare.com/waf/rate-limiting-rules/index.md); [Cloudflare blog: unmetered rate limiting](https://blog.cloudflare.com/unmetered-ratelimiting/)
- CERT-In Directions issued 28 Apr 2022 under IT Act s.70B(6), effective 27 Jun 2022. Reportable incidents must be reported within 6 hours of noticing them — [Linklaters](https://linklaters.com/insights/blogs/digilinks/2022/may/india-new-and-onerous-cyber-security-framework-and-breach-reporting-obligations); [The Register](https://www.theregister.com/2022/04/29/cert_in_directive/)
- Logs of all ICT systems must be kept securely for a rolling 180 days **within Indian jurisdiction** and provided to CERT-In on request. Log types are not specified, and the "any entity whatsoever" language is broad — [ManageEngine summary](https://www.manageengine.com/log-management/cyber-security/cert-in-compliance-for-indian-enterprises.html); [Dark Reading](https://darkreading.com/attacks-breaches/new-regulations-give-indian-orgs-6-hours-to-report-cyber-incidents)

### Inferences
- **Logging:** if the VM sits in an Oracle Mumbai/Hyderabad or Contabo Mumbai region, keeping 180 days of app, nginx/cloudflared and auth logs on local disk (logrotate, compressed) satisfies the "within India" requirement simply. R2's location hints or jurisdiction options do not obviously include India, so off-site log copies abroad should not be the only copy.
- **Write a one-page incident runbook:** CERT-In reporting address (incident@cert-in.org.in), who reports, and the 6-hour clock.
- **Secrets:** keep them out of git. Use a `.env` with 600 perms or systemd `LoadCredential`, or sops+age in the repo. Rotate keys after migrating off the laptop.
- **Dependencies:** enable Dependabot or Renovate for Go modules, npm and pip, plus `govulncheck`, `npm audit` and `pip-audit` in CI.
- **Firewall:** the VM firewall should allow only SSH (key-only, or Cloudflare Access) when using a Tunnel. Remember Oracle has both security lists and an iptables layer.
- **DPDP:** India's DPDP Act/Rules also apply to user birth data (sensitive personal info), but this was not researched here.

### Gaps
- The official CERT-In directions PDF was not fetched. The CERT-In FAQ (May 2022) clarifications on log scope, and the 2023-2025 amendments, should be checked.
- The Cloudflare free-plan custom-rule count is unverified (historically 5).

## 6. Mobile: PWA quality, TWA on Google Play, policies

### Takeaway
Wrapping the PWA with Bubblewrap or PWABuilder as a Trusted Web Activity is the cheapest route to Play. The site must pass PWA installability and serve a `/.well-known/assetlinks.json` matching the signing key. New personal developer accounts must run a closed test with 12+ testers for 14 continuous days before production. Adding dating/matchmaking (kundli-matching for dating) features triggers Play's age-restricted-content rules.

### Cited Findings
- TWA content must meet PWA installability criteria plus Android policy compliance. Lighthouse checks installability — [web.dev: Using a PWA in your Android app](https://web.dev/articles/using-a-pwa-in-your-android-app)
- Bubblewrap generates an Android App Bundle (.aab, required by Play). Digital Asset Links (`assetlinks.json` with the SHA-256 of the signing key, including the Play App Signing key) are required, otherwise the app falls back to a Custom Tab with browser UI — [Google codelab: PWA in Play](https://developers.google.com/codelabs/pwa-in-play); [Android TWA quick start](https://developer.android.com/develop/ui/views/layout/webapps/guide-trusted-web-activities-version2)
- Personal Play developer accounts created after Nov 13, 2023 must run a closed test with at least 12 testers opted in continuously for 14 days before applying for production. Organization accounts (need a D-U-N-S number) are exempt — [Google Play Console Help 14151465](https://support.google.com/googleplay/android-developer/answer/14151465)
- Dating/matchmaking apps (self-declared "Dating" in Play Console) must use Play Console's Restrict Minor Access feature to block under-18s. Apps where dating is incidental may instead use robust age gates; easily bypassed gates may not qualify. Social/dating apps must also publish Child Safety Standards. Policy changes from Aug 26, 2026 extend age-restricted rules to anonymous/random chat apps — [Google Play Age-Restricted Content policy](https://support.google.com/googleplay/android-developer/answer/16838200); [Play policy announcements](https://support.google.com/googleplay/android-developer/answer/17036597)

### Inferences
- If Astrisk offers compatibility/matchmaking between real users, declare it carefully. Pure "compare two charts" without user-to-user discovery is probably not a dating app, but any profile discovery or chat between strangers likely is, and needs Restrict Minor Access plus Child Safety Standards.
- Start closed testing early; the 14-day clock is on the critical path.

### Gaps
- The $25 one-time Play registration fee was not confirmed in retrieved sources (widely known; verify on the Play Console signup page).
- No specific Google Play policy on astrology or horoscope apps was found. The relevant ones are likely Deceptive Behavior/health claims, User Data and Data safety form. Not verified.
- The PWA quality bar (Lighthouse removed its PWA category in v12; installability is now checked via Chrome DevTools) was not confirmed in fetched sources.

## 7. SEO for a mostly signed-in app

### Takeaway
No sources were retrieved in this pass. The notes below are best-practice inferences only.

### Cited Findings
- (none retrieved)

### Inferences
- A Vite SPA renders client-side. For indexable public pages (daily panchang per city/date, festival calendar, 12 rashi daily/weekly horoscopes), pre-render static HTML at build time or from a nightly cron (e.g. vite-plugin-ssg, or Go templates emitting HTML) and deploy to Cloudflare Pages. Add `sitemap.xml`, canonical URLs, hreflang for Indian-language versions, JSON-LD (Event for festivals), and register in Google Search Console via DNS TXT (easy on Cloudflare). Keep signed-in routes `noindex`.

### Gaps
- Google Search Central guidance on JS rendering and programmatic/scaled content (the "scaled content abuse" spam policy matters for auto-generated horoscope pages) was not fetched.

## 8. Transactional email (free)

### Takeaway
Use Resend free (3,000/month, about 100/day, 1 domain) or Brevo free (300/day, with Brevo branding) for verification and alert emails. Amazon SES no longer has a dedicated free quota for new accounts and is about $0.10 per 1,000 emails.

### Cited Findings
- Resend free: 3,000 emails/month, reportedly 100/day, 1 custom domain, 1 webhook — [wpmailsmtp Resend review](https://wpmailsmtp.com/resend-review/); [hackceleration roundup](https://hackceleration.com/labs/free/transactional-email)
- Brevo free: 300 emails/day, no time limit, Brevo branding added — [sendlayer comparison](https://sendlayer.com/blog/best-free-smtp-servers/); [hackceleration](https://hackceleration.com/labs/free/transactional-email)
- Amazon SES: no dedicated free email quota for new accounts (covered by the $200 AWS credit instead). About $0.10 per 1,000 emails; one source says $0.16 per 1,000 on the "Essentials" tier — [freetier.co 2026](https://freetier.co/articles/free-email-sending-tiers-2026); [AWS free tier announcement](https://aws.amazon.com/about-aws/whats-new/2025/07/aws-free-tier-credits-month-free-plan)

### Inferences
- Set SPF, DKIM and DMARC on the Cloudflare DNS zone. Gmail/Yahoo bulk-sender rules make DMARC effectively mandatory.
- For OTP-heavy Indian signups, email OTP is cheaper than SMS (DLT registration is required for SMS in India; not researched).

### Gaps
- The vendors' official pricing pages were not fetched; the Resend daily cap is from a secondary source.
