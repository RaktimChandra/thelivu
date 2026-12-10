// API calls for the launch features: password reset, alert emails, the owner's
// dashboard and billing. Demo mode serves synthetic figures derived from the demo
// patients, and keeps billing changes in memory for the visit.
import { API, ApiError, call, demoRows } from "./client";
import { DEMO_CLINICS, isoDay } from "./mock";
import type { Access, BillingAccount, BillingAccountIn, BillingSettings, Invoice, Overview, PaymentIn, Session } from "./types";

async function publicPost(path: string, body: unknown): Promise<void> {
  const res = await fetch(API + path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  if (res.ok) return;
  let detail = res.statusText;
  try { const p = await res.json(); detail = p.detail || p.title || detail; } catch { /* not JSON */ }
  if (res.status === 429) detail = "Too many attempts. Please wait a minute and try again.";
  throw new ApiError(res.status, detail);
}

/** Ask for a reset link. The answer is the same whether or not the address has an account. */
export const forgotPassword = (email: string) => publicPost("/v1/auth/staff/password/forgot", { email });
/** Set a new password with the token from the emailed link. */
export const resetPassword = (token: string, password: string) => publicPost("/v1/auth/staff/password/reset", { token, password });

// ---------------------------------------------------------------- demo state
let demoNotify = true;
/** Demo: does the owner see names? Off by default, as in production (migration 0011). */
export let demoOwnerNames = false;
const demoUnblinded = new Set<string>(["demo-me"]);
/** The owner's pseudonym for a patient in demo mode (the server derives it from the internal ID). */
export function demoPseudonym(id: string): string {
  let h = 2166136261;
  for (const c of id) h = Math.imul(h ^ c.charCodeAt(0), 16777619) >>> 0;
  return "P-" + h.toString(16).toUpperCase().padStart(8, "0");
}
let demoSettings: BillingSettings = {
  seller_name: "", seller_address: "", seller_gstin: "", seller_state_code: "33", sac_code: "",
  invoice_prefix: "TLV", payment_terms_days: 15, payment_note: "",
};
let demoAccounts: BillingAccount[] | null = null;
const demoInvoices: Invoice[] = [];

function accounts(): BillingAccount[] {
  return (demoAccounts ??= DEMO_CLINICS.map((c, i) => ({
    clinic_id: c.id, clinic_name: c.name, clinic_status: "active", legal_name: i === 0 ? "SRM Medical College Hospital & Research Centre (demo)" : "SCARF (demo)",
    address: i === 0 ? "Demo address line, Chengalpattu 603203" : "Demo address line, Chennai 600001", state_code: "33", gstin: "",
    billing_email: i === 0 ? "accounts@srm.example" : null, monthly_fee_paise: i === 0 ? 1500000 : 0, cycle_months: i === 0 ? 3 : 1, gst_bp: 1800,
    patient_limit: i === 0 ? 50 : null, next_period_start: null, enrolled: 0, outstanding_paise: 0, overdue_invoices: 0,
  })));
}

function refresh(a: BillingAccount): BillingAccount {
  const mine = demoInvoices.filter((i) => i.clinic_id === a.clinic_id && i.status === "issued");
  const today = isoDay(new Date());
  a.enrolled = demoRows().filter((r) => r.clinic_id === a.clinic_id && (r.status === "active" || r.status === "paused")).length;
  a.outstanding_paise = mine.reduce((n, i) => n + i.total_paise, 0);
  a.overdue_invoices = mine.filter((i) => i.due_on < today).length;
  return { ...a };
}

function addMonths(day: string, months: number): string {
  const [y, m, d] = day.split("-").map(Number);
  const first = new Date(Date.UTC(y, m - 1 + months, 1));
  const last = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate();
  return isoDay(new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth(), Math.min(d, last))));
}

