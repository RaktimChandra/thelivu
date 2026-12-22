// API client. In demo mode it serves synthetic data so the portal can be shown
// without a backend; otherwise it calls the Thelivu API (contracts/openapi.yaml).
import { mockActivity, mockAlerts, mockConsents, mockOutcomes, mockPatients, mockProgress } from "./mock";
import type {
  ActivityItem, Alert, AuditEntry, Clinic, ClinicIn, Erased, LegalAcceptance, LegalDocument, LegalKind, LegalTemplate, Consent, ConsentIn, NewPatient, Outcomes, Override, PatientPatch, PatientSummary, Progress,
  BulkResult, BulkRow, CareTeam, ClinicSettings, PerfRule, PerfRuleState, RosterCounts, Session, Staff, StaffIn,
} from "./types";

export const API = (import.meta.env.VITE_API_BASE as string | undefined) ?? "http://localhost:8080";
const KEY = "thelivu.portal.session";

/** Fired when the server ends the session (expired, revoked, account disabled). */
export const SIGNED_OUT_EVENT = "thelivu:signed-out";
/** Fired when an admin must set up two-factor sign-in before anything else. */
export const TWO_FACTOR_EVENT = "thelivu:two-factor-required";
/** Fired when the owner has published agreements this user or clinic has not accepted. */
export const AGREEMENTS_EVENT = "thelivu:agreements-required";

export class ApiError extends Error {
  /** The whole problem body, for answers that carry more (duplicate matches, row problems). */
  public body: Record<string, unknown> = {};
  constructor(public status: number, message: string, public code = "") {
    super(asSentence(message));
  }
}

/** The server words its problems in lower case ("password must be 12 to 128
 *  characters"); on screen they read as sentences. */
export function asSentence(m: string): string {
  const t = m.trim();
  if (!t) return t;
  const first = t.charAt(0).toUpperCase() + t.slice(1);
  return /[.!?]$/.test(first) ? first : first + ".";
}

export function loadSession(): Session | null {
  try {
    const raw = sessionStorage.getItem(KEY);
    return raw ? (JSON.parse(raw) as Session) : null;
  } catch {
    return null;
  }
}

export function saveSession(s: Session | null) {
  try {
    if (s) sessionStorage.setItem(KEY, JSON.stringify(s));
    else sessionStorage.removeItem(KEY);
  } catch {
    /* storage unavailable: session lives in memory only */
  }
}

export async function call<T>(s: Session, method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(API + path, {
    method,
    headers: { "Content-Type": "application/json", Authorization: `Bearer ${s.token}` },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    let detail = res.statusText;
    let code = "";
    let problem: Record<string, unknown> = {};
    try {
      const p = await res.json();
      problem = p ?? {};
      detail = p.detail || p.title || detail;
      code = p.code || "";
    } catch { /* not JSON */ }
    if (res.status === 401) window.dispatchEvent(new Event(SIGNED_OUT_EVENT));
    if (code === "two_factor_required") window.dispatchEvent(new Event(TWO_FACTOR_EVENT));
    if (code === "agreements_required") window.dispatchEvent(new Event(AGREEMENTS_EVENT));
    const err = new ApiError(res.status, detail, code);
    err.body = problem;
    throw err;
  }
  const text = await res.text(); // 201/204 replies may have no body
  return (text ? JSON.parse(text) : undefined) as T;
}

/** Sign in. Throws ApiError with code "otp_required" when the account uses two-factor and no code was given. */
export async function login(email: string, password: string, otp = ""): Promise<Session> {
  const res = await fetch(API + "/v1/auth/staff/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(otp ? { email, password, otp } : { email, password }),
  });
  if (!res.ok) {
    let code = "";
    try { code = (await res.json()).code || ""; } catch { /* not JSON */ }
    if (code === "otp_required") throw new ApiError(401, "Enter the 6-digit code from your authenticator app.", code);
    if (res.status === 429) throw new ApiError(429, "Too many attempts. Please wait a minute and try again.");
    throw new ApiError(res.status, otp ? "Sign-in failed. Check the password and the code (codes change every 30 seconds)." : "Sign-in failed. Check your email and password.");
  }
  const j = await res.json();
  return { token: j.access_token, userId: tokenSubject(j.access_token), role: j.role, name: j.name, clinicId: j.clinic_id, demo: false,
    needsTwoFactor: !!j.two_factor_required, email: email.trim().toLowerCase(), clinicName: j.clinic_name || undefined };
}

