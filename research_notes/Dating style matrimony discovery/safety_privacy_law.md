# Safety, privacy and legal requirements for an Indian matrimony/dating-style product (birth details, photos, religion/caste, messages)

Current as of Dec 2026. Research budget was ~17 tool calls, so several items rest on law-firm or press summaries rather than Gazette text. These are flagged. Anything marked "background, not re-verified" comes from general knowledge of the statute and should be checked against the bare Act or Rules before it becomes a hard requirement.

---

## 1. DPDP Act 2023 and DPDP Rules 2025: consent, notice, children, rights, breach, SDFs, timelines

### Takeaway
The DPDP Rules were notified on 13–14 Nov 2025. Most operational duties (notice, security, breach reporting, retention, verifiable parental consent, rights handling) commence 18 months later, around **13 May 2027**. Consent-manager rules commence after 12 months, around Nov 2026. MeitY *proposed* in Jan 2026 to shorten some SDF and data-retention timelines, but no source confirmed that this was notified. A matrimony product should treat May 2027 as the hard deadline and build to the Rules now. Minors cannot realistically be onboarded: users must be 18+ to avoid DPDP s.9 duties, and older still for marriage-age reasons (see section 4).

### Cited Findings
**Commencement / timelines**
- MeitY notified the DPDP Rules 2025 on 13 Nov 2025 (BDO says 14 Nov). Rules 3, 5–16, 22 and 23 commence 18 months after publication. That set covers notice, security, breach, retention, children, SDFs and rights. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act); [Storyboard18](https://www.storyboard18.com/amp/digital/breaking-govt-notifies-final-dpdp-rules-sets-staggered-rollout-with-key-obligations-for-data-fiduciaries-84201.htm); [BDO](https://www.bdo.in/en-gb/news/2025/digital-personal-data-protection-rules-2025-%E2%80%94-check-provisions,-implementation-plan,-penalties)
- Rules 1, 2 and 17–21 (Board setup) took effect on publication. Rule 4 (Consent Managers) takes effect one year after publication. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act). SCC Online instead says Rule 4 starts "on a later date to be notified", which conflicts with Baker Botts. — [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)
- Legal500/Saga Legal puts the end of the 18-month window in May 2027. — [Legal500](https://www.legal500.com/firms/237811-saga-legal/c-india/news-and-developments/the-privacy-timer-starts-now-analysing-the-dpdp-rules-and-its-18-month-countdown)
- **PENDING:** In Jan 2026 MeitY consulted on cutting the 18-month window to 12 months for Rule 13 (SDF duties), and to about 3 months for Rule 8(3) (data retention for government access). Feedback was due 4 Feb 2026. No source reported that the change was notified. — [SS Rana](https://ssrana.in/articles/meity-plans-to-cut-short-dpdp-compliance-timeline-and-notify-cross-border-restrictions-for-sdfs/); [Takshashila](https://takshashila.org.in/content/blogs/20260126-meity-considers-reducing-dpdpa-compliance-timelines.html); [KNN India](https://knnindia.co.in/news/newsdetails/sectors/others/dpdp-act-compliance-timeline-for-major-data-fiduciaries-may-be-cut-from-18-to-12-months)

**Notice (Rule 3)**
- The notice must be standalone ("separate from other information"), "independently understandable, in clear and plain language". It must itemise the personal data, the specific purposes, and the goods or services the processing enables. It must give the fiduciary's contact details, how to withdraw consent, how to exercise rights, and how to complain to the Board. — [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/); [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act)

**Consent Managers (Rule 4)**
- Consent managers must be incorporated in India and hold a minimum net worth of INR 2 crore. They need interoperability, must keep records for 7 years, and must let users give, review and withdraw consent. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act); [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)

**Security (Rule 6)**
- Minimum safeguards are encryption, masking or tokenisation, access controls, logging and monitoring, and backup and continuity. Logs must be retained for at least 1 year. Processor contracts must carry these controls. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act); [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)

