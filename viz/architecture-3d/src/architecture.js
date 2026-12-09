// Single source of truth for the 3D model. Status: built | progress | planned.
// Paths point into the repository so a viewer can find the real code.
export const STATUS = {
  built: { color: 0x1e7568, label: "Built and tested" },
  progress: { color: 0xd49a33, label: "In progress" },
  planned: { color: 0x8aa0b8, label: "Planned slot (ready to plug in)" },
};

export const CORE = [
  ["App coordinator", "built", "apps/patient-app/core/app.gd", "Navigation, sign-in, daily tracking (R2), session lifecycle, block decisions and events."],
  ["Block adapter", "built", "apps/patient-app/core/block_adapter.gd", "Client rule: accuracy first, speed second, steady across blocks; eases on a hard block; holds when tired (ADR-0008)."],
  ["Session engine", "built", "apps/patient-app/core/session_engine.gd", "Daily plan by domain; readiness check, strategy prompt, play, everyday practice card."],
  ["Encrypted store", "built", "apps/patient-app/core/services/store.gd", "Offline state on the phone, encrypted file, backups disabled; atomic saves."],
  ["Telemetry queues", "built", "apps/patient-app/core/services/telemetry.gd", "Every trial and event is queued offline and uploaded exactly as stored; duplicates are ignored by the server."],
  ["Clinic sync (Api)", "built", "apps/patient-app/core/services/api.gd", "Sign-in with the clinic, upload every 2 minutes and after sessions, alerts, clinician overrides; safe on shared phones."],
  ["Languages and voice", "built", "apps/patient-app/core/services/i18n.gd", "Tamil, Hindi, English; recorded clips first, phone text-to-speech as fallback (R14)."],
  ["Module registry", "built", "apps/patient-app/core/services/module_registry.gd", "Discovers the 21 tasks from module.json, validates them, skips a broken one safely."],
];

export const SDK = [
  ["GameModule base", "built", "apps/patient-app/sdk/game_module.gd", "Trial loop, pause-aware timing, scored and multi-item trials, supportive feedback, self-playing demo."],
  ["Game context", "built", "apps/patient-app/sdk/game_context.gd", "Level table, theme, random source, clinician overrides, trials per block."],
  ["Theme packs", "built", "apps/patient-app/sdk/theme_pack.gd", "Same mechanism, different scenery: themes never change difficulty."],
  ["Shared widgets", "built", "apps/patient-app/sdk/ui/pick_grid.gd", "PickGrid (multi-select answers) and FillerTask (non-verbal delay filler) used across tasks."],
  ["Media", "built", "apps/patient-app/sdk/media.gd", "Licensed photos drop in when approved; drawn faces until then."],
  ["Design system", "built", "apps/patient-app/sdk/ui/ui.gd", "Calm colours, large touch targets, Tamil and Hindi fonts, no red for errors."],
];

export const SCREENS = ["Language", "Sign-in", "Readiness", "Home", "Activities", "Strategy", "Game", "Review", "Everyday practice", "Progress", "Settings", "Safety"];