/** The signed-in user's id, read from the token body (the server verifies it; this is display only). */
function tokenSubject(token: string): string | undefined {
  try {
    const body = token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
    return JSON.parse(atob(body)).sub;
  } catch {
    return undefined;
  }
}

/** Demo as a clinic admin so every clinic screen can be shown; data is synthetic. */
export function demoSession(role: Session["role"] = "clinic_admin"): Session {
  // Owner-side accounts belong to no clinic, as on the server.
  const own = !role.startsWith("platform");
  return { token: "demo", userId: "demo-me", role, name: "Dr. Demo (synthetic data)", clinicId: own ? "demo" : "", demo: true,
    clinicName: own ? "SRM MCH&RC Psychiatry (demo)" : undefined };
}

// Demo mode keeps changes in memory for the visit, so enrolment, staff and clinic
// screens behave as they would against the server.
let demoPatientRows: PatientSummary[] | null = null;
export const demoRows = () => (demoPatientRows ??= [...mockPatients(), ...mockPatients(new Date(), 1)]);
let demoAlertRows: Alert[] | null = null;
let demoStaffRows: Staff[] | null = null;
const demoClinicSettings: ClinicSettings = { clinic_id: "demo", missed_days: null, default_missed_days: 3 };
export const DEFAULT_PERF_RULE: PerfRule = { enabled: false, metric: "either", recent_days: 7, baseline_days: 28, min_trials: 40, drop_pct: 20, level_drop: 1, min_modules: 1 };
let demoAssignedOnly = false;
let demoRequire2fa = false;
const demoCare = new Map<string, string[]>();
const DEMO_CLINICIANS = [{ id: "00000000-0000-4000-8000-0000000000c1", name: "Dr. Priya Raman" }, { id: "00000000-0000-4000-8000-0000000000c2", name: "Arun Kumar (psychologist)" }];
let demoPerf: PerfRuleState = { clinic_id: "demo", saved: false, rule: { ...DEFAULT_PERF_RULE }, default: { ...DEFAULT_PERF_RULE } };

export interface AuditFilter { q?: string; from?: string; to?: string; format?: "csv" }
function auditQuery(f: AuditFilter, before?: string): string {
  const p = new URLSearchParams();
  if (before) p.set("before", before);
  if (f.q?.trim()) p.set("q", f.q.trim());
  if (f.from) p.set("from", f.from);
  if (f.to) p.set("to", f.to);
  if (f.format) p.set("format", f.format);
  const q = p.toString();
  return q ? `?${q}` : "";
}
let demoClinicRows: Clinic[] | null = null;
let demoTwoFactor = false;

