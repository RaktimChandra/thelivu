# THL-COST-001 · What the remaining steps cost

10 December 2026 · Indian rupees · prices change, so get quotes before committing

How to read this: **Fixed** figures come from a published price list (source given). **Market** figures are typical ranges published by Indian vendors. **Estimate** figures are my judgement for budgeting; get a quote. Dollar prices are converted at ₹93 per US dollar (early December 2026); check the day's rate.

---

## 1. Summary

| Stage | One-time | Every month after |
|---|---|---|
| **A. Start the pilot** (one clinic, 10–30 patients, research use) | **₹3.5 – 8 lakh** | **₹5,000 – 10,000** (hosting ₹5,000 – 8,000) |
| **B. Launch to paying clinics** (about 10 clinics, 1,000 patients) | **₹6 – 20 lakh more**, mostly regulatory and features | **₹15,000 – 40,000** for hosting (₹15,000 – 19,000) and tools, plus people |
| **C. Scale** (about 100 clinics, 10,000 patients) | ₹3 – 10 lakh more (high availability, certifications) | ₹40,000 – 1,00,000 for hosting and tools, plus people |

The largest unknown is whether Thelivu counts as medical device software for sale (step 3.1 of the roadmap). If it does, add a quality management system and the licensing route; if it stays a research tool, that cost falls away.

---

## 2. One-time costs

| Item | Stage | Cost | Basis |
|---|---|---|---|
| Google Play developer account (organisation) | A | $25 once (≈ ₹2,300) | Fixed (Google) |
| D-U-N-S number (needed for that account) | A | Free | Fixed (Google: applying through Dun & Bradstreet is free) |
| Domain, e.g. `thelivu.in` | A | ₹700 – 1,500 a year | Estimate |
| Company registration, if a new entity is needed | A | ₹8,000 – 25,000 | Estimate (company secretary) |
| Counsel: review the 7 templates and the clinic contract | A | ₹50,000 – 2,00,000 | Estimate (quote from a health-data lawyer) |
| Regulatory consultant: written opinion on medical-device status and class | A | ₹50,000 – 2,00,000 | Estimate |
| Penetration test: web portal | A | ₹40,000 – 1,50,000 | Market (2026 Indian VAPT ranges) |
| Penetration test: Android app | A | ₹50,000 – 1,50,000 | Market |
| Penetration test: API | A | ₹40,000 – 1,20,000 | Market |
| Native-speaker check of Tamil and Hindi | A | ₹10,000 – 30,000, or staff time | Estimate |
| Ethics committee fee | A | As the institution charges | Institution |
| Recorded voices, 3 languages (about 10–15 finished minutes each) | B | ₹30,000 – 1,00,000 | Market (Indian e-learning voice-over ₹500 – 2,000 a minute) plus editing |
| Licensed face photographs (research licence) | B | Usually free for research; confirm with the database | Estimate |
| Engineering still to do after 0.4.0 (alert escalation, credit notes and TDS, invoice PDFs, blinding and need-to-know access, idle and age checks done; partitioning and monitoring at scale): about 6–8 weeks, see GAP-REGISTER.md | B | ₹1,00,000 – 3,00,000 if hired; time only if Raktim builds them | Estimate |
| If medical device, Class A or B: government licence fee | B | ₹5,000 a site + ₹500 a device | Fixed (CDSCO fee schedule) |
| If medical device: quality management system, notified-body audit, technical file, consultant | B | ₹3,00,000 – 10,00,000+ | Estimate (varies widely) |
| Trademark "Thelivu" (optional) | B | ₹10,000 – 30,000 with attorney | Estimate |
| ISO 27001 (optional, large hospitals ask) | C | ₹3,00,000 – 8,00,000 first year | Estimate |
| Apple developer account, only if an iPhone app is wanted | C | $99 a year (≈ ₹9,200) | Fixed (Apple) |

---

