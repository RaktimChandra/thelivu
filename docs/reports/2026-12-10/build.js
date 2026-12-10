// Thelivu status report, 10 Dec 2026 (Word). Run: node build.js
const fs = require("fs");
const {
  Document, Packer, Paragraph, TextRun, Table, TableRow, TableCell, WidthType, ShadingType,
  HeadingLevel, AlignmentType, LevelFormat, BorderStyle, Footer, PageNumber, Header,
} = require("docx");

const TEAL = "1E7568", NIGHT = "152F45", MUTED = "5B6B70", SOFT = "E3F1ED", LINE = "D2DEDA";
const FONT = "Calibri";
const W = 9638; // A4 text width at 2 cm margins (DXA)

const t = (text, o = {}) => new TextRun({ text, font: FONT, size: o.size ?? 22, bold: o.bold, color: o.color, italics: o.italics });
const p = (text, o = {}) => new Paragraph({ spacing: { after: o.after ?? 120, line: 276 }, alignment: o.align, children: Array.isArray(text) ? text : [t(text, o)] });
const h1 = (text) => new Paragraph({ heading: HeadingLevel.HEADING_1, children: [new TextRun({ text, font: FONT })] });
const h2 = (text) => new Paragraph({ heading: HeadingLevel.HEADING_2, children: [new TextRun({ text, font: FONT })] });
const bullet = (parts) => new Paragraph({ numbering: { reference: "dots", level: 0 }, spacing: { after: 60, line: 276 },
  children: (Array.isArray(parts) ? parts : [parts]).map((x) => (typeof x === "string" ? t(x) : x)) });
const b = (text) => t(text, { bold: true });

const border = { style: BorderStyle.SINGLE, size: 4, color: LINE };
const borders = { top: border, bottom: border, left: border, right: border };
function table(widths, head, rows, o = {}) {
  const cell = (text, w, isHead, i) => new TableCell({
    width: { size: w, type: WidthType.DXA }, borders,
    shading: isHead ? { type: ShadingType.CLEAR, color: "auto", fill: NIGHT } : (o.zebra && i % 2 ? { type: ShadingType.CLEAR, color: "auto", fill: "F4F8F7" } : undefined),
    margins: { top: 60, bottom: 60, left: 100, right: 100 },
    children: String(text).split("\n").map((line) => new Paragraph({ spacing: { after: 0 }, children: [t(line, { size: 19, bold: isHead, color: isHead ? "FFFFFF" : undefined })] })),
  });
  return new Table({
    width: { size: widths.reduce((a, x) => a + x, 0), type: WidthType.DXA }, columnWidths: widths,
    rows: [new TableRow({ tableHeader: true, children: head.map((x, j) => cell(x, widths[j], true, 0)) }),
      ...rows.map((r, i) => new TableRow({ cantSplit: true, children: r.map((x, j) => cell(x, widths[j], false, i)) }))],
  });
}
const gap = () => new Paragraph({ spacing: { after: 80 }, children: [] });

// Headline figures, as a 4-cell band
function figures(items) {
  const w = Math.floor(W / items.length);
  return new Table({
    width: { size: w * items.length, type: WidthType.DXA }, columnWidths: items.map(() => w),
    rows: [new TableRow({ children: items.map(([big, small]) => new TableCell({
      width: { size: w, type: WidthType.DXA }, shading: { type: ShadingType.CLEAR, color: "auto", fill: SOFT },
      borders: { top: { style: BorderStyle.SINGLE, size: 12, color: "FFFFFF" }, bottom: { style: BorderStyle.SINGLE, size: 12, color: "FFFFFF" },
        left: { style: BorderStyle.SINGLE, size: 12, color: "FFFFFF" }, right: { style: BorderStyle.SINGLE, size: 12, color: "FFFFFF" } },
      margins: { top: 140, bottom: 140, left: 160, right: 120 },
      children: [new Paragraph({ spacing: { after: 40 }, children: [t(big, { size: 36, bold: true, color: TEAL })] }),
        new Paragraph({ spacing: { after: 0 }, children: [t(small, { size: 18, color: MUTED })] })],
    })) })],
  });
}