export const DOMAINS = [
  {
    "id": "attention",
    "name": "1 · Attention",
    "games": [
      [
        "1.A Catch Your Bus",
        "built",
        "d1_attention/catch_your_bus",
        "Primary target: sustained attention. 9 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "1.B Find It on the Shelf",
        "built",
        "d1_attention/find_on_shelf",
        "Primary target: selective attention. 6 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "1.C Watch the Door, Listen for Your Name",
        "built",
        "d1_attention/watch_the_door",
        "Primary target: divided attention. 6 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ]
    ]
  },
  {
    "id": "speed",
    "name": "2 · Speed",
    "games": [
      [
        "2.A Sort the Deliveries",
        "built",
        "d2_speed/sort_deliveries",
        "Primary target: rapid visual discrimination and categorisation. 8 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "2.B Check the Price Tags",
        "built",
        "d2_speed/check_price_tags",
        "Primary target: speeded visual comparison. 8 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "2.C Find the Sign",
        "built",
        "d2_speed/find_the_sign",
        "Primary target: rapid visual scanning. 8 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ]
    ]
  },
  {
    "id": "wm",
    "name": "3 · Working mem.",
    "games": [
      [
        "3.A Update the Basket",
        "built",
        "d3_working_memory/update_basket",
        "Primary target: updating information in working memory. 7 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "3.B Rearrange the Errands",
        "built",
        "d3_working_memory/rearrange_errands",
        "Primary target: verbal working-memory manipulation. 5 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "3.C Track the Delivery Van",
        "built",
        "d3_working_memory/track_van",
        "Primary target: visuospatial working-memory updating. 6 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ]
    ]
  },
  {
    "id": "verbal",
    "name": "4 · Verbal learning",
    "games": [
      [
        "4.A Remember the Shopping List",
        "built",
        "d4_verbal/shopping_list",
        "Primary target: learning and delayed recall of verbal material. 6 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "4.B Pass On the Message",
        "built",
        "d4_verbal/pass_message",
        "Primary target: memory for meaningful spoken information. 6 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "4.C Learn Names and Roles",
        "built",
        "d4_verbal/names_roles",
        "Primary target: verbal associative learning. 5 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ]
    ]
  },
  {
    "id": "visual",
    "name": "5 · Visual learning",
    "games": [
      [
        "5.A Where Did I Put It?",
        "built",
        "d5_visual/where_put_it",
        "Primary target: object-location learning. 7 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "5.B Remember the Route",
        "built",
        "d5_visual/remember_route",
        "Primary target: visual-spatial sequence learning. 8 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "5.C Pack From Memory",
        "built",
        "d5_visual/pack_from_memory",
        "Primary target: visual item learning and recognition. 7 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ]
    ]
  },
  {
    "id": "reason",
    "name": "6 · Reasoning",
    "games": [
      [
        "6.A Plan the Errands",
        "built",
        "d6_reasoning/plan_errands",
        "Primary target: planning under constraints. 5 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "6.B Shop Within a Budget",
        "built",
        "d6_reasoning/shop_budget",
        "Primary target: comparing options and making decisions under constraints. 5 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "6.C Solve the Household Problem",
        "built",
        "d6_reasoning/household_problem",
        "Primary target: generating, evaluating and revising solutions. 4 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ]
    ]
  },
  {
    "id": "social",
    "name": "7 · Social",
    "games": [
      [
        "7.A Read the Emotion in Context",
        "built",
        "d7_social/emotion_context",
        "Primary target: emotion perception and understanding. 4 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "7.B What Might They Mean?",
        "built",
        "d7_social/what_they_mean",
        "Primary target: understanding intentions and nonliteral communication. 4 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ],
      [
        "7.C Consider Another Explanation",
        "built",
        "d7_social/another_explanation",
        "Primary target: flexible social attribution. 4 levels, one difficulty variable per step; strategy prompt and everyday practice."
      ]
    ]
  }
];

export const CLOUD = [
  ["Go API (26 routes)", "built", "services/api", "Sign-in, revocable sessions, telemetry and events, three outcomes, consent, accounts, alerts, research export. Every request runs in a clinic-scoped transaction."],
  ["PostgreSQL + row-level security", "built", "services/api/migrations", "Clinic A can never read clinic B's rows, enforced by the database itself (integration-tested). Migrations 0001-0004."],
  ["Audit log", "built", "services/api/internal/patients/patients.go", "Every read and change of patient data, every account and consent change, every export."],
  ["Consent per purpose", "built", "services/api/internal/patients/consent.go", "Care, research, product improvement and model training; withdrawal takes effect at once."],
  ["Research export", "built", "services/api/internal/patients/research.go", "Pseudonymised, consent-gated trials for research and model training; platform admin only, audited."],
];

export const PORTAL = [
  ["Patient roster + enrolment", "built", "apps/clinic-portal/src/pages/Patients.tsx", "Who signed in today, trials, last 7 days, alerts; enrol with a printable ID-and-PIN card (R1, R2, R10)."],
  ["Progress graphs", "built", "apps/clinic-portal/src/pages/PatientDetail.tsx", "Training time, accuracy and response time, errors, level by task (R11, R13, R15)."],
  ["Three outcomes", "built", "apps/clinic-portal/src/components/OutcomesPanel.tsx", "Game, strategy use, daily life and readiness, kept apart as the client asks (C12)."],
  ["Difficulty control", "built", "apps/clinic-portal/src/pages/PatientDetail.tsx", "Set, hold or bound a task's level with an audited reason (R16)."],
  ["Consent + account", "built", "apps/clinic-portal/src/components/AccountPanel.tsx", "Consent per purpose; pause, withdraw, PIN reset, sign out devices."],
  ["Safety alerts", "built", "apps/clinic-portal/src/pages/Alerts.tsx", "Every 'I'm not feeling well' press, closed with a follow-up note."],
  ["Staff", "built", "apps/clinic-portal/src/pages/Staff.tsx", "Clinic admins add and disable staff of their clinic."],
  ["Clinics", "built", "apps/clinic-portal/src/pages/Clinics.tsx", "Platform admin onboards and suspends subscribing clinics."],
];

export const TOUR = [
  { target: "overview", title: "Thelivu at a glance", text: "Three buildings: the patient app (left), the cloud (right) and the clinic portal (front). Light flowing between them is data: trials and events go up, clinician settings come back." },
  { target: "floor:core", title: "Ground floor · Core", text: "Works fully offline on the phone: the block adapter (accuracy first, speed second), session plan, encrypted storage, queues, and the clinic sync that uploads when online." },
  { target: "floor:sdk", title: "First floor · Game SDK", text: "The engine every task shares: timing, scored and multi-item trials, pause, gentle feedback, self-playing demos, and themes that change the scenery but never the difficulty." },
  { target: "domain:attention", title: "Seven domains, 21 tasks", text: "Every room is furnished: three everyday tasks per domain, numbered as in the client's design (1.A to 7.C). Each changes one difficulty variable per level and comes with a strategy prompt and an everyday practice activity." },
  { target: "domain:social", title: "Social cognition", text: "Read the Emotion in Context, What Might They Mean?, Consider Another Explanation. Faces are drawn in-app until licensed photographs are approved." },
  { target: "roof", title: "Roof · Screens", text: "Language, sign-in, readiness check, home, activities, strategy, game, review, everyday practice, progress, settings and the always-available safety screen." },
  { target: "building:cloud", title: "The cloud", text: "Go API and PostgreSQL. Row-level security walls each clinic off inside the database; sessions can be revoked at once; consent decides what may be exported for research or model training." },
  { target: "building:portal", title: "Clinic portal", text: "Clinicians enrol patients, follow progress and the three outcomes, adjust difficulty, record consent, follow up safety alerts. Admins manage staff and clinics." },
];