## 3. Monthly running costs

### Hosting (India region, AWS Mumbai prices, on demand)

| Stage | Set-up | Dollars a month | Rupees a month |
|---|---|---|---|
| Cheapest pilot | One Lightsail server, 4 GB ($24), running everything with the included Docker set-up (API, portal, PostgreSQL, nightly backups) + snapshots | about $27 | about ₹2,500 |
| **Recommended pilot** | One EC2 t4g.medium server for API and portal (about $16) + managed PostgreSQL db.t4g.small (about $31) or db.t4g.medium (about $61) + disks and backups | $55 – 85 | ₹5,000 – 8,000 |
| Launch, about 10 clinics / 1,000 patients | Two t4g.medium servers behind a load balancer + db.t4g.medium with a standby in a second zone + backups, logs | about $170 – 200 | ₹15,000 – 19,000 |
| Scale, about 100 clinics / 10,000 patients | Three t4g.large servers + db.t4g.large with standby and a read replica + about 250 GB more data a year + backups, logs | about $450 – 850 | ₹40,000 – 80,000 |

One-year reserved pricing cuts the database cost by about a quarter. Data sent to phones is small and stays inside the included allowance. At scale this is roughly ₹4–8 per patient per month. If SRM can host it on its own servers with public HTTPS, the cash cost is close to zero.

**First year, hosting only:** about 6 months of pilot at ₹6,500 plus 6 months of launch at ₹17,000 = **about ₹1.4 lakh**, plus the domain (₹700 – 1,500).

### Tools and services

| Item | Cost a month | Basis |
|---|---|---|
| Work email (3–5 addresses) | ₹0 – 1,000 | Estimate |
| Password manager for the team | ₹500 – 1,500 | Estimate |
| Uptime monitoring with phone alerts | ₹0 – 1,500 | Estimate (free tiers exist) |
| SMS for safety alerts (DLT-registered sender) | about ₹0.15 – 0.30 a message | Estimate |
| Email sending (password reset, alerts) | ₹0 – 1,500 | Estimate |

### People (the real running cost)

| Role | When | Rough cost | Basis |
|---|---|---|---|
| Support and clinic onboarding (part-time) | From launch | ₹15,000 – 40,000 a month | Estimate |
| Engineer for maintenance, updates, on-call | From launch | ₹40,000 – 1,20,000 a month, or a retainer | Estimate |
| Grievance officer | From launch | Usually an existing person's role | — |
| Yearly penetration test | Every year | ₹1,30,000 – 4,20,000 | Market (same ranges as above) |
| Yearly legal review of documents | Every year | ₹25,000 – 1,00,000 | Estimate |

---

## 4. What is already paid for

Nothing so far has cost money: the code, tests, documents, the demo APK, the web demo and the legal templates were built without paid services. GitHub (private repository and automatic checks) runs on the free tier at today's usage.

---

## 5. Sources for fixed and market figures

- Google Play: one-time registration fee; D-U-N-S number free through Dun & Bradstreet (support.google.com/googleplay/android-developer/answer/13628312).
- AWS RDS db.t4g.small, db.t4g.medium and db.t4g.large monthly prices, Mumbai (bytebase.com/dbcost, from AWS price lists, updated July 2026); EC2 t4g prices in ap-south-1 (devzero.io, cloudprice.net, ec2db); Lightsail bundles (aws.amazon.com/lightsail/pricing).
- Exchange rate: about ₹92.9 per dollar on 3 December 2026 (interbank).
- VAPT market ranges in India, 2026 (tcsa.in/resources/vapt-cost-india-2026; securiumsolutions.com; getastra.com).
- CDSCO manufacturing licence fees for Class A/B devices (cdscomdonline.gov.in fee schedule); medical device software guidance (CDSCO/MD/GD/MDSW/01/2026).
- Voice-over market rates (IndiaMART listings for Indian-language e-learning voice-over).