function demoIssue(clinic: string): Invoice {
  const set = demoSettings;
  if (!set.seller_name.trim() || !set.seller_address.trim() || !set.seller_state_code)
    throw new ApiError(409, "fill in your business name, address and state under Billing settings");
  const a = accounts().find((x) => x.clinic_id === clinic);
  if (!a) throw new ApiError(404, "Not found");
  if (a.monthly_fee_paise === 0) throw new ApiError(409, "set this clinic's monthly fee first");
  if (!a.legal_name.trim() || !a.address.trim() || !a.state_code) throw new ApiError(409, "fill in the clinic's legal name, address and state");
  const today = new Date();
  const start = a.next_period_start ?? isoDay(today);
  const endNext = addMonths(start, a.cycle_months);
  const end = isoDay(new Date(Date.parse(endNext) - 86400e3));
  const subtotal = a.monthly_fee_paise * a.cycle_months;
  const bp = set.seller_gstin ? a.gst_bp : 0;
  const same = set.seller_state_code === a.state_code;
  const half = Math.floor((subtotal * bp + 10000) / 20000);
  const [cgst, sgst, igst] = bp === 0 ? [0, 0, 0] : same ? [half, half, 0] : [0, 0, Math.floor((subtotal * bp + 5000) / 10000)];
  const y = today.getMonth() < 3 ? today.getFullYear() - 1 : today.getFullYear();
  const fy = `${String(y % 100).padStart(2, "0")}${String((y + 1) % 100).padStart(2, "0")}`;
  const inv: Invoice = {
    id: crypto.randomUUID(), clinic_id: clinic, clinic_name: a.clinic_name,
    number: `${set.invoice_prefix}/${fy}/${String(demoInvoices.length + 1).padStart(5, "0")}`, title: set.seller_gstin ? "Tax invoice" : "Bill of supply",
    period_start: start, period_end: end, subtotal_paise: subtotal, cgst_paise: cgst, sgst_paise: sgst, igst_paise: igst,
    total_paise: subtotal + cgst + sgst + igst, gst_bp: bp,
    seller: { name: set.seller_name, address: set.seller_address, gstin: set.seller_gstin, state_code: set.seller_state_code },
    buyer: { name: a.legal_name, address: a.address, gstin: a.gstin, state_code: a.state_code }, sac_code: set.sac_code, status: "issued",
    issued_on: isoDay(today), due_on: isoDay(new Date(today.getTime() + set.payment_terms_days * 86400e3)), paid_on: "", payment_ref: "",
    void_reason: "", payment_note: set.payment_note,
  };
  demoInvoices.unshift(inv);
  a.next_period_start = endNext;
  return inv;
}

function demoOverview(s: Session): Overview {
  const today = new Date();
  const rows = demoRows();
  const clinics = DEMO_CLINICS.filter((c) => s.role === "platform_admin" || c.id === "demo").map((c) => {
    const mine = rows.filter((r) => r.clinic_id === c.id);
    const a = refresh(accounts().find((x) => x.clinic_id === c.id)!);
    const last = mine.map((r) => r.last_active).filter(Boolean).sort().pop() ?? null;
    return {
      clinic_id: c.id, name: c.name, city: "Chennai", status: "active" as const, plan: c.id === "demo" ? "standard" : "research",
      enrolled: a.enrolled, active: mine.filter((r) => r.status === "active").length,
      played_7d: mine.filter((r) => r.status === "active" && r.days_active_7 > 0).length,
      trials_30d: mine.reduce((n, r) => n + r.days_active_7 * 4 * 55, 0),
      open_alerts: mine.reduce((n, r) => n + r.open_alerts, 0), staff: c.id === "demo" ? 3 : 2, last_activity: last,
      monthly_fee_paise: a.monthly_fee_paise, patient_limit: a.patient_limit, outstanding_paise: a.outstanding_paise, overdue_invoices: a.overdue_invoices,
    };
  });
  const enrolled = clinics.reduce((n, c) => n + c.enrolled, 0);
  const days = Array.from({ length: 30 }, (_, i) => {
    const d = new Date(today.getTime() - (29 - i) * 86400e3);
    const weekend = d.getDay() === 0;
    const patients = Math.max(0, Math.round(enrolled * (weekend ? 0.45 : 0.62 + 0.12 * Math.sin(i / 3)) * Math.min(1, 0.55 + i / 40)));
    return { day: isoDay(d), patients, trials: patients * (48 + ((i * 7) % 15)) };
  });
  return { clinics, days };
}

