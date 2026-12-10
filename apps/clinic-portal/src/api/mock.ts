// Deterministic synthetic data for demos and tests. Never real participants.
import { MODULES, MODULE_IDS } from "./modules.generated";
import type { ActivityItem, Alert, Consent, DayPoint, ModuleGame, ModuleStrategy, ModuleTransfer, ModulePoint, Outcomes, PatientSummary, Progress } from "./types";

function rng(seed: number) {
  let s = seed >>> 0;
  return () => {
    s = (s * 1664525 + 1013904223) >>> 0;
    return s / 4294967296;
  };
}

const NAMES = ["Meena", "Karthik", "Lakshmi", "Suresh", "Divya", "Arun", "Priya", "Murugan", "Kavitha", "Rajesh", "Anitha", "Senthil"];

export function isoDay(d: Date): string {
  return d.toISOString().slice(0, 10);
}

export const DEMO_CLINICS = [
  { id: "demo", name: "SRM MCH&RC Psychiatry (demo)" },
  { id: "demo-2", name: "SCARF Chennai (demo)" },
];
const NAMES_2 = ["Revathi", "Ganesh", "Fathima", "Vignesh", "Sangeetha", "Manoj", "Bhuvana", "Imran"];

export function mockPatients(today = new Date(), clinic = 0): PatientSummary[] {
  const r = rng(7 + clinic * 13);
  const names = clinic === 0 ? NAMES : NAMES_2;
  return names.map((name, i) => {
    const active = Math.floor(r() * 8);
    const signed = r() > 0.3;
    const last = new Date(today.getTime() - (signed ? r() * 6 : 24 + r() * 120) * 3600e3);
    const dd = String(1 + Math.floor(r() * 28)).padStart(2, "0");
    const mm = String(1 + Math.floor(r() * 12)).padStart(2, "0");
    return {
      id: `00000000-0000-4000-8000-${String(clinic * 100 + i + 1).padStart(12, "0")}`,
      thelivu_id: `${name.slice(0, 3).toUpperCase()}-${dd}${mm}-${"ACDEFGHJKM"[i % 10]}${"2346779"[(i * 3) % 7]}`,
      display_name: name,
      language: (["ta", "ta", "en", "hi"] as const)[i % 4],
      status: i === 9 ? "paused" : "active",
      study_arm: i % 2 === 0 ? "intervention" : "control",
      last_active: active === 0 && !signed ? null : last.toISOString(),
      days_active_7: signed ? Math.max(1, active) : active,
      trials_today: signed ? 20 + Math.floor(r() * 70) : 0,
      signed_in_today: signed,
      open_alerts: i === 3 ? 1 : 0,
      enrolled_at: new Date(today.getTime() - 40 * 86400e3).toISOString(),
      app_version: i % 5 === 4 ? "0.3.3" : "0.3.4",
      clinic_id: DEMO_CLINICS[clinic].id,
      clinic_name: DEMO_CLINICS[clinic].name,
    };
  });
}

// A plausible week-by-week rotation: each training day covers a few of the 21 tasks.
const MODS = MODULE_IDS;

export function mockProgress(patientId: string, days = 30, today = new Date()): Progress {
  const seed = parseInt(patientId.slice(-4), 10) || 1;
  const r = rng(seed * 31);
  const dayPts: DayPoint[] = [];
  const modPts: ModulePoint[] = [];
  const level: Record<string, number> = Object.fromEntries(MODS.map((m) => [m, 1]));
  for (let k = days - 1; k >= 0; k--) {
    const d = isoDay(new Date(today.getTime() - k * 86400e3));
    if (r() < 0.22) continue; // missed day
    const t = (days - k) / days; // 0..1 over the period: gentle learning curve
    const minutes = Math.round(18 + r() * 30);
    const trials = Math.round(minutes * 2.6);
    const acc = Math.min(0.95, 0.66 + 0.14 * t + (r() - 0.5) * 0.08);
    dayPts.push({
      day: d, trials, sessions: 1, accuracy: acc,
      rt_median_ms: Math.round(4200 - 1300 * t + (r() - 0.5) * 500),
      omissions: Math.round(trials * (0.08 - 0.04 * t) + r() * 2),
      commissions: Math.round(trials * (0.12 - 0.05 * t) + r() * 2),
      minutes, complete: minutes >= 30,
    });
    for (const m of MODS) {
      if (r() < 0.8) continue;
      const step = r() < 0.3 + 0.1 * t ? 1 : r() < 0.85 ? 0 : -1; // block adaptation moves slowly (ADR-0008)
      level[m] = Math.max(1, Math.min(MODULES[m].levels, level[m] + step));
      modPts.push({
        day: d, module_id: m, level_end: level[m], level_max: level[m],
        accuracy: Math.min(0.97, 0.7 + 0.12 * t + (r() - 0.5) * 0.1),
        rt_median_ms: Math.round((m.startsWith("d2_") ? 1600 : 3800) * (1 - 0.2 * t) * (0.9 + r() * 0.2)),
        trials: 12 + Math.round(r() * 20),
      });
    }
  }
  return { patient_id: patientId, days: dayPts, modules: modPts };
}

