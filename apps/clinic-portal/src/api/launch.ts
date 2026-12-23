// API calls for the launch features: password reset, alert emails, the owner's
// dashboard and billing. Demo mode serves synthetic figures derived from the demo
// patients, and keeps billing changes in memory for the visit.
import { API, ApiError, call, demoRows } from "./client";
import { DEMO_CLINICS, isoDay } from "./mock";
import type { Access, MonthTrend, OwnerAccess, BillingAccount, BillingAccountIn, BillingSettings, CreditNote, Invoice, MailHealth, MonthRow, Overview, PaymentIn, ReceiptIn,
  Session, ClientError, SecurityEvent } from "./types";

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
let demoDigest = false;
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
// Demo email health: one bounced address and the reset email it stopped.
const demoMail: MailHealth = {
  health: { queued: 0, retrying: 0, failed: 1, suppressed: 1, oldest_queued: null },
  problems: [{ id: 41, to: "old.address@clinic.example", kind: "alert", created_at: new Date(Date.now() - 5 * 3600e3).toISOString(), attempts: 8,
    last_error: "not sent: address suppressed (bounce)", suppressed: "bounce" }],
  suppressions: [{ email: "old.address@clinic.example", reason: "bounce", detail: "550 5.1.1 user unknown", created_at: new Date(Date.now() - 6 * 3600e3).toISOString() }],
};
function demoMailRecount() {
  demoMail.health.suppressed = demoMail.suppressions.length;
  demoMail.health.failed = demoMail.problems.filter((p) => p.attempts >= 8).length;
}
const demoInvoices: Invoice[] = [];

function accounts(): BillingAccount[] {
  return (demoAccounts ??= DEMO_CLINICS.map((c, i) => ({
    clinic_id: c.id, clinic_name: c.name, clinic_status: "active", legal_name: i === 0 ? "SRM Medical College Hospital & Research Centre (demo)" : "SCARF (demo)",
    address: i === 0 ? "Demo address line, Chengalpattu 603203" : "Demo address line, Chennai 600001", state_code: "33", gstin: "",
    billing_email: i === 0 ? "accounts@srm.example" : null, monthly_fee_paise: i === 0 ? 1500000 : 0, cycle_months: i === 0 ? 3 : 1, gst_bp: 1800,
    patient_limit: i === 0 ? 50 : null, next_period_start: null, enrolled: 0, outstanding_paise: 0, overdue_invoices: 0,
    po_number: i === 0 ? "PO/SRM/2026/118" : "",
  })));
}

function refresh(a: BillingAccount): BillingAccount {
  const mine = demoInvoices.filter((i) => i.clinic_id === a.clinic_id && i.status === "issued");
  const today = isoDay(new Date());
  a.enrolled = demoRows().filter((r) => r.clinic_id === a.clinic_id && (r.status === "active" || r.status === "paused")).length;
  a.outstanding_paise = mine.reduce((n, i) => n + i.balance_paise, 0);
  a.overdue_invoices = mine.filter((i) => i.due_on < today && i.balance_paise > 0).length;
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
    throw new ApiError(409, "fill in your business name, address and state under Your business details on the Billing page");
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
    void_reason: "", payment_note: set.payment_note, po_number: a.po_number,
    received_paise: 0, tds_paise: 0, credited_paise: 0, balance_paise: subtotal + cgst + sgst + igst, payments: [], credit_notes: [],
  };
  demoInvoices.unshift(inv);
  a.next_period_start = endNext;
  return inv;
}