const tasks = JSON.parse(fs.readFileSync(__dirname + "/tasks.json", "utf8"));

const body = [
  new Paragraph({ spacing: { after: 60 }, children: [t("THELIVU (தெளிவு) · COGNITIVE REMEDIATION PLATFORM", { size: 18, bold: true, color: TEAL })] }),
  new Paragraph({ spacing: { after: 80 }, children: [t("Status report", { size: 52, bold: true, color: NIGHT })] }),
  p([t("Period 21 November – 10 December 2026 · Release 0.3.2 · Prepared by Raktim Chandra (engineering) for the SRM MCH&RC / SCARF study team and CINTEL", { size: 20, color: MUTED })], { after: 240 }),

  h1("1. Summary"),
  p("All 21 training tasks in the client's design document of 1 December are built to that specification and tested, and the platform around them is complete: the patient app syncs with a clinic server, the clinic portal covers enrolment through follow-up, and a production hosting kit is ready and verified automatically. The platform owner sees every clinic's every patient, and now drafts and publishes the notices and agreements that clinics, staff and patients accept. What remains before real participants use it is outside the code: a cloud account and domain, a release signing key, the client's answers to the design questions, counsel's review of the legal templates, and ethics approval."),
  figures([["21 / 21", "client tasks built (1.A–7.C)"], ["45", "API endpoints, all documented"], ["10", "clinic portal pages"], ["6 / 6", "automated checks green on GitHub"]]),
  gap(),
  p("This version replaces the earlier set of 10 games shown on 21 November. Four of those were reworked to the client's tasks, six were archived, and seventeen tasks are new.", { after: 160 }),

  h1("2. What was built in this period"),
  table([2300, 7338], ["Area", "Delivered"], [
    ["Training tasks", "All 21 client tasks across 7 domains, each with one difficulty variable per level step, a strategy prompt, an everyday practice activity, self-playing demonstration and voice, in Tamil, Hindi and English."],
    ["Adaptation", "Block-based, as the document asks: accuracy first, speed second, steady across blocks; eases after a hard block; offers a break when the person tires. Thresholds are settings the clinic can change."],
    ["Readiness", "A short check of text size, hearing, tap speed, reading comfort and familiar places before training; the tap speed adjusts time goals so motor speed is not mistaken for cognition."],
    ["Three outcomes", "Game performance, strategy use and daily-life practice recorded separately and shown separately to clinicians."],
    ["App ↔ server", "Patients sign in with the clinic-issued ID and PIN; results upload automatically when online; clinician difficulty settings and safety alerts flow both ways. Works fully offline."],
    ["Clinic portal", "Roster; enrolment with a printable ID-and-PIN card; progress graphs; three outcomes; difficulty control; consent per purpose; pause, withdraw, PIN reset, sign out of a lost phone; safety-alert follow-up notes; staff and clinic management."],
    ["Multi-clinic platform", "Clinics subscribe and are isolated from each other inside the database. The platform owner onboards and suspends clinics and sees every clinic's every patient: a roster with a clinic column and filter, and for each patient progress, outcomes and a full activity timeline (sessions, games and level changes, answers, comfort checks, alerts, consent and notice changes, staff actions)."],
    ["Notices and agreements", "The owner drafts from seven shipped templates (patient notice in Tamil, Hindi and English; clinic subscription agreement; data processing agreement; staff terms; study consent form), fills in the blanks and publishes. Clinic staff must tick and accept the current versions before using the portal; patients read the notice in the app and choose research, app improvement and model training, all off by default. Every acceptance is kept with its version and time."],
    ["Data for research and models", "Consent recorded per purpose (care, research, product improvement, model training), from the signed form (with legal representative and impartial witness where needed) or the patient's own choice in the app. Export for research or model training is pseudonymised and includes only patients whose latest consent allows it."],
    ["Data protection", "Erasure of withdrawn patients (details only, or everything), final and audited; a retention command with a one-year minimum; per-patient data download; breach-response procedure with the CERT-In and DPDP deadlines; a data protection impact assessment for sign-off."],
    ["Security", "Database-level clinic isolation, two-factor sign-in for staff (required for admins), revocable sign-ins, lockout and rate limiting, weak-PIN refusal, HTTPS with strict browser policies, full audit trail with a viewer for admins, per-patient data download for access requests, dependency vulnerability scanning, accessibility checks (WCAG 2.1 AA)."],
    ["Android", "Back button and incoming calls handled safely: the app never closes mid-training, and time away is not counted as response time. Works without a Tamil or Hindi phone voice by showing the words."],
    ["Calibration pilot", "A report tool turns pilot data into per-level advice on time goals and difficulty, and how often participants sit near the 75–80% target."],
    ["Hosting", "Production kit: automatic HTTPS, API, PostgreSQL, nightly backups, load balancing. Verified on every change by an automated test that boots the real stack."],
    ["Documentation", "Per-domain task specifications, architecture, requirements traceability, security and data protection, deployment guide, phone test plan, 3D architecture model, progress log."],
  ], { zebra: true }),
  gap(),

  h1("3. The 21 tasks"),
  p("Numbering and primary targets follow the client's document. Every task is a training prototype, not a validated assessment.", { after: 100 }),
  table([800, 3500, 2400, 2138], ["Task", "Name", "Domain", "Primary target"],
    tasks.map(([task, name, domain, target]) => [task, name, domain, target]), { zebra: true }),
  gap(),

  h1("4. Compliance with the client's design rules"),
  table([700, 4300, 4638], ["Rule", "What the document asks", "How it is met"], [
    ["C1", "A distinct primary target per task", "Recorded in each task's manifest; an automated test fails if two tasks share one."],
    ["C2", "Harder in thinking, not in using the screen", "Automated test rejects levels that change text or button size."],
    ["C5", "One difficulty variable at a time", "Automated test on all 21 level tables."],
    ["C6", "Instructions, demonstration, practice, supportive feedback", "Self-playing demo with voice; practice that never counts; no red error colour."],
    ["C7", "Accuracy first, speed second; stable blocks; reduce or break when tired", "Block adapter, unit-tested; reasons shown to the patient and the clinician."],
    ["C8–C9", "Check vision, hearing, motor speed, literacy, language, familiarity; separate motor from cognitive difficulty", "Readiness check; tap-speed baseline scales time goals."],
    ["C10", "Low-risk transfer; no substitute for clinical assessment", "Fixed claim text on every task; everyday activities chosen to be safe."],
    ["C11", "A strategy prompt for every task", "All 21 have one; those the document did not supply are marked \"proposed\" for your review."],
    ["C12", "Track game, strategy and transfer separately", "Separate records and separate portal tabs."],
    ["C13", "A common specification per prototype", "THL-SPEC-D1 to D7, one section per task."],
  ], { zebra: true }),
  gap(),

  h1("5. Quality and testing"),
  p("Every change runs six automated check groups on GitHub: the app's 55 tests, the API with a real database (80% of its code exercised), the portal (25 tests), the contracts, a whole-system test with the real app, a 259-check security test that attacks the server from outside, twelve acceptance stories clicked through in a real browser, and a boot of the production stack. All pass on the current version. A load test with 2,000 patients and 7.2 million answers showed the owner's list in half a second and 6,600 answers a second accepted by one server.", { after: 100 }),
  table([2700, 6938], ["Problems found by testing and fixed this period", "Why it mattered"], [
    ["Owner's list would have stalled", "With months of data the all-clinics list took over a minute. A daily summary kept up to date on upload brought it to half a second."],
    ["Demo mode shown to real clinics", "The live website offered a synthetic-data mode to real staff. Hidden in production."],
    ["Uploads from the phone were rejected", "Whole numbers became decimals when queued data was re-read; the server refused every batch. Found by the new whole-system test before any real use."],
    ["Automated checks had never run", "A configuration error made GitHub reject the workflow since November. Fixed; all checks now run on every change."],
    ["Database driver vulnerability", "A published SQL-injection advisory affected the driver version in use. Upgraded."],
    ["Browser could not save some portal changes", "PIN reset and status changes were blocked by a cross-site rule. Fixed, with a check that prevents a repeat."],
    ["Sign-ins could not be withdrawn", "A lost phone stayed signed in for 30 days. Every request now checks the account; the clinic can sign a phone out at once."],
    ["Consent could not be recorded", "The export depended on consent that only a database administrator could enter. Added to the portal and the API."],
    ["Safety alerts could not be closed", "Alerts piled up. Clinicians now record a follow-up note."],
    ["Shared phones", "A second patient on the same phone could have uploaded the first patient's unsent results under their own account. Prevented and tested."],
    ["Portal dependency advisories", "A high-severity redirect advisory in the routing library. Upgraded; zero known vulnerabilities."],
    ["Android Back closed the app", "The engine's default would have ended a game or a session with one press. Fixed and tested."],
    ["Calls during a task", "Time spent on a call would have counted as response time. The task now pauses."],
    ["Session minutes never reached clinics", "Minutes trained stayed on the phone, so the portal would have shown zero for everyone. Now uploaded and checked end to end."],
    ["One bad row blocked a phone", "A batch with one invalid row was refused whole and retried forever. Valid rows are now kept and the rest reported."],
    ["Erased patient sign-in", "An erased patient's ID caused a server error that revealed the ID existed. It now looks like any unknown ID."],
    ["Faces failed to draw", "In the emotion task an open mouth could cross itself and not draw. Fixed for every expression."],
  ], { zebra: true }),
  gap(),

  h1("6. Hosting"),
  p("The production kit is complete and tested, but it is not yet running on a public server, because that needs an account with a cloud provider in India and a domain name, which are paid services that the project or university must set up. Indicative costs are ₹1,500–3,500 a month for one server, or ₹5,000–10,000 with a managed database (recommended for participant data), plus about ₹800–1,500 a year for a domain. Once the account exists, deployment is a documented sequence of about eight steps."),
  p("For today's demonstration: the clinic portal runs as a private preview with synthetic data (link shared separately), and the demo APK works offline on any Android phone."),

  h1("7. Deliverables"),
  table([3400, 6238], ["Item", "Notes"], [
    ["thelivu-demo-0.3.2.apk", "Android demo, offline; sign in with THL-DEMO-01 and PIN 2468; shows the privacy notice and choices first. Signed with a demo key: not for store or study distribution."],
    ["Clinic portal preview (link)", "Synthetic data; explore as clinic admin or platform admin."],
    ["Source code (private GitHub repository)", "Patient app, API, portal, contracts, hosting kit, tests, documentation."],
    ["Phone test plan (THL-TEST-001)", "69 checks with expected results, including all 21 tasks and the privacy notice."],
    ["Security and data protection (THL-SEC-001 to 003)", "Data inventory, access rules, notices and agreements, consent, erasure and retention, research export, breach response, impact assessment."],
    ["Legal templates", "Seven drafts for counsel, in the portal and the repository."],
    ["Deployment guide (THL-OPS-001)", "Host options, step-by-step first deployment, backups, scaling, monitoring."],
    ["Architecture, requirements, task specifications", "Including a 3D architecture model (interactive page and .glb file)."],
    ["Handover list", "Every remaining step, who does it, why and how."],
  ], { zebra: true }),
  gap(),

  h1("8. Decisions needed"),
  h2("From the clinical team"),
  bullet([b("Level-change thresholds (CLIENT?-1). "), t("We use ≥80% on two blocks to step up, <60% on one or <70% on two to step down. Confirm or adjust; they are settings.")]),
  bullet([b("Recorded voices (CLIENT?-2). "), t("Human recordings are better than phone speech for the verbal tasks: about 300 short clips in three languages. Will the team record them?")]),
  bullet([b("Face photographs (CLIENT?-3). "), t("Task 7.A uses drawn faces until a validated Indian face set (e.g. IIM Indore IFD) is licensed.")]),
  bullet([b("Free answers at low levels (CLIENT?-4). "), t("On a phone we offer choices plus \"something else\". Is choosing acceptable at the lower levels?")]),
  bullet([b("Proposed strategy prompts (CLIENT?-5). "), t("Confirm or rewrite the prompts Thelivu wrote where the document had none.")]),
  bullet([b("Retention period. "), t("How long data is kept after a patient withdraws (at least one year by law); the erasure command then runs on a schedule.")]),
  h2("From the project owners"),
  bullet([b("Hosting: "), t("choose a provider and set up billing and a domain; we deploy and verify.")]),
  bullet([b("Release signing key: "), t("create and keep the key that will sign the study APK.")]),
  bullet([b("Legal documents: "), t("counsel reviews the seven templates; the owner fills in the blanks (legal name, grievance contact, fees, jurisdiction, hosting) and publishes them in the portal; a native speaker checks the Tamil and Hindi notice.")]),
  bullet([b("Approvals: "), t("ethics committee approval of the consent form and data flows; sign the impact assessment; a data-sharing agreement before any data leaves SRM for model training.")]),
  gap(),

  h1("9. Next two weeks"),
  bullet("Phone testing on low-end and recent Android phones with the test plan; fix what it finds."),
  bullet("Deploy to the chosen host and run the clinic-server checks end to end."),
  bullet("Calibration pilot with the clinical team to confirm time goals and thresholds (needs participants)."),
  bullet("Recorded voices and licensed face photographs once the decisions above are made."),
  bullet("Independent penetration test before real participant data."),

  h1("10. Known limitations"),
  bullet("The app's on-phone encryption key is stored in the app's private storage, not yet in the Android Keystore."),
  bullet("Phone text-to-speech can start slowly on some devices; recorded voices remove this."),
  bullet("The adaptive rules are the client's rule-based design; no machine-learning model is trained until consented data exists."),
  bullet("All data so far is synthetic. Nothing here has been used with participants."),
];