export function mockAlerts(today = new Date()): Alert[] {
  return [{
    id: 1, patient_id: "00000000-0000-4000-8000-000000000004", display_name: "Suresh", kind: "not_well",
    context: "game:d3_update_basket", created_at: new Date(today.getTime() - 2.5 * 3600e3).toISOString(), escalation_level: 0,
  }, {
    id: 2, patient_id: "00000000-0000-4000-8000-000000000003", display_name: "Lakshmi", kind: "missed_days",
    context: "last played 4 days ago", created_at: new Date(today.getTime() - 27 * 3600e3).toISOString(), escalation_level: 1,
  }];
}

export function mockOutcomes(patientId: string, today = new Date()): Outcomes {
  const seed = parseInt(patientId.slice(-4), 10) || 1;
  const r = rng(seed * 97);
  const game: ModuleGame[] = [];
  const strategy: ModuleStrategy[] = [];
  const transfer: ModuleTransfer[] = [];
  for (const m of MODULE_IDS) {
    if (r() < 0.15) continue; // not yet played
    const blocks = 2 + Math.floor(r() * 10);
    const level = Math.max(1, Math.min(MODULES[m].levels, 1 + Math.floor(blocks / 3)));
    const recent = Array.from({ length: Math.min(blocks, 6) }, (_, i) => +(0.62 + 0.04 * i + (r() - 0.5) * 0.12).toFixed(2));
    const last = recent[recent.length - 1];
    const decision = last >= 0.8 ? (r() < 0.5 ? "up" : "stay") : last < 0.6 ? "down" : "stay";
    game.push({
      module_id: m, blocks, level, next_level: decision === "up" ? Math.min(level + 1, MODULES[m].levels) : decision === "down" ? Math.max(1, level - 1) : level,
      last_decision: decision, last_reason: decision === "up" ? "stable_high_accuracy" : decision === "down" ? "low_accuracy" : "consolidating",
      last_accuracy: last, recent_accuracy: recent, fatigue_blocks: r() < 0.2 ? 1 : 0,
      last_at: new Date(today.getTime() - r() * 6 * 86400e3).toISOString(),
    });
    const n = 1 + Math.floor(r() * 3);
    strategy.push({ module_id: m, responses: n, answers: { helped: Math.ceil(n * r()), little: r() < 0.4 ? 1 : 0, not_really: r() < 0.2 ? 1 : 0 } });
    if (r() < 0.55) {
      const logs = 1 + Math.floor(r() * 4);
      transfer.push({ module_id: m, logs, ratings: { easy: Math.floor(logs * r()), ok: Math.ceil(logs / 2), hard: r() < 0.3 ? 1 : 0 },
        last_at: new Date(today.getTime() - r() * 9 * 86400e3).toISOString() });
    }
  }
  return {
    patient_id: patientId, game, strategy, transfer,
    readiness: { text_scale: 1.15, captions: false, reading_support: seed % 3 === 0, motor_factor: 1.2, motor_median_ms: 720,
      heard_voice: true, reads_comfortably: seed % 3 !== 0, familiar: { bus: "often", shop: "often", clinic: "sometimes" } },
    readiness_at: new Date(today.getTime() - 20 * 86400e3).toISOString(),
    hints: Math.floor(r() * 6), break_offers: Math.floor(r() * 3),
  };
}