export const launchApi = {
  access: async (s: Session): Promise<Access> => {
    if (!s.demo) return call<Access>(s, "GET", "/v1/me/access");
    if (s.role === "platform_admin") return { study_arm: true, patient_names: demoOwnerNames };
    return { study_arm: demoUnblinded.has(s.userId ?? ""), patient_names: true };
  },
  setOwnerNames: async (s: Session, on: boolean): Promise<void> => {
    if (s.demo) { demoOwnerNames = on; return; }
    return call<void>(s, "PUT", "/v1/platform/owner-identity", { owner_sees_identity: on });
  },
  setUnblinded: async (s: Session, staffId: string, on: boolean): Promise<void> => {
    if (s.demo) { if (on) demoUnblinded.add(staffId); else demoUnblinded.delete(staffId); return; }
    return call<void>(s, "PUT", `/v1/staff/${staffId}/unblinded`, { unblinded: on });
  },
  isDemoUnblinded: (id: string) => demoUnblinded.has(id),
  notifications: async (s: Session): Promise<boolean> =>
    s.demo ? demoNotify : (await call<{ alerts: boolean }>(s, "GET", "/v1/me/notifications")).alerts,
  setNotifications: async (s: Session, on: boolean): Promise<void> => {
    if (s.demo) { demoNotify = on; return; }
    return call<void>(s, "PUT", "/v1/me/notifications", { alerts: on });
  },
  overview: async (s: Session): Promise<Overview> => (s.demo ? demoOverview(s) : call<Overview>(s, "GET", "/v1/overview")),
  billingSettings: async (s: Session): Promise<BillingSettings> =>
    s.demo ? { ...demoSettings } : call<BillingSettings>(s, "GET", "/v1/billing/settings"),
  putBillingSettings: async (s: Session, b: BillingSettings): Promise<void> => {
    if (s.demo) { demoSettings = { ...b }; return; }
    return call<void>(s, "PUT", "/v1/billing/settings", b);
  },
  billingAccounts: async (s: Session): Promise<BillingAccount[]> =>
    s.demo ? accounts().filter((a) => s.role === "platform_admin" || a.clinic_id === "demo").map(refresh)
      : (await call<{ accounts: BillingAccount[] }>(s, "GET", "/v1/billing/accounts")).accounts,
  putBillingAccount: async (s: Session, clinic: string, a: BillingAccountIn): Promise<void> => {
    if (s.demo) {
      const row = accounts().find((x) => x.clinic_id === clinic);
      if (row) Object.assign(row, { ...a, billing_email: a.billing_email || null, next_period_start: a.next_period_start || null });
      return;
    }
    return call<void>(s, "PUT", `/v1/billing/accounts/${clinic}`, a);
  },
  issueInvoice: async (s: Session, clinic: string): Promise<Invoice> =>
    s.demo ? demoIssue(clinic) : call<Invoice>(s, "POST", `/v1/billing/accounts/${clinic}/invoices`),
  invoices: async (s: Session): Promise<Invoice[]> =>
    s.demo ? demoInvoices.filter((i) => s.role === "platform_admin" || i.clinic_id === "demo").map((i) => ({ ...i }))
      : (await call<{ invoices: Invoice[] }>(s, "GET", "/v1/billing/invoices")).invoices,
  invoice: async (s: Session, id: string): Promise<Invoice> => {
    if (!s.demo) return call<Invoice>(s, "GET", `/v1/billing/invoices/${id}`);
    const i = demoInvoices.find((x) => x.id === id && (s.role === "platform_admin" || x.clinic_id === "demo"));
    if (!i) throw new ApiError(404, "Not found");
    return { ...i };
  },
  setPayment: async (s: Session, id: string, p: PaymentIn): Promise<void> => {
    if (!s.demo) return call<void>(s, "PUT", `/v1/billing/invoices/${id}/payment`, p);
    const i = demoInvoices.find((x) => x.id === id);
    if (!i || i.status === "void") throw new ApiError(404, "Not found");
    if (p.status === "paid") Object.assign(i, { status: "paid", paid_on: p.paid_on, payment_ref: p.payment_ref });
    else if (p.status === "issued") Object.assign(i, { status: "issued", paid_on: "", payment_ref: "" });
    else if (i.status === "issued") Object.assign(i, { status: "void", void_reason: p.void_reason });
    else throw new ApiError(404, "Not found");
  },
};

/** ₹ with Indian digit grouping (lakh, crore), from paise. */
export function rupees(paise: number): string {
  return "₹" + (paise / 100).toLocaleString("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}