const doc = new Document({
  creator: "Raktim Chandra", title: "Thelivu status report, 10 Dec 2026",
  styles: {
    default: { document: { run: { font: FONT, size: 22 } } },
    paragraphStyles: [
      { id: "Heading1", name: "Heading 1", basedOn: "Normal", next: "Normal", quickFormat: true,
        run: { font: FONT, size: 30, bold: true, color: NIGHT }, paragraph: { spacing: { before: 320, after: 140 }, keepNext: true, outlineLevel: 0,
          border: { bottom: { style: BorderStyle.SINGLE, size: 6, color: TEAL, space: 4 } } } },
      { id: "Heading2", name: "Heading 2", basedOn: "Normal", next: "Normal", quickFormat: true,
        run: { font: FONT, size: 24, bold: true, color: TEAL }, paragraph: { spacing: { before: 200, after: 100 }, keepNext: true, outlineLevel: 1 } },
    ],
  },
  numbering: { config: [{ reference: "dots", levels: [{ level: 0, format: LevelFormat.BULLET, text: "•", alignment: AlignmentType.LEFT,
    style: { paragraph: { indent: { left: 500, hanging: 280 } } } }] }] },
  sections: [{
    properties: { page: { size: { width: 11906, height: 16838 }, margin: { top: 1134, bottom: 1134, left: 1134, right: 1134 } } },
    headers: { default: new Header({ children: [new Paragraph({ alignment: AlignmentType.RIGHT, children: [t("Thelivu · status report · 10 Dec 2026 · confidential", { size: 16, color: MUTED })] })] }) },
    footers: { default: new Footer({ children: [new Paragraph({ alignment: AlignmentType.CENTER, children: [
      new TextRun({ font: FONT, size: 16, color: MUTED, children: ["Page ", PageNumber.CURRENT, " of ", PageNumber.TOTAL_PAGES] })] })] }) },
    children: body,
  }],
});

Packer.toBuffer(doc).then((buf) => { fs.writeFileSync(__dirname + "/Thelivu-Status-Report-2026-12-10.docx", buf); console.log("ok"); });