/** Synthetic consent history: care and research granted at enrolment. */
export function mockConsents(patientId: string, today = new Date()): Consent[] {
  const at = new Date(today.getTime() - 20 * 86400000).toISOString();
  const seed = parseInt(patientId.slice(-4), 10) || 1;
  const rows: Consent[] = [
    { purpose: "care", granted: true, version: "SCARF-ICF-v1", recorded_by: null, recorded_at: at },
    { purpose: "research", granted: true, version: "SCARF-ICF-v1", recorded_by: null, recorded_at: at },
  ];
  if (seed % 2) rows.unshift({ purpose: "model_training", granted: false, version: "SCARF-ICF-v1", recorded_by: null, recorded_at: at });
  return rows;
}

/** A plausible timeline for one demo patient (newest first). */
export function mockActivity(patientId: string, days = 30, today = new Date()): ActivityItem[] {
  const seed = parseInt(patientId.slice(-4), 10) || 1;
  const r = rng(seed * 17);
  const out: ActivityItem[] = [];
  const at = (dayAgo: number, h: number, m: number) => {
    const d = new Date(today.getTime() - dayAgo * 86400e3);
    d.setHours(h, m, 0, 0);
    return d.toISOString();
  };
  for (let k = 0; k < days; k++) {
    if (r() < 0.25) continue;
    const h = 9 + Math.floor(r() * 9);
    const minutes = Math.round(20 + r() * 25);
    out.push({ at: at(k, h, 0), kind: "session", module_id: null, detail: { minutes, games: Math.round(minutes / 7), complete: minutes >= 30 } });
    for (let g = 0; g < 3; g++) {
      const mod = MODS[Math.floor(r() * MODS.length)];
      const lv = 2 + Math.floor(r() * 6);
      const dec = r() < 0.4 ? "up" : r() < 0.8 ? "stay" : "down";
      out.push({ at: at(k, h, 6 + g * 8), kind: "block", module_id: mod,
        detail: { accuracy: Math.round((0.6 + r() * 0.35) * 100) / 100, level_start: lv, level_end: dec === "up" ? lv + 1 : dec === "down" ? lv - 1 : lv, decision: { decision: dec } } });
      if (r() < 0.25) out.push({ at: at(k, h, 9 + g * 8), kind: "strategy_response", module_id: mod, detail: { answer: ["chunking", "say_it", "look_first", "slow_down"][Math.floor(r() * 4)] } });
    }
    if (r() < 0.3) out.push({ at: at(k, 20, 15), kind: "transfer_log", module_id: MODS[Math.floor(r() * MODS.length)], detail: { rating: ["yes", "a_little", "no"][Math.floor(r() * 3)] } });
  }
  out.push({ at: at(3, 11, 40), kind: "alert", module_id: null, detail: { alert: "not_well", context: "rest screen", acknowledged_at: at(3, 12, 5) } });
  out.push({ at: at(Math.min(days - 1, 20), 10, 0), kind: "consent", module_id: null, detail: { purpose: "research", granted: true, version: "SCARF-ICF-v1", method: "portal", given_by: "participant" } });
  out.push({ at: at(Math.min(days - 1, 20), 10, 20), kind: "legal", module_id: null, detail: { document: "patient_notice", version: "2026-12", choices: { research: true, product_improvement: false, model_training: false } } });
  out.push({ at: at(6, 15, 0), kind: "override", module_id: MODS[0], detail: { level: 3, locked: true, reason: "Found level 5 stressful" } });
  out.push({ at: at(6, 15, 0), kind: "staff_action", module_id: null, detail: { action: "override:" + MODS[0], by: "Priya R. (OT)", role: "clinician" } });
  out.push({ at: at(Math.min(days - 1, 20), 10, 5), kind: "staff_action", module_id: null, detail: { action: "consent_granted:research", by: "Priya R. (OT)", role: "clinician" } });
  return out.sort((a, b) => b.at.localeCompare(a.at));
}