// Demo legal documents: the shipped templates as drafts, plus the staff terms published.
// Loaded only in demo mode, as a separate chunk.
const TEMPLATE_FILES = import.meta.glob("../legal/*.md", { query: "?raw", import: "default" }) as Record<string, () => Promise<string>>;
let TEMPLATES: LegalTemplate[] = [];
let demoDocs: LegalDocument[] | null = null;
async function loadDemoLegal(): Promise<LegalDocument[]> {
  if (demoDocs) return demoDocs;
  const files = await Promise.all(Object.entries(TEMPLATE_FILES).map(async ([path, load]) => [path, await load()] as const));
  TEMPLATES = files.map(([path, body]) => {
    const [kind, language] = path.split("/").pop()!.replace(".md", "").split(".") as [LegalKind, "en" | "ta" | "hi"];
    return { kind, language, title: body.split("\n")[0].replace(/^# /, ""), body };
  }).sort((a, b) => (a.kind + a.language).localeCompare(b.kind + b.language));
  return (demoDocs ??= TEMPLATES.map((t, i) => ({
    id: `demo-doc-${i}`, kind: t.kind, language: t.language, version: "2026-12", title: t.title, body: t.body,
    status: "draft" as const, created_at: "2026-12-10T08:00:00Z", updated_at: "2026-12-10T08:00:00Z", published_at: null,
  })));
}
const demoAcceptances: LegalAcceptance[] = [];
const demoId = () => crypto.randomUUID();

const demoOverrides = new Map<string, Override>();
const demoConsents = new Map<string, Consent[]>();

/** Patients loaded at once; past this the roster searches on the server. */
export const ROSTER_PAGE = 2000;

export const api = {
  patients: async (s: Session): Promise<PatientSummary[]> => (await api.roster(s)).patients,
  /** One page of the roster (search by name or Thelivu ID) and how many patients match in all. */
  roster: async (s: Session, q = "", limit = ROSTER_PAGE): Promise<{ patients: PatientSummary[]; total: number; counts?: RosterCounts }> => {
    if (s.demo) {
      const owner = s.role === "platform_admin" || s.role === "platform_support";
      const { demoOwnerNames, demoPseudonym } = await import("./launch");
      const masked = (r: PatientSummary): PatientSummary => owner && !demoOwnerNames
        ? { ...r, thelivu_id: demoPseudonym(r.id), display_name: "Patient " + demoPseudonym(r.id) } : { ...r };
      const all = demoRows().map(masked).filter((r) => (owner || r.clinic_id === "demo")
        && (r.display_name + r.thelivu_id.replaceAll("-", "")).toLowerCase().includes(q.toLowerCase().replaceAll("-", "")));
      return { patients: all.slice(0, limit).map((r) => ({ ...r })), total: all.length };
    }
    return call(s, "GET", `/v1/patients?limit=${limit}&q=${encodeURIComponent(q)}`);
  },
  activity: async (s: Session, id: string, days = 30): Promise<ActivityItem[]> =>
    s.demo ? mockActivity(id, days) : (await call<{ items: ActivityItem[] }>(s, "GET", `/v1/patients/${id}/activity?days=${days}`)).items,
  erase: async (s: Session, id: string, mode: "identifiers" | "all", reason: string): Promise<Erased> => {
    if (s.demo) {
      const p = demoRows().find((r) => r.id === id);
      if (!p || p.status !== "withdrawn") throw new ApiError(409, "Record the patient as withdrawn first; erasure is only for withdrawn patients.");
      Object.assign(p, { display_name: "Erased participant", status: "erased", trials_today: 0, days_active_7: 0, last_active: null, open_alerts: 0 });
      return { mode, erased_at: new Date().toISOString(), trials_deleted: mode === "all" ? 1240 : 0, events_deleted: mode === "all" ? 310 : 0,
        sessions_deleted: mode === "all" ? 24 : 0, alerts_deleted: 0, overrides_deleted: 0 };
    }
    return call<Erased>(s, "POST", `/v1/patients/${id}/erase`, { mode, reason });
  },
  progress: async (s: Session, id: string, days = 30): Promise<Progress> =>
    s.demo ? mockProgress(id, days) : call<Progress>(s, "GET", `/v1/patients/${id}/progress?days=${days}`),
  outcomes: async (s: Session, id: string): Promise<Outcomes> =>
    s.demo ? mockOutcomes(id) : call<Outcomes>(s, "GET", `/v1/patients/${id}/outcomes`),
  alerts: async (s: Session): Promise<Alert[]> => (await api.alertPage(s)).alerts,
  /** Open alerts, 100 a page, newest first; `before` is the last id of the previous page (GAP G-078). */
  alertPage: async (s: Session, before = 0): Promise<{ alerts: Alert[]; open_total: number }> => {
    if (s.demo) {
      const all = (demoAlertRows ??= mockAlerts());
      const rows = all.filter((a) => !before || a.id < before).slice(0, 100);
      return { alerts: rows, open_total: all.length };
    }
    const r = await call<{ alerts: Alert[] | null; open_total?: number }>(s, "GET", `/v1/alerts${before ? `?before=${before}` : ""}`);
    return { alerts: r.alerts ?? [], open_total: r.open_total ?? (r.alerts ?? []).length };
  },
  ackAlert: async (s: Session, id: number, note: string): Promise<void> => {
    if (s.demo) {
      demoAlertRows = (demoAlertRows ?? mockAlerts()).filter((a) => a.id !== id);
      return;
    }
    return call<void>(s, "POST", `/v1/alerts/${id}/acknowledge`, { note });
  },
  enrol: async (s: Session, p: NewPatient): Promise<{ id: string; thelivu_id: string }> => {
    if (s.demo) {
      const norm = (x: string) => x.toLowerCase().replace(/[\s.]/g, "");
      const same = demoRows().filter((r) => r.clinic_id === "demo" && norm(r.display_name) === norm(p.display_name));
      if (same.length && !p.confirm_duplicate) {
        const e = new ApiError(409, "a patient with the same name and birth year is already enrolled", "possible_duplicate");
        e.body = { matches: same.map((r) => ({ thelivu_id: r.thelivu_id, display_name: r.display_name, status: r.status, enrolled_at: r.enrolled_at })) };
        throw e;
      }
      const [, m, d] = p.date_of_birth.split("-");
      const tid = `${p.display_name.replace(/[^A-Za-z]/g, "").slice(0, 3).toUpperCase().padEnd(3, "X")}-${d}${m}-${Math.random().toString(36).slice(2, 4).toUpperCase()}`;
      const row: PatientSummary = { id: demoId(), thelivu_id: tid, display_name: p.display_name, language: p.language, status: "active",
        study_arm: p.study_arm, last_active: null, days_active_7: 0, trials_today: 0, signed_in_today: false, open_alerts: 0,
        clinic_id: "demo", clinic_name: "SRM MCH&RC Psychiatry (demo)", enrolled_at: new Date().toISOString() };
      demoRows().unshift(row);
      return { id: row.id, thelivu_id: tid };
    }
    return call(s, "POST", "/v1/patients", p);
  },
  /** Up to 200 adults from a spreadsheet; each gets a random PIN, returned once (GAP G-085). */
  bulkEnrol: async (s: Session, rows: BulkRow[], confirm = false): Promise<BulkResult[]> => {
    if (s.demo) {
      const out: BulkResult[] = [];
      for (const [i, r] of rows.entries()) {
        const pin = String(10000 + Math.floor(Math.random() * 90000));
        const res = await api.enrol(s, { ...r, sex: (r.sex || "undisclosed") as NewPatient["sex"], language: (r.language || "ta") as NewPatient["language"],
          study_arm: (r.study_arm || "none") as NewPatient["study_arm"], pin, confirm_duplicate: true });
        out.push({ row: i + 1, id: res.id, thelivu_id: res.thelivu_id, display_name: r.display_name, pin });
      }
      return out;
    }
    return (await call<{ enrolled: BulkResult[] }>(s, "POST", "/v1/patients/bulk", { patients: rows, confirm_duplicates: confirm })).enrolled;
  },
  /** The owner moves a patient, with their records, to another clinic (GAP G-086). */
  movePatient: async (s: Session, id: string, clinicId: string, reason: string): Promise<void> => {
    if (s.demo) {
      const r = demoRows().find((x) => x.id === id);
      if (r) { r.clinic_id = clinicId; }
      return;
    }
    return call<void>(s, "POST", `/v1/patients/${id}/move`, { clinic_id: clinicId, reason });
  },
  patchPatient: async (s: Session, id: string, p: PatientPatch): Promise<void> => {
    if (s.demo) {
      const row = demoRows().find((r) => r.id === id);
      if (row?.status === "erased") throw new ApiError(409, "This patient's data was erased and cannot be changed.");
      if (row && p.status) row.status = p.status;
      if (row && p.language) row.language = p.language;
      return;
    }
    return call<void>(s, "PATCH", `/v1/patients/${id}`, p);
  },
  signOutDevices: async (s: Session, id: string): Promise<void> =>
    s.demo ? undefined : call<void>(s, "POST", `/v1/patients/${id}/sign-out-devices`),
  staff: async (s: Session): Promise<Staff[]> => {
    if (s.demo) {
      return (demoStaffRows ??= [
        { id: "demo-me", clinic_id: "demo", email: "demo.admin@clinic.example", name: "Dr. Demo", role: "clinic_admin", disabled: false, two_factor: true, created_at: "2026-11-02T09:00:00Z", last_sign_in_at: new Date().toISOString() },
        { id: demoId(), clinic_id: "demo", email: "priya.r@clinic.example", name: "Priya R. (OT)", role: "clinician", disabled: false, two_factor: false, created_at: "2026-11-03T09:00:00Z", last_sign_in_at: new Date(Date.now() - 2 * 864e5).toISOString() },
        { id: demoId(), clinic_id: "demo", email: "arun.k@clinic.example", name: "Arun K. (psychologist)", role: "clinician", disabled: false, two_factor: false, created_at: "2026-08-05T09:00:00Z", last_sign_in_at: new Date(Date.now() - 104 * 864e5).toISOString() },
      ]);
    }
    return (await call<{ staff: Staff[] }>(s, "GET", "/v1/staff")).staff;
  },
  addStaff: async (s: Session, p: StaffIn): Promise<void> => {
    if (s.demo) {
      const rows = await api.staff(s);
      if (rows.some((r) => r.email === p.email.toLowerCase())) throw new ApiError(409, "That email already has an account.");
      rows.push({ id: demoId(), clinic_id: p.clinic_id ?? "demo", email: p.email.toLowerCase(), name: p.name, role: p.role, disabled: false, two_factor: false,
        created_at: new Date().toISOString(), last_sign_in_at: null, invite_pending: !!p.invite });
      return;
    }
    await call(s, "POST", "/v1/staff", p);
  },
  /** Email a colleague a link to set their password (a fresh invitation if they never set one). */
  sendStaffLink: async (s: Session, id: string): Promise<"invite" | "password_reset"> => {
    if (s.demo) return (await api.staff(s)).find((r) => r.id === id)?.invite_pending ? "invite" : "password_reset";
    return (await call<{ kind: "invite" | "password_reset" }>(s, "POST", `/v1/staff/${id}/send-link`)).kind;
  },
  disableStaff: async (s: Session, id: string): Promise<void> => {
    if (s.demo) {
      const row = (await api.staff(s)).find((r) => r.id === id);
      if (row) row.disabled = true;
      return;
    }
    return call<void>(s, "POST", `/v1/staff/${id}/disable`);
  },
  changePassword: async (s: Session, current: string, next: string): Promise<string> => {
    if (s.demo) return s.token;
    return (await call<{ access_token: string }>(s, "POST", "/v1/auth/staff/password", { current_password: current, new_password: next })).access_token;
  },
  clinics: async (s: Session): Promise<Clinic[]> => {
    if (s.demo) {
      return (demoClinicRows ??= [
        { id: "demo", name: "SRM MCH&RC Psychiatry (demo)", city: "Kattankulathur", plan: "research", status: "active", patients: 12, staff: 3, created_at: "2026-11-01T09:00:00Z" },
        { id: "demo-2", name: "SCARF Chennai (demo)", city: "Chennai", plan: "research", status: "active", patients: 8, staff: 2, created_at: "2026-11-10T09:00:00Z" },
      ]);
    }
    return (await call<{ clinics: Clinic[] }>(s, "GET", "/v1/clinics")).clinics;
  },
  addClinic: async (s: Session, c: ClinicIn): Promise<void> => {
    if (s.demo) {
      (await api.clinics(s)).push({ ...c, id: demoId(), status: "active", patients: 0, staff: 0, created_at: new Date().toISOString() });
      return;
    }
    await call(s, "POST", "/v1/clinics", c);
  },
  setClinicStatus: async (s: Session, id: string, status: Clinic["status"]): Promise<void> => {
    if (s.demo) {
      const row = (await api.clinics(s)).find((c) => c.id === id);
      if (row) row.status = status;
      return;
    }
    return call<void>(s, "PUT", `/v1/clinics/${id}/status`, { status });
  },
  consents: async (s: Session, id: string): Promise<Consent[]> =>
    s.demo ? demoConsents.get(id) ?? mockConsents(id) : (await call<{ consents: Consent[] }>(s, "GET", `/v1/patients/${id}/consents`)).consents,
  recordConsent: async (s: Session, id: string, c: ConsentIn): Promise<void> => {
    if (s.demo) {
      const row: Consent = { ...c, method: "portal", recorded_by: null, recorded_at: new Date().toISOString() };
      demoConsents.set(id, [row, ...(demoConsents.get(id) ?? mockConsents(id))]);
      return;
    }
    return call<void>(s, "POST", `/v1/patients/${id}/consents`, c);
  },
  twoFactorStatus: async (s: Session): Promise<{ enabled: boolean; required: boolean; this_session: boolean }> =>
    s.demo ? { enabled: demoTwoFactor, required: false, this_session: demoTwoFactor } : call(s, "GET", "/v1/auth/staff/2fa"),
  twoFactorSetup: async (s: Session): Promise<{ secret: string; otpauth_uri: string }> =>
    s.demo ? { secret: "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP", otpauth_uri: "otpauth://totp/Thelivu:demo?secret=JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP&issuer=Thelivu" }
      : call(s, "POST", "/v1/auth/staff/2fa/setup"),
  twoFactorConfirm: async (s: Session, code: string): Promise<string> => {
    if (s.demo) {
      if (!/^\d{6}$/.test(code)) throw new ApiError(422, "Enter the 6-digit code your app shows now.");
      demoTwoFactor = true;
      return s.token;
    }
    return (await call<{ access_token: string }>(s, "POST", "/v1/auth/staff/2fa/confirm", { code })).access_token;
  },
  resetTwoFactor: async (s: Session, id: string): Promise<void> => {
    if (s.demo) {
      const row = (await api.staff(s)).find((r) => r.id === id);
      if (row) row.two_factor = false;
      return;
    }
    return call<void>(s, "POST", `/v1/staff/${id}/reset-2fa`);
  },
  exportPatient: async (s: Session, id: string): Promise<unknown> => {
    if (s.demo) {
      const p = demoRows().find((r) => r.id === id);
      return { exported_at: new Date().toISOString(), note: "Demo export: synthetic data", patient: p, consents: demoConsents.get(id) ?? mockConsents(id),
        progress: mockProgress(id, 90), outcomes: mockOutcomes(id) };
    }
    return call(s, "GET", `/v1/patients/${id}/export`);
  },
  audit: async (s: Session, before?: string, f: AuditFilter = {}): Promise<AuditEntry[]> => {
    if (s.demo) {
      const now = Date.now();
      const acts: [string, string][] = [["read", "patient_outcomes"], ["override:d2_sort_deliveries", "patient"], ["consent_granted:research", "patient"], ["list", "patients"], ["create", "patient"], ["acknowledge", "alert"]];
      const all = acts.flatMap((a, i) => [0, 1, 2].map((k) => ({ at: new Date(now - (i * 3 + k) * 3.7e6).toISOString(), actor_id: "demo",
        actor_name: k === 1 ? "Priya R. (OT)" : "Dr. Demo", actor_role: k === 1 ? "clinician" : "clinic_admin", action: a[0], entity: a[1], entity_id: "demo" })));
      const q = (f.q ?? "").toLowerCase();
      return before ? [] : all.filter((e) => !q || [e.actor_name, e.action, e.entity, e.entity_id].some((x) => x.toLowerCase().includes(q)));
    }
    return (await call<{ entries: AuditEntry[] }>(s, "GET", `/v1/audit${auditQuery(f, before)}`)).entries;
  },
  /** The filtered audit trail as a CSV file (up to 10,000 entries; the download is audited). */
  auditCsv: async (s: Session, f: AuditFilter): Promise<Blob> => {
    if (s.demo) {
      const rows = await api.audit(s, undefined, f);
      return new Blob(["When (UTC),Who,Role,Action,Record type,Record ID\n" + rows.map((e) => [e.at, e.actor_name ?? e.actor_id, e.actor_role, e.action, e.entity, e.entity_id].join(",")).join("\n") + "\n"], { type: "text/csv" });
    }
    const res = await fetch(`${API}/v1/audit${auditQuery({ ...f, format: "csv" })}`, { headers: { Authorization: `Bearer ${s.token}` } });
    if (!res.ok) throw new ApiError(res.status, res.statusText);
    return res.blob();
  },
  /** After how many days without training a clinic's patient raises an alert (null: the service's default; 0: off). */
  clinicSettings: async (s: Session): Promise<ClinicSettings> =>
    s.demo ? { ...demoClinicSettings } : call<ClinicSettings>(s, "GET", "/v1/clinic/settings"),
  setMissedDays: async (s: Session, days: number | null): Promise<void> => {
    if (s.demo) { demoClinicSettings.missed_days = days; return; }
    return call<void>(s, "PUT", "/v1/clinic/settings", { missed_days: days });
  },
  /** Whether clinicians see only the patients assigned to them (GAP G-075). */
  clinicAccess: async (s: Session): Promise<boolean> => (await api.clinicSecurity(s)).assigned_only,
  setClinicAccess: async (s: Session, on: boolean): Promise<void> => api.setClinicSecurity(s, { assigned_only: on }),
  /** Need-to-know access and two-factor for all staff (GAP G-075, G-107). */
  clinicSecurity: async (s: Session): Promise<{ assigned_only: boolean; require_2fa: boolean; require_2fa_service_wide?: boolean }> =>
    s.demo ? { assigned_only: demoAssignedOnly, require_2fa: demoRequire2fa } : call(s, "GET", "/v1/clinic/access"),
  setClinicSecurity: async (s: Session, v: { assigned_only?: boolean; require_2fa?: boolean }): Promise<void> => {
    if (s.demo) {
      if (v.assigned_only !== undefined) demoAssignedOnly = v.assigned_only;
      if (v.require_2fa !== undefined) demoRequire2fa = v.require_2fa;
      return;
    }
    return call<void>(s, "PUT", "/v1/clinic/access", v);
  },
  careTeam: async (s: Session, patientId: string): Promise<CareTeam> => {
    if (!s.demo) return call<CareTeam>(s, "GET", `/v1/patients/${patientId}/assignments`);
    const on = demoCare.get(patientId) ?? [];
    return { assigned_only: demoAssignedOnly, clinicians: DEMO_CLINICIANS.map((c) => ({ ...c, assigned: on.includes(c.id) })) };
  },
  setCareTeam: async (s: Session, patientId: string, staffIds: string[]): Promise<void> => {
    if (s.demo) { demoCare.set(patientId, [...staffIds]); return; }
    return call<void>(s, "PUT", `/v1/patients/${patientId}/assignments`, { staff_ids: staffIds });
  },
  /** The clinic's performance-drop alert rule (GAP G-062): off until the study team defines it. */
  perfRule: async (s: Session): Promise<PerfRuleState> =>
    s.demo ? structuredClone(demoPerf) : call<PerfRuleState>(s, "GET", "/v1/clinic/performance-rule"),
  setPerfRule: async (s: Session, rule: PerfRule): Promise<void> => {
    if (s.demo) { demoPerf = { ...demoPerf, saved: true, rule: { ...rule } }; return; }
    return call<void>(s, "PUT", "/v1/clinic/performance-rule", rule);
  },
  legalTemplates: async (s: Session): Promise<LegalTemplate[]> =>
    s.demo ? (await loadDemoLegal(), TEMPLATES) : (await call<{ templates: LegalTemplate[] }>(s, "GET", "/v1/legal/templates")).templates,
  legalDocuments: async (s: Session): Promise<LegalDocument[]> =>
    s.demo ? (await loadDemoLegal()).map(({ body: _b, ...d }) => ({ ...d })) : (await call<{ documents: LegalDocument[] }>(s, "GET", "/v1/legal/documents")).documents,
  legalDocument: async (s: Session, id: string): Promise<{ document: LegalDocument; placeholders: string[] }> => {
    if (s.demo) {
      const d = (await loadDemoLegal()).find((x) => x.id === id);
      if (!d) throw new ApiError(404, "Not found");
      const ph = [...new Set((d.body ?? "").match(/\{\{[A-Z_]+\}\}/g) ?? [])].filter((x) => !["{{VERSION}}", "{{DATE}}", "{{CLINIC_NAME}}"].includes(x));
      return { document: { ...d }, placeholders: ph };
    }
    return call(s, "GET", `/v1/legal/documents/${id}`);
  },
  createLegal: async (s: Session, d: { kind: LegalKind; language: string; version: string; title: string; body: string }): Promise<string> => {
    if (s.demo) {
      if ((await loadDemoLegal()).some((x) => x.kind === d.kind && x.language === d.language && x.version === d.version)) throw new ApiError(409, "That version already exists.");
      const id = demoId();
      (await loadDemoLegal()).unshift({ ...d, id, language: d.language as "en", status: "draft", created_at: new Date().toISOString(), updated_at: new Date().toISOString(), published_at: null });
      return id;
    }
    return (await call<{ id: string }>(s, "POST", "/v1/legal/documents", d)).id;
  },
  updateLegal: async (s: Session, id: string, d: { version: string; title: string; body: string }): Promise<void> => {
    if (s.demo) {
      const x = (await loadDemoLegal()).find((y) => y.id === id);
      if (x) Object.assign(x, d, { updated_at: new Date().toISOString() });
      return;
    }
    return call<void>(s, "PUT", `/v1/legal/documents/${id}`, d);
  },
  publishLegal: async (s: Session, id: string): Promise<void> => {
    if (s.demo) {
      const x = (await loadDemoLegal()).find((y) => y.id === id)!;
      const left = (await api.legalDocument(s, id)).placeholders;
      if (left.length) throw new ApiError(422, `Fill in first: ${left.join(", ")}`);
      (await loadDemoLegal()).forEach((y) => { if (y.kind === x.kind && y.language === x.language && y.status === "published") y.status = "retired"; });
      x.status = "published";
      x.published_at = new Date().toISOString();
      x.body = (x.body ?? "").replaceAll("{{VERSION}}", x.version).replaceAll("{{DATE}}", new Date().toLocaleDateString("en-IN", { dateStyle: "long" }));
      return;
    }
    return call<void>(s, "POST", `/v1/legal/documents/${id}/publish`);
  },
  legalPending: async (s: Session): Promise<LegalDocument[]> => {
    if (!s.demo) return (await call<{ pending: LegalDocument[] }>(s, "GET", "/v1/legal/pending")).pending;
    if (s.role.startsWith("platform_")) return [];
    // Demo: documents the demo owner published in this browser tab, not yet accepted.
    return (await loadDemoLegal()).filter((d) => d.status === "published" && d.language === "en" && ["staff_terms", "clinic_agreement", "data_processing_agreement"].includes(d.kind)
      && !demoAcceptances.some((a) => a.kind === d.kind && a.version === d.version))
      .map((d) => ({ ...d, party: d.kind === "staff_terms" ? "staff" as const : "clinic" as const, can_sign: d.kind === "staff_terms" || s.role === "clinic_admin" }));
  },
  acceptLegal: async (s: Session, id: string): Promise<void> => {
    if (!s.demo) return call<void>(s, "POST", "/v1/legal/accept", { document_id: id });
    const d = (await loadDemoLegal()).find((x) => x.id === id);
    if (d) demoAcceptances.unshift({ kind: d.kind, version: d.version, language: d.language, party: d.kind === "staff_terms" ? "staff" : "clinic",
      party_name: d.kind === "staff_terms" ? s.name : "Demo Clinic", clinic_name: "Demo Clinic", accepted_by_name: s.name, accepted_at: new Date().toISOString(), choices: {} });
  },
  legalAcceptances: async (s: Session): Promise<LegalAcceptance[]> =>
    s.demo ? demoAcceptances : (await call<{ acceptances: LegalAcceptance[] }>(s, "GET", "/v1/legal/acceptances")).acceptances,
  putOverride: async (s: Session, id: string, module: string, o: Override): Promise<void> => {
    if (s.demo) {
      demoOverrides.set(`${id}/${module}`, o);
      return;
    }
    return call<void>(s, "PUT", `/v1/patients/${id}/modules/${module}/override`, o);
  },
};