**Breach notification (Rule 7)**
- Affected Data Principals must be told "without delay". The notice covers the nature, date and time of the breach, its likely impact, mitigation taken, safety steps users can take, and a contact person. — [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)
- The Board gets an initial intimation without delay, then a **detailed report within 72 hours** of becoming aware, which the Board may extend. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act); [Storyboard18](https://www.storyboard18.com/amp/digital/breaking-govt-notifies-final-dpdp-rules-sets-staggered-rollout-with-key-obligations-for-data-fiduciaries-84201.htm). SCC Online's summary did not state the 72-hour figure, so check it against the Gazette.
- Separately, CERT-In's 2022 directions require cyber incidents to be reported within 6 hours. I did not verify this in this session (see Gaps).

**Retention and erasure (Rule 8, Third Schedule)**
- Data must be erased once the purpose is served, unless law requires retention. Users get at least 48 hours' notice before erasure. Processing logs must be kept for at least 1 year. — [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)
- The Third Schedule's 3-years-of-inactivity erasure rule covers e-commerce entities and social media intermediaries with at least 2 crore users in India, and online gaming intermediaries with at least 50 lakh users. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act)

**DPO contact (Rule 9) and rights (Rule 14)**
- The contact details of the DPO or another authorised person must be published prominently on the website or app. — [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)
- Fiduciaries must publish how users exercise their rights (access, correction, erasure, grievance, nomination). Grievances must be resolved within a reasonable period **not exceeding 90 days**. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act)