let demoReceiptId = 1;
let demoCredits = 0;
/** Demo: recompute an invoice's balance and status from its payments and credit notes, as the server does. */
function demoSettle(i: Invoice) {
  const p = i.payments ?? [], c = i.credit_notes ?? [];
  i.received_paise = p.reduce((n, x) => n + x.amount_paise, 0);
  i.tds_paise = p.reduce((n, x) => n + x.tds_paise, 0);
  i.credited_paise = c.reduce((n, x) => n + x.total_paise, 0);
  i.balance_paise = i.status === "void" ? 0 : Math.max(i.total_paise - i.received_paise - i.tds_paise - i.credited_paise, 0);
  if (i.status === "void") return;
  if (i.balance_paise === 0) {
    const days = [...p.map((x) => x.received_on), ...c.map((x) => x.issued_on)].sort();
    Object.assign(i, { status: "paid", paid_on: days.at(-1) ?? i.issued_on, payment_ref: p.map((x) => x.ref).join(", ").slice(0, 120) || "credit note" });
  } else Object.assign(i, { status: "issued", paid_on: "", payment_ref: "" });
}
function demoInvoice(id: string): Invoice {
  const i = demoInvoices.find((x) => x.id === id);
  if (!i) throw new ApiError(404, "Not found");
  return i;
}
/** Plain rupees for spreadsheets (1234.50). */
const plain = (p: number) => `${p < 0 ? "-" : ""}${Math.floor(Math.abs(p) / 100)}.${String(Math.abs(p) % 100).padStart(2, "0")}`;
const csvCell = (v: string) => (/^[=+\-@\t\r]/.test(v) ? "'" + v : v);
const csvLine = (cells: string[]) => cells.map((c) => (/[",\n]/.test(c) ? `"${c.replace(/"/g, '""')}"` : c)).join(",");

function demoMonthly(s: Session, from: string, to: string): MonthRow[] {
  const out = new Map<string, MonthRow>();
  const row = (day: string, clinic: string, name: string) => {
    const k = day.slice(0, 7) + clinic;
    if (!out.has(k)) out.set(k, { month: day.slice(0, 7), clinic_id: clinic, clinic_name: name, invoiced_paise: 0, taxable_paise: 0, gst_paise: 0,
      credited_paise: 0, received_paise: 0, tds_paise: 0 });
    return out.get(k)!;
  };
  for (const i of demoInvoices.filter((x) => (s.role === "platform_admin" || s.role === "platform_billing") || x.clinic_id === "demo")) {
    if (i.status !== "void" && i.issued_on >= from && i.issued_on <= to) {
      const r = row(i.issued_on, i.clinic_id, i.clinic_name);
      r.invoiced_paise += i.total_paise; r.taxable_paise += i.subtotal_paise; r.gst_paise += i.total_paise - i.subtotal_paise;
    }
    for (const c of i.credit_notes ?? []) if (c.issued_on >= from && c.issued_on <= to) {
      const r = row(c.issued_on, i.clinic_id, i.clinic_name);
      r.credited_paise += c.total_paise; r.taxable_paise -= c.subtotal_paise; r.gst_paise -= c.total_paise - c.subtotal_paise;
    }
    for (const p of i.payments ?? []) if (p.received_on >= from && p.received_on <= to) {
      const r = row(p.received_on, i.clinic_id, i.clinic_name);
      r.received_paise += p.amount_paise; r.tds_paise += p.tds_paise;
    }
  }
  return [...out.values()].sort((a, b) => (a.month + a.clinic_name).localeCompare(b.month + b.clinic_name));
}

function demoCsv(s: Session, kind: "monthly" | "register", from: string, to: string): string {
  if (kind === "monthly") {
    return [csvLine(["Month", "Clinic", "Invoiced (incl. GST)", "Taxable value (net of credit notes)", "GST (net of credit notes)", "Credit notes", "Received", "TDS deducted"]),
      ...demoMonthly(s, from, to).map((m) => csvLine([m.month, csvCell(m.clinic_name), plain(m.invoiced_paise), plain(m.taxable_paise), plain(m.gst_paise),
        plain(m.credited_paise), plain(m.received_paise), plain(m.tds_paise)]))].join("\n") + "\n";
  }
  const lines = [csvLine(["Document", "Number", "Date", "Against invoice", "Status", "Clinic", "Buyer", "Buyer GSTIN", "Place of supply (state code)", "PO number",
    "Taxable value", "CGST", "SGST", "IGST", "Total", "Balance due"])];
  for (const i of [...demoInvoices].reverse().filter((x) => (s.role === "platform_admin" || s.role === "platform_billing") || x.clinic_id === "demo")) {
    if (i.issued_on >= from && i.issued_on <= to) lines.push(csvLine(["Invoice", i.number, i.issued_on, "", i.status, csvCell(i.clinic_name), csvCell(i.buyer.name),
      i.buyer.gstin, i.buyer.state_code, csvCell(i.po_number), plain(i.subtotal_paise), plain(i.cgst_paise), plain(i.sgst_paise), plain(i.igst_paise), plain(i.total_paise), plain(i.balance_paise)]));
    for (const c of i.credit_notes ?? []) if (c.issued_on >= from && c.issued_on <= to) lines.push(csvLine(["Credit note", c.number, c.issued_on, i.number, "issued",
      csvCell(i.clinic_name), csvCell(i.buyer.name), i.buyer.gstin, i.buyer.state_code, csvCell(i.po_number), plain(c.subtotal_paise), plain(c.cgst_paise),
      plain(c.sgst_paise), plain(c.igst_paise), plain(c.total_paise), "0.00"]));
  }
  return lines.join("\n") + "\n";
}

function demoOverview(s: Session): Overview {
  const today = new Date();
  const rows = demoRows();
  const clinics = DEMO_CLINICS.filter((c) => (s.role === "platform_admin" || s.role === "platform_support") || c.id === "demo").map((c) => {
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
    if (s.role === "platform_support") return { study_arm: false, patient_names: demoOwnerNames };
    // The demo's one user plays every role: unblinded as the clinic admin (who assigns
    // arms), blinded as a clinician, viewer or billing (the usual set-up in a trial).
    return { study_arm: s.role === "clinic_admin" && demoUnblinded.has(s.userId ?? ""), patient_names: true };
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
  /** Own name and email (GAP G-095): the current password confirms it. */
  setOwnProfile: async (s: Session, name: string, email: string, currentPassword: string): Promise<void> => {
    if (s.demo) return;
    return call<void>(s, "PUT", "/v1/me/profile", { name, email, current_password: currentPassword });
  },
  /** The last 20 sign-ins to this account (GAP G-118). */
  ownSignIns: async (s: Session): Promise<{ at: string; ip: string | null; user_agent: string | null; two_factor: boolean }[]> =>
    s.demo ? [{ at: new Date().toISOString(), ip: "203.0.113.10", user_agent: "Mozilla/5.0 (Windows NT 10.0) Chrome/120.0", two_factor: false }]
      : (await call<{ sign_ins: { at: string; ip: string | null; user_agent: string | null; two_factor: boolean }[] }>(s, "GET", "/v1/me/sign-ins")).sign_ins,
  /** Ends every session of this account, this one included. */
  signOutEverywhere: async (s: Session): Promise<void> => {
    if (s.demo) return;
    return call<void>(s, "POST", "/v1/me/sign-out-everywhere");
  },
  /** Routine alerts as one email each morning instead of one by one (GAP G-064). */
  digest: async (s: Session): Promise<boolean> =>
    s.demo ? demoDigest : !!(await call<{ digest?: boolean }>(s, "GET", "/v1/me/notifications")).digest,
  setDigest: async (s: Session, on: boolean): Promise<void> => {
    if (s.demo) { demoDigest = on; return; }
    return call<void>(s, "PUT", "/v1/me/notifications", { digest: on });
  },
  setNotifications: async (s: Session, on: boolean): Promise<void> => {
    if (s.demo) { demoNotify = on; return; }
    return call<void>(s, "PUT", "/v1/me/notifications", { alerts: on });
  },
  /** The owner's looks at patient records: a clinic admin sees their own clinic's, the owner their own. */
  ownerAccess: async (s: Session): Promise<OwnerAccess[]> => {
    if (!s.demo) return (await call<{ access: OwnerAccess[] }>(s, "GET", "/v1/audit/owner-access?days=30")).access;
    const at = new Date(Date.now() - 3 * 864e5).toISOString();
    return [{ at, owner: "Thelivu support (demo)", action: "read", what: "patient_progress",
      patient: (s.role === "platform_admin" || s.role === "platform_support") ? `Patient ${demoPseudonym("00000000-0000-4000-8000-000000000002")}` : "Karthik", clinic: "SRM MCH&RC Psychiatry (demo)" }];
  },
  /** Bursts of failed sign-ins from one address (owner only; GAP G-108). */
  securityEvents: async (s: Session, days: number): Promise<SecurityEvent[]> =>
    s.demo ? [] : (await call<{ events: SecurityEvent[] }>(s, "GET", `/v1/platform/security-events?days=${days}`)).events,
  /** Errors from phones and browsers, grouped (owner only; GAP G-006, G-083). */
  /** The service month by month (G-088), oldest first. */
  trends: async (s: Session, months = 12): Promise<MonthTrend[]> => {
    if (!s.demo) return (await call<{ months: MonthTrend[] }>(s, "GET", `/v1/platform/trends?months=${months}`)).months;
    // Synthetic: two clinics joining, steady growth, a few withdrawals.
    const now = new Date();
    return Array.from({ length: months }, (_, i) => {
      const d = new Date(now.getFullYear(), now.getMonth() - (months - 1 - i), 1);
      const k = i + 1;
      const patients = Math.round(8 * k + k * k * 0.9);
      const active = Math.round(patients * 0.72), last = Math.round((patients - 8 - 2 * k) * 0.72);
      return {
        month: `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`,
        clinics: k < 4 ? 1 : 2, enrolled: 8 + Math.round(k * 1.8), patients, active,
        retained: Math.max(0, Math.round(last * 0.84)), last_month_active: Math.max(0, last), withdrawn: k % 3 === 0 ? 2 : 1,
        invoiced_paise: (k < 4 ? 1 : 2) * 2500000 * 1.18, collected_paise: (k < 5 ? 1 : 2) * 2500000 * 1.18, collected_clinics: k < 5 ? 1 : 2,
      };
    }).map((t) => s.role === "platform_support" ? { ...t, invoiced_paise: 0, collected_paise: 0, collected_clinics: 0 }   // as the server's row rules
      : s.role === "platform_billing" ? { ...t, enrolled: 0, patients: 0, active: 0, retained: 0, last_month_active: 0, withdrawn: 0 } : t);
  },
  clientErrors: async (s: Session, days: number): Promise<ClientError[]> => {
    if (!s.demo) return (await call<{ errors: ClientError[] }>(s, "GET", `/v1/platform/client-errors?days=${days}`)).errors;
    const ago = (h: number) => new Date(Date.now() - h * 3600e3).toISOString();
    return [
      { source: "app", app_version: "0.3.4", platform: "Android 13", place: "res://games/d3_story_recall/story_recall.gd:88 _on_answer",
        message: "Invalid access to property or key 'audio' on a base object of type 'Nil'.", count: 4, first_at: ago(30), last_at: ago(2) },
      { source: "portal", app_version: "0.4.3", platform: "Chrome/120", place: "/patients/<id>",
        message: "TypeError: Cannot read properties of undefined (reading 'length')", count: 1, first_at: ago(50), last_at: ago(50) },
    ].filter((e) => Date.parse(e.last_at) > Date.now() - days * 864e5) as ClientError[];
  },
  /** The owner's view of email delivery (GAP G-057, G-058). */
  mail: async (s: Session): Promise<MailHealth> =>
    s.demo ? structuredClone(demoMail) : call<MailHealth>(s, "GET", "/v1/platform/mail"),
  mailRetry: async (s: Session, id: number): Promise<void> => {
    if (!s.demo) return call<void>(s, "POST", `/v1/platform/mail/${id}/retry`);
    const p = demoMail.problems.find((x) => x.id === id);
    if (!p || (p.suppressed && demoMail.suppressions.some((x) => x.email === p.to)) || ["password_reset", "invite"].includes(p.kind)) {
      throw new ApiError(409, "Only unsent emails to addresses that are not blocked can be sent again; for a set-password link, send a new link from the Staff page");
    }
    demoMail.problems = demoMail.problems.filter((x) => x.id !== id);
    demoMailRecount();
  },
  mailBlock: async (s: Session, email: string, detail: string): Promise<void> => {
    if (!s.demo) return call<void>(s, "POST", "/v1/platform/mail/suppressions", { email, detail });
    demoMail.suppressions = [{ email: email.toLowerCase(), reason: "manual", detail, created_at: new Date().toISOString() },
      ...demoMail.suppressions.filter((x) => x.email !== email.toLowerCase())];
    demoMailRecount();
  },
  mailUnblock: async (s: Session, email: string): Promise<void> => {
    if (!s.demo) return call<void>(s, "POST", "/v1/platform/mail/suppressions/remove", { email });
    demoMail.suppressions = demoMail.suppressions.filter((x) => x.email !== email);
    demoMail.problems.forEach((p) => { if (p.to === email) p.suppressed = null; });
    demoMailRecount();
  },
  overview: async (s: Session): Promise<Overview> => (s.demo ? demoOverview(s) : call<Overview>(s, "GET", "/v1/overview")),
  billingSettings: async (s: Session): Promise<BillingSettings> =>
    s.demo ? { ...demoSettings } : call<BillingSettings>(s, "GET", "/v1/billing/settings"),
  putBillingSettings: async (s: Session, b: BillingSettings): Promise<void> => {
    if (s.demo) { demoSettings = { ...b }; return; }
    return call<void>(s, "PUT", "/v1/billing/settings", b);
  },
  billingAccounts: async (s: Session): Promise<BillingAccount[]> =>
    s.demo ? accounts().filter((a) => (s.role === "platform_admin" || s.role === "platform_billing") || a.clinic_id === "demo").map(refresh)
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
  invoices: async (s: Session): Promise<Invoice[]> => (await launchApi.invoicePage(s)).invoices,
  /** Invoices newest first, 200 a page (GAP G-078); offset = how many are already shown. */
  invoicePage: async (s: Session, offset = 0): Promise<{ invoices: Invoice[]; total: number }> => {
    if (s.demo) {
      const all = demoInvoices.filter((i) => (s.role === "platform_admin" || s.role === "platform_billing") || i.clinic_id === "demo");
      return { invoices: all.slice(offset, offset + 200).map((i) => ({ ...i })), total: all.length };
    }
    const r = await call<{ invoices: Invoice[]; total?: number }>(s, "GET", `/v1/billing/invoices${offset ? `?offset=${offset}` : ""}`);
    return { invoices: r.invoices, total: r.total ?? r.invoices.length };
  },
  /** The invoice as a PDF, the same file the clinic receives by email (GAP G-123). Not in the demo (no server). */
  invoicePdf: async (s: Session, id: string): Promise<Blob> => {
    const res = await fetch(`${API}/v1/billing/invoices/${id}/pdf`, { headers: { Authorization: `Bearer ${s.token}` } });
    if (!res.ok) throw new ApiError(res.status, res.statusText);
    return res.blob();
  },
  invoice: async (s: Session, id: string): Promise<Invoice> => {
    if (!s.demo) return call<Invoice>(s, "GET", `/v1/billing/invoices/${id}`);
    const i = demoInvoices.find((x) => x.id === id && ((s.role === "platform_admin" || s.role === "platform_billing") || x.clinic_id === "demo"));
    if (!i) throw new ApiError(404, "Not found");
    return structuredClone(i);
  },
  setPayment: async (s: Session, id: string, p: PaymentIn): Promise<void> => {
    if (!s.demo) return call<void>(s, "PUT", `/v1/billing/invoices/${id}/payment`, p);
    const i = demoInvoices.find((x) => x.id === id);
    if (!i || i.status === "void") throw new ApiError(404, "Not found");
    if (p.status === "paid") {
      if (i.balance_paise > 0) (i.payments ??= []).push({ id: demoReceiptId++, received_on: p.paid_on, amount_paise: i.balance_paise, tds_paise: 0, ref: p.payment_ref, note: "" });
    } else if (p.status === "issued") i.payments = [];
    else if (i.status === "issued" && !(i.payments?.length || i.credit_notes?.length)) Object.assign(i, { status: "void", void_reason: p.void_reason });
    else if (i.status === "issued") throw new ApiError(409, "money was received or a credit note issued against this invoice; issue a credit note instead of voiding it");
    else throw new ApiError(404, "Not found");
    demoSettle(i);
  },
  /** A payment as it arrives: in part, and with tax deducted at source. */
  recordReceipt: async (s: Session, id: string, r: ReceiptIn): Promise<Invoice> => {
    if (!s.demo) return call<Invoice>(s, "POST", `/v1/billing/invoices/${id}/receipts`, r);
    const i = demoInvoice(id);
    if (i.status === "void") throw new ApiError(409, "this invoice is void");
    if (r.amount_paise + r.tds_paise > i.balance_paise) throw new ApiError(409, `that is more than the ${rupees(i.balance_paise)} still due on this invoice`);
    (i.payments ??= []).push({ ...r, id: demoReceiptId++ });
    demoSettle(i);
    return structuredClone(i);
  },
  removeReceipt: async (s: Session, invoiceId: string, receiptId: number, reason: string): Promise<void> => {
    if (!s.demo) return call<void>(s, "POST", `/v1/billing/receipts/${receiptId}/remove`, { reason });
    const i = demoInvoice(invoiceId);
    i.payments = (i.payments ?? []).filter((p) => p.id !== receiptId);
    demoSettle(i);
  },
  issueCreditNote: async (s: Session, id: string, subtotal: number, reason: string): Promise<CreditNote> => {
    if (!s.demo) return call<CreditNote>(s, "POST", `/v1/billing/invoices/${id}/credit-notes`, { subtotal_paise: subtotal, reason });
    const i = demoInvoice(id);
    if (i.status === "void") throw new ApiError(409, "this invoice is void; a credit note is for an invoice that stands");
    const half = Math.floor((subtotal * i.gst_bp + 10000) / 20000);
    const [cg, sg, ig] = i.gst_bp === 0 ? [0, 0, 0] : i.igst_paise === 0 ? [half, half, 0] : [0, 0, Math.floor((subtotal * i.gst_bp + 5000) / 10000)];
    const total = subtotal + cg + sg + ig;
    if (i.credited_paise + total > i.total_paise) throw new ApiError(409, `credit notes cannot add up to more than the invoice; at most ${rupees(i.total_paise - i.credited_paise)} more can be credited`);
    const fy = i.number.split("/")[1];
    const cn: CreditNote = { id: crypto.randomUUID(), number: `${demoSettings.invoice_prefix}C/${fy}/${String(++demoCredits).padStart(5, "0")}`,
      issued_on: isoDay(new Date()), subtotal_paise: subtotal, cgst_paise: cg, sgst_paise: sg, igst_paise: ig, total_paise: total, reason };
    (i.credit_notes ??= []).push(cn);
    demoSettle(i);
    return cn;
  },
  /** Month-by-month figures per clinic (GAP G-132). */
  monthlyReport: async (s: Session, from: string, to: string): Promise<MonthRow[]> =>
    s.demo ? demoMonthly(s, from, to) : (await call<{ months: MonthRow[] }>(s, "GET", `/v1/billing/report?kind=monthly&from=${from}&to=${to}`)).months,
  /** The report as a CSV file for the accountant: "monthly" summary or the "register" of every invoice and credit note. */
  /** The register in the Zoho Books / Tally import layout (GAP G-127). */
  accountingCsv: async (s: Session, from: string, to: string): Promise<Blob> => {
    if (s.demo) return new Blob([demoCsv(s, "register", from, to)], { type: "text/csv" });
    const res = await fetch(`${API}/v1/billing/report?kind=register&format=accounting&from=${from}&to=${to}`, { headers: { Authorization: `Bearer ${s.token}` } });
    if (!res.ok) throw new ApiError(res.status, res.statusText);
    return res.blob();
  },
  reportCsv: async (s: Session, kind: "monthly" | "register", from: string, to: string): Promise<Blob> => {
    if (s.demo) return new Blob([demoCsv(s, kind, from, to)], { type: "text/csv" });
    const res = await fetch(`${API}/v1/billing/report?kind=${kind}&format=csv&from=${from}&to=${to}`, { headers: { Authorization: `Bearer ${s.token}` } });
    if (!res.ok) throw new ApiError(res.status, res.statusText);
    return res.blob();
  },
};

/** ₹ with Indian digit grouping (lakh, crore), from paise. */
export function rupees(paise: number): string {
  return "₹" + (paise / 100).toLocaleString("en-IN", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}
