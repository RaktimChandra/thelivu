// API client. In demo mode it serves synthetic data so the portal can be shown
// without a backend; otherwise it calls the Thelivu API (contracts/openapi.yaml).
import { mockAlerts, mockConsents, mockOutcomes, mockPatients, mockProgress } from "./mock";
import type {
  Alert, AuditEntry, Clinic, ClinicIn, Consent, ConsentIn, NewPatient, Outcomes, Override, PatientPatch, PatientSummary, Progress,
  Session, Staff, StaffIn,
} from "./types";

const API = (import.meta.env.VITE_API_BASE as string | undefined) ?? "http://localhost:8080";
const KEY = "thelivu.portal.session";

/** Fired when the server ends the session (expired, revoked, account disabled). */
export const SIGNED_OUT_EVENT = "thelivu:signed-out";
/** Fired when an admin must set up two-factor sign-in before anything else. */
export const TWO_FACTOR_EVENT = "thelivu:two-factor-required";

export class ApiError extends Error {
  constructor(public status: number, message: string, public code = "") {
    super(message);
  }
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

async function call<T>(s: Session, method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(API + path, {
    method,
    headers: { "Content-Type": "application/json", Authorization: `Bearer ${s.token}` },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    let detail = res.statusText;
    let code = "";
    try {
      const p = await res.json();
      detail = p.detail || p.title || detail;
      code = p.code || "";
    } catch { /* not JSON */ }
    if (res.status === 401) window.dispatchEvent(new Event(SIGNED_OUT_EVENT));
    if (code === "two_factor_required") window.dispatchEvent(new Event(TWO_FACTOR_EVENT));
    throw new ApiError(res.status, detail, code);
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
    needsTwoFactor: !!j.two_factor_required };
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
  return { token: "demo", userId: "demo-me", role, name: "Dr. Demo (synthetic data)", clinicId: "demo", demo: true };
}

// Demo mode keeps changes in memory for the visit, so enrolment, staff and clinic
// screens behave as they would against the server.
let demoPatientRows: PatientSummary[] | null = null;
const demoRows = () => (demoPatientRows ??= mockPatients());
let demoAlertRows: Alert[] | null = null;
let demoStaffRows: Staff[] | null = null;
let demoClinicRows: Clinic[] | null = null;
let demoTwoFactor = false;
const demoId = () => crypto.randomUUID();

const demoOverrides = new Map<string, Override>();
const demoConsents = new Map<string, Consent[]>();

export const api = {
  patients: async (s: Session): Promise<PatientSummary[]> =>
    s.demo ? demoRows().map((r) => ({ ...r })) : (await call<{ patients: PatientSummary[] }>(s, "GET", "/v1/patients")).patients,
  progress: async (s: Session, id: string, days = 30): Promise<Progress> =>
    s.demo ? mockProgress(id, days) : call<Progress>(s, "GET", `/v1/patients/${id}/progress?days=${days}`),
  outcomes: async (s: Session, id: string): Promise<Outcomes> =>
    s.demo ? mockOutcomes(id) : call<Outcomes>(s, "GET", `/v1/patients/${id}/outcomes`),
  alerts: async (s: Session): Promise<Alert[]> =>
    s.demo ? (demoAlertRows ??= mockAlerts()) : (await call<{ alerts: Alert[] | null }>(s, "GET", "/v1/alerts")).alerts ?? [],
  ackAlert: async (s: Session, id: number, note: string): Promise<void> => {
    if (s.demo) {
      demoAlertRows = (demoAlertRows ?? mockAlerts()).filter((a) => a.id !== id);
      return;
    }
    return call<void>(s, "POST", `/v1/alerts/${id}/acknowledge`, { note });
  },
  enrol: async (s: Session, p: NewPatient): Promise<{ id: string; thelivu_id: string }> => {
    if (s.demo) {
      const [, m, d] = p.date_of_birth.split("-");
      const tid = `${p.display_name.replace(/[^A-Za-z]/g, "").slice(0, 3).toUpperCase().padEnd(3, "X")}-${d}${m}-${Math.random().toString(36).slice(2, 4).toUpperCase()}`;
      const row: PatientSummary = { id: demoId(), thelivu_id: tid, display_name: p.display_name, language: p.language, status: "active",
        study_arm: p.study_arm, last_active: null, days_active_7: 0, trials_today: 0, signed_in_today: false, open_alerts: 0 };
      demoRows().unshift(row);
      return { id: row.id, thelivu_id: tid };
    }
    return call(s, "POST", "/v1/patients", p);
  },
  patchPatient: async (s: Session, id: string, p: PatientPatch): Promise<void> => {
    if (s.demo) {
      const row = demoRows().find((r) => r.id === id);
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
        { id: "demo-me", clinic_id: "demo", email: "demo.admin@clinic.example", name: "Dr. Demo", role: "clinic_admin", disabled: false, two_factor: true, created_at: "2026-11-02T09:00:00Z" },
        { id: demoId(), clinic_id: "demo", email: "priya.r@clinic.example", name: "Priya R. (OT)", role: "clinician", disabled: false, two_factor: false, created_at: "2026-11-03T09:00:00Z" },
        { id: demoId(), clinic_id: "demo", email: "arun.k@clinic.example", name: "Arun K. (psychologist)", role: "clinician", disabled: false, two_factor: false, created_at: "2026-11-05T09:00:00Z" },
      ]);
    }
    return (await call<{ staff: Staff[] }>(s, "GET", "/v1/staff")).staff;
  },
  addStaff: async (s: Session, p: StaffIn): Promise<void> => {
    if (s.demo) {
      const rows = await api.staff(s);
      if (rows.some((r) => r.email === p.email.toLowerCase())) throw new ApiError(409, "That email already has an account.");
      rows.push({ id: demoId(), clinic_id: p.clinic_id ?? "demo", email: p.email.toLowerCase(), name: p.name, role: p.role, disabled: false, two_factor: false, created_at: new Date().toISOString() });
      return;
    }
    await call(s, "POST", "/v1/staff", p);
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
        { id: demoId(), name: "SCARF Chennai (demo)", city: "Chennai", plan: "research", status: "active", patients: 8, staff: 2, created_at: "2026-11-10T09:00:00Z" },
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
      const row: Consent = { ...c, recorded_by: null, recorded_at: new Date().toISOString() };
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
  audit: async (s: Session, before?: string): Promise<AuditEntry[]> => {
    if (s.demo) {
      const now = Date.now();
      const acts: [string, string][] = [["read", "patient_outcomes"], ["override:d2_sort_deliveries", "patient"], ["consent_granted:research", "patient"], ["list", "patients"], ["create", "patient"], ["acknowledge", "alert"]];
      return before ? [] : acts.flatMap((a, i) => [0, 1, 2].map((k) => ({ at: new Date(now - (i * 3 + k) * 3.7e6).toISOString(), actor_id: "demo",
        actor_name: k === 1 ? "Priya R. (OT)" : "Dr. Demo", actor_role: k === 1 ? "clinician" : "clinic_admin", action: a[0], entity: a[1], entity_id: "demo" })));
    }
    const q = before ? `?before=${encodeURIComponent(before)}` : "";
    return (await call<{ entries: AuditEntry[] }>(s, "GET", `/v1/audit${q}`)).entries;
  },
  putOverride: async (s: Session, id: string, module: string, o: Override): Promise<void> => {
    if (s.demo) {
      demoOverrides.set(`${id}/${module}`, o);
      return;
    }
    return call<void>(s, "PUT", `/v1/patients/${id}/modules/${module}/override`, o);
  },
};