**Children (Act s.9; Rules 10–12, Fourth Schedule)**
- Verifiable parental consent is required before processing any child's data. Fiduciaries must use due diligence to check that the person claiming to be a parent is an identifiable adult. They can do this using details they already hold, or through DigiLocker or other government-authorised tokens. Rule 10 also requires diligence to confirm that a Data Principal is not a child. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act); [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)
- Section 9(3) bars tracking, behavioural monitoring and targeted advertising directed at children. Parental consent does not cure this. — [CyberPeace](https://cyberpeace.org/resources/blogs/prohibition-of-behavioral-tracking-and-targeted-advertising-for-children-under-the-dpdp-act-2023); [Taxclue](https://www.taxclue.in/blog/section-9-dpdp-act-2023-no-tracking-or-targeted-advertising-to-children/)
- The Fourth Schedule exemptions cover healthcare, education, creches, transport, and narrow purposes such as safety and blocking harmful content. None plausibly covers a matrimony service. — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act)
- Rule 11: processing data of persons with disabilities who have a lawful guardian needs verifiable consent from that guardian. — [SCC Online](https://www.scconline.com/blog/post/2025/12/26/digital-personal-data-protection-rules-2025-key-highlights/)

**Significant Data Fiduciaries (s.10, Rule 13)**
- SDFs must do an annual DPIA and an independent audit, report significant observations to the Board, and check that algorithmic software poses no risk to users' rights. The government may require specified data to stay in India (Rule 13(4)). — [Baker Botts](https://ourtake.bakerbotts.com/post/102lund/india-notifies-final-rules-for-digital-data-protection-act)

**Penalties (Schedule)**
- Maximum penalties: ₹250 cr for failing to keep security safeguards; ₹200 cr for failing to notify a breach; ₹200 cr for breaching children's obligations under s.9; ₹150 cr for breaching SDF obligations; ₹50 cr for anything else; ₹10,000 for a Data Principal breaching their own duties. — [dpdpa.com Schedule](https://dpdpa.com/theschedule.html)

### Inferences
- The following are background points I did not re-verify. Consent under s.6 must be free, specific, informed, unconditional and unambiguous, given by a clear affirmative action, and limited to the data needed for the specified purpose. Withdrawal must be as easy as giving consent. Bundled consent is invalid.
- For product design this means separate, unticked, purpose-specific toggles for:
  - (a) creating and showing the profile;
  - (b) showing religion and caste;
  - (c) showing birth details and horoscope;
  - (d) photo visibility;
  - (e) marketing;
  - (f) sharing data with any astrologer or partner.
- The DPDP Act has **no "sensitive personal data" category**, so religion and caste are legally ordinary personal data. Their misuse risk (discrimination, honour-crime exposure) still argues for SPDI-grade handling.
- Birth time, date and place plus a photo make a re-identification bundle. Birth date also proves age, so it doubles as an age-gating input.
- A 90-day grievance ceiling is the legal outer limit. IT Rules timelines (section 2) are much shorter for content complaints, so build to the stricter one.
- A startup-scale matrimony app is unlikely to be designated an SDF early. The criteria are volume, sensitivity and risk, but no designations or thresholds were found (see Gaps). Leading matrimony companies could be designated because religion, caste and horoscope data are sensitive.

### Gaps
- No Gazette text was fetched. Confirm Rule 7 (72h), Rule 10 wording, and whether Rule 4 starts at 12 months or on later notification.
- No SDF designations or numeric thresholds were found as of the research date.
- I did not find whether the Jan 2026 proposal to compress timelines was finalised.
- I did not verify when IT Act s.43A and the SPDI Rules 2011 are repealed (via DPDP s.44). The SPDI Rules list "sexual orientation, medical records" and similar as sensitive data. Religion and caste are not on that list.
- CERT-In's 6-hour incident reporting (April 2022 directions) was not re-verified here.

---

## 2. IT Act 2000 and IT (Intermediary Guidelines) Rules 2021, as amended through 2026

### Takeaway
A matrimony or dating platform is an "intermediary", and MeitY has said explicitly that this covers matrimonial sites. The **IT (Amendment) Rules 2026**, notified 10 Feb 2026 and in force from **20 Feb 2026**, sharply cut the deadlines:

| Trigger | New deadline |
|---|---|
| Complaints about nudity, sexual content, impersonation, morphed images or sexual deepfakes | **2 hours** (was 24h) |
| Government or court takedown orders | **3 hours** (was 36h) |
| Other unlawful-content complaints | 36 hours (was 72h) |
| Grievance resolution | **7 days** (was 15) |

These are now the binding design targets for trust and safety operations.

### Cited Findings
- The IT (Amendment) Rules 2026 were notified on 10 Feb 2026 under s.87 of the IT Act, effective 20 Feb 2026:
  - Rule 3(1)(d) takedown on court order or authorised notice: 36h → **3h**.
  - Rule 3(2)(a)(i) grievance resolution: 15 days → **7 days**.
  - Unlawful-content action: 72h → **36h**.
  - Complaints about nudity, sexual acts, impersonation, morphed images or sexual deepfakes: 24h → **2h**.
  — [SS Rana](https://ssrana.in/articles/government-notifies-information-technology-amendment-rules-2026/); [Business Standard](https://business-standard.com/technology/tech-news/it-ministry-shortens-takedown-timelines-intermediaries-ai-content-rules-126021001625_1.html); [Deccan Herald](https://www.deccanherald.com/india/india-cuts-timeline-to-remove-unlawful-content-from-36-hours-to-3-hours-4102314); [ThePrint](https://theprint.in/economy/govt-slashes-online-content-takedown-time-to-2-hours-for-sensitive-matters/3007680/)
- Sources number the NCII provision differently. The 2021 MeitY FAQ and a Sikkim government NCII SoP (Mar 2026) cite Rule 3(2)(b). Shardul Amarchand cites Rule 3(2)(d). — [MeitY FAQ 2021](https://static-ai.asianetnews.com/FAQ_Intermediary_Rules_2021.pdf); [Sikkim NCII SoP](https://sikkim.gov.in/uploads/QAnnouncement/SoP_NCII_20260320.pdf); [AMSS](https://www.amsshardul.com/wp-content/uploads/2026/02/Legislative-Update-IT-Rules-Amendment.pdf)
- The original 2021 rule covered removal of "revenge porn (sexual extortion / non-consensual porn publication / sexual act or conduct involving impersonation, etc.)" within 24h of a complaint. Grievances had to be acknowledged within 24h and resolved within 15 days. — [MeitY FAQ 2021](https://static-ai.asianetnews.com/FAQ_Intermediary_Rules_2021.pdf)
- The 2026 amendment brings "synthetically generated information" (SGI) into Rules 3(1)(b), 3(1)(d), 4(2) and 4(4). Intermediaries that offer tools to create or modify content must:
  - label SGI prominently;
  - embed permanent metadata or a provenance identifier;
  - stop users from removing the label.
  Removal done to comply with the Rules, including by automated tools, does not cost safe harbour. — [SS Rana](https://ssrana.in/articles/government-notifies-information-technology-amendment-rules-2026/)
- Significant Social Media Intermediaries (SSMIs, above a government-notified user threshold) must also collect user declarations on SGI and verify them. — [SS Rana](https://ssrana.in/articles/government-notifies-information-technology-amendment-rules-2026/)
- MeitY's position in 2016: "Matrimonial websites are an intermediary under Section 2 of the IT Act." — [The News Minute](https://www.thenewsminute.com/amp/story/news/govt-police-online-matrimony-ids-compulsory-ensure-no-con-men-and-hook-ups-44274)

### Inferences
- Background, not re-verified: under Rule 3(1)(i) of the 2021 Rules (as amended in 2022), user information must be retained for 180 days after account deletion.
- Background, not re-verified: SSMIs (5 million or more users in India) must appoint a Chief Compliance Officer, a nodal contact person and a resident grievance officer, all resident in India. They must also offer voluntary user verification with a visible verification mark (Rule 4(7)).
- A matrimony app below the SSMI threshold still needs:
  - a named Grievance Officer with published contact details;
  - acknowledgement within 24h and resolution within 7 days;
  - a 24x7 escalation path that can remove NCII, impersonation and morphed images within 2 hours;
  - a 3-hour path for government or court orders.
  In practice this means an on-call rota or an automatic "hide pending review" step triggered by such reports.
- If the product adds AI photo enhancement, AI-generated avatars or AI chat-reply drafting, SGI labelling and metadata duties could apply.

### Gaps
- The amended Gazette text was not fetched. Confirm the exact sub-rule numbers and whether the 24h acknowledgement duty changed.
- I did not verify the current SSMI threshold. It was 50 lakh in 2021, and the 2026 definition defers to a notified number.

---

## 3. Matrimony-specific rules: the 2016 MeitY (DeitY) advisory

### Takeaway
The only matrimony-specific instrument found is the **6 June 2016 DeitY advisory**. It is an advisory and has no statutory force of its own, but it states what the government expects of intermediaries. It asks sites to:
- verify identity and address documents;
- confirm "intent to marry";
- warn users about fraud;
- name a grievance officer;
- keep the profile creator's IP address while the account exists and for 1 year after deletion;
- not operate as dating sites.

I found no newer matrimony-specific rule.

### Cited Findings
- The advisory was issued on 6 June 2016 and published on the DeitY website. — [Business Standard/IANS](https://www.business-standard.com/article/news-ians/government-lays-down-advisory-for-matrimonial-websites-116060200813_1.html); [Scroll](https://amp.scroll.in/latest/809243/matrimonial-websites-must-verify-users-with-id-address-proofs-says-advisory-from-centre)
- Users should upload true copies of ID and address proof. Sites should list legally verifiable identity documents, and phone verification should be ensured. — [Scroll](https://amp.scroll.in/latest/809243/matrimonial-websites-must-verify-users-with-id-address-proofs-says-advisory-from-centre); [The News Minute](https://www.thenewsminute.com/amp/story/news/govt-police-online-matrimony-ids-compulsory-ensure-no-con-men-and-hook-ups-44274)
- Sites must obtain a declaration of the "user's intent to enter into matrimonial alliance" and an affirmation that registration data is authentic. They must not function as dating platforms. — [Scroll](https://amp.scroll.in/latest/809243/matrimonial-websites-must-verify-users-with-id-address-proofs-says-advisory-from-centre); [The Quint](https://www.thequint.com/news/india/no-dating-only-marriage-govt-tells-matrimonial-websites)
- Sites should caution users about fraudsters and appoint a grievance redressal officer whose contact details are displayed prominently. — [Scroll](https://amp.scroll.in/latest/809243/matrimonial-websites-must-verify-users-with-id-address-proofs-says-advisory-from-centre); [The News Minute](https://www.thenewsminute.com/amp/story/news/govt-police-online-matrimony-ids-compulsory-ensure-no-con-men-and-hook-ups-44274)
- Sites should store the profile creator's IP address for as long as the account exists and for 1 year after deletion. — [The News Minute](https://www.thenewsminute.com/amp/story/news/govt-police-online-matrimony-ids-compulsory-ensure-no-con-men-and-hook-ups-44274)
- The Ministry of Women and Child Development (WCD) also floated guidelines on harassment on matrimonial sites. Later reporting says sites were asked to set up complaint helplines and file periodic grievance returns. — [OneIndia](https://www.oneindia.com/india/wcd-to-come-up-with-guidelines-to-check-harassment-on-matrimonial-sites-1961534.html)
- Police say that, as reported, matrimonial sites have no method to verify the authenticity of account holders. — [Moneylife](https://www.moneylife.in/article/fraud-alert-matrimony-scams/69883.html)

### Inferences
- "Dating-style" discovery for a matrimony product runs into the advisory's "no dating" expectation. Keep an explicit marriage-intent declaration at signup and position the product as matrimony, even if the user experience is swipe-like.
- Collecting identity documents now clashes with DPDP data minimisation. A better pattern is DigiLocker or Aadhaar offline-XML or masked verification that stores only a "verified: yes, method, date" attribute, not document images. The advisory's IP-retention duty overlaps with the IT Rules' 180-day duty: retain IP logs for the longer of the two (account life + 1 year).
- Background: the "display verification status" idea is consistent with the SSMI verified-badge rule. The press reports I found did not say the 2016 advisory itself requires displaying verification status.

### Gaps
- The original advisory PDF was not retrieved. Reports differ on its wording, and none confirms a "display verification status" clause.
- I found no 2020–2026 update from MeitY or WCD specific to matrimony sites.

---

## 4. Sensitive attributes: religion, caste, health/manglik, age of marriage, minimum profile age

### Takeaway
No Indian statute or court ruling found prohibits caste or religion filters on private matrimonial sites. Article 15 binds the state, and the challenges found are public pressure, not litigation. The Shaadi.com caste controversy happened under **UK** equality law. Marriage age is 21 for men and 18 for women under the Prohibition of Child Marriage Act (PCMA) 2006. The 2021 bill to raise women's age to 21 was reported to have lapsed in June 2024. The Supreme Court's Oct 2024 PCMA guidelines also urge outlawing child *betrothals*, which supports gating profiles by legal marriage age.

### Cited Findings
- PCMA 2006 sets the minimum marriage age at 18 for women and 21 for men. The 2021 Amendment Bill proposed 21 for women, with overriding effect over personal laws. — [Business Standard](https://business-standard.com/amp/india-news/bill-to-raise-legal-marriage-age-for-women-lapses-as-17th-ls-dissolves-124060800166_1.html); [LiveLaw](https://livelaw.in/top-stories/bill-pending-in-parliament-supreme-court-refrains-from-deciding-if-prohibition-of-child-marriage-act-overrides-personal-laws-272831)
- Business Standard reported that the bill lapsed when the 17th Lok Sabha dissolved (June 2024). But in its 18 Oct 2024 judgment the Supreme Court described the bill as "still pending". This conflict should be checked against Lok Sabha records. — [Business Standard](https://business-standard.com/amp/india-news/bill-to-raise-legal-marriage-age-for-women-lapses-as-17th-ls-dissolves-124060800166_1.html); [LiveLaw](https://livelaw.in/top-stories/bill-pending-in-parliament-supreme-court-refrains-from-deciding-if-prohibition-of-child-marriage-act-overrides-personal-laws-272831)
- In *Society for Enlightenment and Voluntary Action v. Union of India* (2024 INSC 790, 18 Oct 2024), the Supreme Court:
  - issued PCMA enforcement guidelines;
  - told magistrates to issue suo motu injunctions to prevent child marriages;
  - recommended that Parliament outlaw child betrothals.
  — [SCC Online](https://www.scconline.com/blog/post/2024/10/18/supreme-court-issues-comprehensive-guidelines-for-effective-implementation-of-prohibition-of-child-marriage-act/); [JGU Child Rights Clinic](https://jgu.edu.in/child-rights-clinic/supreme-court-calls-for-outlawing-child-betrothals-advocates-preventive-measures-over-prosecution/)
- Caste filters:
  - A Change.org petition asks Tamil Nadu matrimonial sites to drop caste filters. — [Change.org](https://www.change.org/p/end-caste-based-filters-on-matrimonial-websites-in-tamil-nadu)
  - Shaadi.com was criticised in the UK (2020) for an option to exclude Scheduled Castes. There, caste falls under the Equality Act 2010 race provisions. — [Tribune](https://www.tribuneindia.com/news/diaspora/indian-matrimonial-site-under-fire-in-uk-over-caste-based-discrimination-34927); [Deccan Herald](https://www.deccanherald.com/business/indian-matrimonial-site-shaadicom-under-fire-in-uk-over-caste-based-matches-800839.html)
  - Shaadi.com dropped its skin-tone filter in 2020 after a petition. — [The Swaddle](https://www.theswaddle.com/shaadi-com-removes-skin-tone-search-filter-but-what-about-all-the-other-offensive-filters)
- An academic study of about 313K profiles on a major Indian matrimonial site documents strong caste homophily in stated preferences. — [arXiv 1904.04176](https://ar5iv.arxiv.org/html/1904.04176)
- Ethical commentary on digital matchmaking and the reproduction of caste: [Takshashila](https://school.takshashila.org.in/blogs/ethical-dilemmas-of-digital-indian-matchmaking); [Hyperallergic](https://hyperallergic.com/820237/the-caste-bias-of-tech-platforms/)

### Inferences
- Minimum profile age:
  - Set the hard floor at **18 for everyone**. At that point DPDP treats the user as an adult, so verifiable parental consent and the s.9 ban never apply.
  - Additionally block "looking for marriage" status and match discovery for men under 21. Alternatively, set a gender-neutral floor of 21 to avoid a gendered rule and any facilitation-of-child-marriage risk, given the Supreme Court's betrothal concerns.
  - Do not allow profiles of minors even if a parent creates them. A parent "creating a profile for my 16-year-old daughter" amounts to facilitating a betrothal.
- Caste and religion:
  - Make these optional fields that are hidden by default, with per-field visibility settings.
  - Offer "open to all / caste no bar" as a first-class option.
  - Avoid exclusion-style filters such as "exclude SC/ST". Phrase preferences positively, or as soft signals that are not hard filters.
  - Never infer caste from surname, and never let advertisers target on it.
  - If the product serves UK or EU users, caste filters carry live legal risk there.
- Manglik and health:
  - "Manglik" status, derived from birth details, is a stigma vector, especially for women.
  - Show it only on opt-in, never use it as a default hard filter, and frame it neutrally. Do not use labels like "dosha" warnings.
  - Health data (HIV status, disability, etc.) has no special DPDP category. Collect it only on explicit opt-in, with a separate consent, and never share it with third parties.

### Gaps
- I found no Indian court case or regulatory statement on caste filters on matrimonial sites.
- I found no source specifically on legal treatment of manglik or horoscope framing (for example, as discrimination or superstition). State anti-superstition laws (Maharashtra 2013, Karnataka 2017) were not checked.

---

## 5. Fraud patterns and countermeasures

### Takeaway
On 3 Dec 2025 the Ministry of Home Affairs (MHA), through the National Cybercrime Threat Analytics Unit (NCTAU) of the Indian Cybercrime Coordination Centre (I4C), warned of a surge in matrimony fraud. The pattern it described: fake NRI, defence or corporate profiles; targeting by income and profession; weeks of grooming moved to WhatsApp; video calls with altered backgrounds; then fake emergencies or crypto and trading "investments". Older police cases show the "NRI stuck at customs/airport" story. The advisories' user-side countermeasures (verify identity, never send money, report on cybercrime.gov.in or 1930) translate directly into in-product nudges.

### Cited Findings
- **MHA/I4C advisory (3 Dec 2025):**
  - **Profiles:** fake ones built from stolen or altered photos, posing as NRIs, defence personnel or staff of reputable organisations.
  - **Targeting:** by age, income and profession.
  - **Grooming:** over calls, chats and WhatsApp video calls, sometimes with digitally altered backgrounds.
  - **Payoff:** fake emergencies, or steering victims to crypto and trading schemes.
  - **Platforms named:** Shaadi.com, Jeevansathi, Matrimony.com, Tinder and Bumble.
  - **User advice:** reverse image search; wariness of fast emotional bonding; never share bank details before meeting; treat guaranteed returns as a red flag; report on the National Cybercrime Reporting Portal.
  — [Greater Kashmir](https://www.greaterkashmir.com/kashmir/mha-warns-of-rising-matrimony-scams-fuelled-by-fake-profiles-crypto-traps/); [OneIndia](https://oneindia.com/india/mha-flags-surge-in-matrimony-scams-and-whatsapp-account-misuse-targeting-users-7927389.html); [Aaj Tak, Jul 2026](https://www.aajtak.in/india/news/story/matrimonial-fraud-mha-i4c-fake-profile-cyber-crime-online-marriage-scam-ntc-agkp-rptc-2596752-2026-07-08)
- An earlier MHA advisory: "Always be careful while dealing with NRI profiles on matrimonial websites", and refuse any request for money. — [Moneylife](https://www.moneylife.in/article/fraud-alert-matrimony-scams/69883.html)
- Delhi case: a woman paid ₹15.59 lakh to a fake UK-NRI doctor who claimed he was "stuck at Mumbai airport" with customs demanding money. Police said the fraudsters list international roaming numbers but operate from inside India. — [Moneylife](https://www.moneylife.in/article/fraud-alert-matrimony-scams/69883.html); [Udayavani](https://udayavani.com/?p=1435271)
- Delhi cyber police reportedly estimated that about 5 in 10 matrimonial profiles are fake. Treat this as a police estimate, not a measured statistic. Victims often do not file FIRs because of stigma. — [Moneylife](https://www.moneylife.in/article/fraud-alert-matrimony-scams/69883.html)
- West Bengal police busted a gang accused of defrauding 20+ women of about ₹3 crore using model photos. — [Gulf News](https://gulfnews.com/world/asia/india/20-women-swindled-out-of-338000-through-fake-marriage-promises-emotional-manipulation-1.500332792)
- Bengaluru: a woman lost ₹5.6 lakh to a fake NRI suitor (May 2025). — [News Karnataka](https://newskarnataka.com/bengaluru/bengaluru-woman-duped-of-%e2%82%b95-6-lakh-in-matrimonial-scam-by-fake-nri-suitor/02052025/)
- Bumble's "Deception Detector" uses machine learning to catch spam, scam and fake profiles. — [Deccan Chronicle](https://deccanchronicle.com/lifestyle/bumble-introduces-deception-detector-to-tackle-scam-spam-and-fake-profiles-881253)

### Inferences (product countermeasures)
- **Verification:**
  - Use a liveness selfie matched to profile photos.
  - Verify phone by OTP and do a government-ID check via DigiLocker, storing only the result.
  - Show tiered badges (phone / photo / ID) on every profile and in chat headers.
  - Run reverse-image and duplicate-photo detection at upload.
- **NRI claims:** profiles claiming a foreign location but with Indian IPs or SIMs get flagged. Label "location self-declared" unless verified.
- **Contact-reveal limits:**
  - Keep phone numbers and WhatsApp hidden until mutual interest plus N messages, or a verified status.
  - Masked calling or in-app calls.
  - Rate-limit outgoing interests and new chats per day, especially for new or unverified accounts.
- **Chat scam warnings:** use NLP triggers on keywords for money, crypto, trading, gift, customs, airport, emergency, UPI ID or bank account, and on off-platform redirection ("WhatsApp me"). Respond with an interstitial warning that cites the MHA advisory and the 1930 helpline, plus one-tap reporting.
- **Velocity and graph signals:** flag the same device or IP running many profiles, copy-paste openers across many chats, and accounts that target high-income women en masse.
- **Sextortion and NCII:** offer a 2-hour NCII and impersonation takedown flow (section 2), a "report someone threatening to share my images" path, and a StopNCII-style hash block (not verified here).

### Gaps
- I found no India-specific source quantifying sextortion on matrimony platforms.
- I found no source on platform-side duties in the MHA advisory, which addresses users only.
- I found no published fraud-rate data from Indian matrimony companies.

---

## 6. Dark patterns: CCPA Guidelines 2023

### Takeaway
The Central Consumer Protection Authority (CCPA) Guidelines for Prevention and Regulation of Dark Patterns (30 Nov 2023) bind any platform systematically offering goods or services in India, as well as advertisers and sellers. They list **13 specified dark patterns**. A June 2025 advisory told platforms to self-audit within 3 months and self-declare. Paid matrimony memberships are especially exposed to subscription trap, SaaS billing, false urgency, nagging and confirm shaming.

### Cited Findings
- The Guidelines were issued on 30 Nov 2023 and apply to platforms, advertisers and sellers. The 13 patterns are false urgency, basket sneaking, confirm shaming, forced action, subscription trap, interface interference, bait and switch, drip pricing, disguised advertisement, nagging, trick question, SaaS billing and rogue malware. Definitions:
  - **Subscription trap:** making cancellation impossible, hidden, complex or lengthy, or demanding payment details for "free" plans.
  - **SaaS billing:** silent conversion of a free trial to paid, or auto-renewal without disclosure.
  - **Forced action:** requiring an unrelated sign-up or unrelated data sharing.
  - **Nagging:** repeated requests not permitted by the user.
  — [Legal500 overview](https://www.legal500.com/intelligence/india/consumer-protection/ccpas-guidelines-on-dark-patterns-an-overview)
- On 5 June 2025 the CCPA advised platforms to self-audit within 3 months and to submit self-declarations that they do not use dark patterns. The advisory reportedly went to 50+ platforms. — [Business Standard](https://www.business-standard.com/amp/industry/news/ccpa-dark-patterns-advisory-online-platforms-125060800474_1.html); [Mondaq](https://www.mondaq.com/india/dodd-frank-consumer-protection-act/1635896/ccpas-crackdown-on-dark-patterns-mandates-self-audit-to-eliminate-dark-patterns-in-3-months); [Deloitte](https://www.deloitte.com/in/en/services/audit-assurance/services/assurance/designing-for-trust.html)
- The CCPA has since applied the Guidelines in enforcement against individual platforms. — [Legal500](https://www.legal500.com/intelligence/india/consumer-protection/ccpas-guidelines-on-dark-patterns-an-overview); [Bar & Bench](https://www.barandbench.com/law-firms/view-point/from-nudge-to-notice-what-indias-dark-pattern-orders-mean-for-digital-business)
- Critics say the law is still "soft" and the self-audit standards are unclear. — [IAPP](https://iapp.org/news/a/india-s-ccpa-guidelines-on-dark-patterns-welcome-signal-but-law-is-still-soft); [Chambers](https://chambers.com/articles/dark-patterns-and-the-limits-of-self-policing-a-critical-look-at-the-ccpa-s-june-2025-advisory)

### Inferences (matrimony-specific red flags to avoid)
- **False urgency and scarcity:** fake "X is viewing your profile now", "offer ends in 10 min" timers, fabricated "3 people sent interest" teasers that are locked behind a paywall.
- **Bait and switch / drip pricing:** "free to register" while contact details, messages or even reading an accepted interest require payment, and this is not disclosed up front.
- **Subscription trap / SaaS billing:** auto-renewal of membership without pre-renewal notice. Cancellation must be possible in-app in about as many steps as purchase.
- **Confirm shaming:** "No, I don't want to find my life partner" style decline buttons.
- **Forced action:** making caste, religion, horoscope or contact-list upload mandatory just to browse. This is also a DPDP data-minimisation problem.
- **Disguised ads:** "premium/featured" profiles must be labelled as paid placement.
- Pre-ticked consent boxes are also covered. — [Mondaq: "end of the pre-ticked box"](https://www.mondaq.com/india/dodd-frank-consumer-protection-act/1650976/the-end-of-the-pre-ticked-box-ccpas-latest-step-towards-protecting-consumers)

### Gaps
- The exact penalty route was not retrieved. Consumer Protection Act 2019 s.21 lets the CCPA impose penalties of up to ₹10 lakh, and ₹50 lakh for repeat offences, for misleading advertisements (background, not verified).
- I found no enforcement action against a matrimony company.

---

## 7. Women-safety practice: photo protection, contact controls, family-managed profiles

### Takeaway
There are no Indian legal mandates for specific women-safety user-experience features. These points come from industry practice:
- Bumble's Private Detector auto-blurs nudity in chat.
- Bumble uses pose-based selfie photo verification.
- Badoo offers screenshot blocking.
- Match Group reportedly rolled out screenshot blocking, contact blocking and biometric verification for Tinder and Hinge in India.

Combined with the 2-hour NCII rule and DPDP consent, this supports a baseline of:
- blurred or "visible on request" photos;
- screenshot deterrence;
- inbound-contact controls;
- explicit self-consent by the person when a profile is family-managed.

### Cited Findings
- Bumble's Private Detector uses AI to blur suspected nude images in chat. The recipient chooses to view, block or report. Launched in 2019. — [Bumble Support](https://support.bumble.com/hc/articles/32668018305181-Private-Detector); [CNN](https://amp.cnn.com/cnn/2019/04/24/tech/bumble-lewd-images-private-detector)
- Bumble Photo Verification uses a selfie in a randomly chosen pose. — [Bumble](https://bumble.com/the-buzz/bumble-safety-moderation)
- Badoo introduced a "Screenshot Block" feature. — [Refinery29](https://refinery29.com/en-gb/badoo-dating-app-blocked-screenshots); [Business Insider India](https://businessinsider.in/science/health/news/a-dating-app-has-banned-users-from-taking-screenshots-to-keep-messages-private/amp_articleshow/83992199.cms)
- Match Group reportedly introduced screenshot blocking, contact blocking and mandatory biometric verification for Tinder and Hinge in India. This comes from a search snippet; the page could not be fetched. — [Global Dating Insights](https://www.globaldatinginsights.com/featured/match-group-tinder-hinge-safety-india/)
- Bumble India research: 29% of respondents named keeping personal data safe as a top concern. — [Deccan Chronicle](https://deccanchronicle.com/lifestyle/bumble-introduces-deception-detector-to-tackle-scam-spam-and-fake-profiles-881253)
- Press reporting indicates that matrimonial site data has been used by conmen to target women in Hyderabad. — [Deccan Chronicle](https://www.deccanchronicle.com/nation/crime/060917/hyderabad-wedding-site-data-helps-conmen-to-dupe-women.html)

### Inferences (requirements)
- **Photos:**
  - Default to blurred for non-matched or unverified viewers, with a per-photo option of "visible to all / verified / accepted interests only".
  - Use Android FLAG_SECURE for screenshot blocking. iOS can only detect screenshots, so show a warning and notify the owner.
  - Watermark photos with the viewer's ID.
  - Strip EXIF/GPS metadata on upload.
  - Disable right-click and save on web.
  - Show a nudity auto-blur in chat.
- **Who can contact me:** filters by verified-only, age range, location or community, and premium-only. Add a "pause profile / hide from search" mode, one-tap block and report, and block-carry-over to the same device or phone.
- **Family-managed profiles:**
  - Mark the profile "Managed by parent/sibling" and show it to viewers.
  - Under DPDP the *subject* is the Data Principal, and the parent is not a lawful proxy for an adult. Require the person themselves to give consent (their own OTP or liveness check) before the profile goes live or shows photos and birth details. Re-confirm periodically.
  - Let the person take over control, hide the profile, or delete it without the manager's approval.
  - Block profiles for anyone under 18 entirely (section 4).
- **Birth details:** treat exact birth time and place as private by default. Show only derived matching results (for example, a compatibility score), not the raw chart, unless the owner opts in.
- **Off-platform risk:** masked numbers and meeting-safety tips (meet in public, tell family), referencing police and I4C guidance.

### Gaps
- No primary source was retrieved on Shaadi.com, Jeevansathi or BharatMatrimony's current photo-protection or family-profile consent practices.
- I found no Indian regulatory guidance on screenshot blocking or photo blurring.
- The Match Group India safety article could not be fetched to confirm its date and details.
