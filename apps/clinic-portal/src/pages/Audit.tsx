// Audit trail: who read or changed what, newest first. Clinic admins see their
// clinic; the platform admin sees all. Rows cannot be edited or deleted.
import { useEffect, useState } from "react";
import { can, ROLE_LABEL } from "../lib/roles";
import { api, type AuditFilter } from "../api/client";
import { launchApi } from "../api/launch";
import type { AuditEntry, OwnerAccess, Session } from "../api/types";

const LOOKED: Record<string, string> = {
  patient_progress: "progress", patient_outcomes: "outcomes", patient_activity: "activity", patient_consents: "consent record", patient: "record",
};

/** Every time the service owner opened one of this clinic's patients' records (GAP G-102). */
function OwnerAccessCard({ session }: { session: Session }) {
  const owner = can(session.role).ownerSide;
  const [rows, setRows] = useState<OwnerAccess[] | null>(null);
  useEffect(() => { launchApi.ownerAccess(session).then(setRows).catch(() => setRows([])); }, [session]);
  if (!rows) return null;
  return (
    <div className={`card ${rows.length ? "review" : ""}`} style={{ marginBottom: 16 }} role="region" aria-label="Service owner's access to patient records">
      <h2>{owner ? "Patient records you opened" : "The service owner's access to your patients"} (last 30 days)</h2>
      <div className="sub">{owner
        ? "Each clinic's administrators see this same list for their own patients. Open a patient's record only when support or safety needs it."
        : "The owner of the Thelivu service can open a patient's record for support or safety reasons. Every time they do, it is listed here for you to review."}</div>
      {rows.length === 0 ? <div className="sub" style={{ marginTop: 8 }}><b>None.</b></div> :
        <table className="tbl" style={{ marginTop: 8 }}>
          <thead><tr><th>When</th>{owner ? <th>Clinic</th> : <th>Who</th>}<th>Patient</th><th>Looked at</th></tr></thead>
          <tbody>{rows.map((r, i) => <tr key={i}><td>{new Date(r.at).toLocaleString("en-IN", { dateStyle: "medium", timeStyle: "short" })}</td>
            <td>{owner ? r.clinic : r.owner}</td><td>{r.patient}</td><td>{LOOKED[r.what] ?? r.what.replace(/_/g, " ")}</td></tr>)}</tbody>
        </table>}
    </div>
  );
}

const KIND: Record<string, string> = {
  patient_notice: "patient privacy notice", clinic_agreement: "clinic agreement", data_processing_agreement: "data processing agreement",
  staff_terms: "staff terms", study_consent: "study consent form",
};
const PURPOSE: Record<string, string> = { care: "care", research: "research", product_improvement: "app improvement", model_training: "model training" };
const words = (x: string) => x.replace(/_/g, " ");

/** "Chrome on Windows", "Thelivu app", … from a browser's or app's user agent. */
export function deviceOf(ua?: string | null): string {
  if (!ua) return "";
  if (/Godot|Thelivu/i.test(ua)) return "Thelivu app";
  const browser = /Edg\//.test(ua) ? "Edge" : /Firefox\//.test(ua) ? "Firefox" : /Chrome\//.test(ua) ? "Chrome" : /Safari\//.test(ua) ? "Safari" : "";
  const os = /Android/.test(ua) ? "Android" : /iPhone|iPad/.test(ua) ? "iPhone/iPad" : /Windows/.test(ua) ? "Windows" : /Mac OS X/.test(ua) ? "Mac" : /Linux/.test(ua) ? "Linux" : "";
  return browser && os ? `${browser} on ${os}` : browser || os || ua.slice(0, 40);
}

/** One audit entry in plain words. Unknown actions fall back to their raw name. */
export function describe(e: AuditEntry): string {
  const [verb, a = "", b = ""] = e.action.split(":");
  switch (`${verb} ${e.entity}`) {
    case "read patient_progress": return "viewed a patient's progress";
    case "read patient_outcomes": return "viewed a patient's three outcomes";
    case "read patient_consents": return "viewed a patient's consent record";
    case "read patient_activity": return "viewed a patient's activity";
    case "list patients": return "opened the patient list";
    case "list staff": return "opened the staff list";
    case "create patient": return a === "bulk" ? "enrolled a patient from a spreadsheet" : a.startsWith("minor") ? "enrolled a patient under 18 (guardian's consent recorded)" : "enrolled a patient";
    case "create staff": return `added a staff member (${words(a)})`;
    case "create clinic": return "added a clinic";
    case "status clinic": return `set a clinic to ${a}`;
    case "status patient": return `set a patient's status to ${a}`;
    case "export patient": return "downloaded all of a patient's data";
    case "export trials": return `exported pseudonymised data for ${words(a)}`;
    case "acknowledge alert": return "recorded follow-up of a safety alert";
    case "acknowledge patient": return `read the privacy notice (version ${b}) and made their choices`;
    case "consent_granted patient": return `recorded consent for ${PURPOSE[a] ?? words(a)}`;
    case "consent_withdrawn patient": return `recorded withdrawal of consent for ${PURPOSE[a] ?? words(a)}`;
    case "override patient": return `changed a patient's difficulty (${words(a)})`;
    case "reset_pin patient": return "reset a patient's PIN";
    case "sign_out_devices patient": return "signed out all of a patient's devices";
    case "update patient": return "updated a patient's account";
    case "erase patient": return a === "all" ? "erased all of a patient's data" : "erased a patient's identifying details";
    case "disable staff": return "disabled a staff account";
    case "change_password staff": return "changed their password";
    case "enable_2fa staff": return "turned on two-factor sign-in";
    case "reset_2fa staff": return "reset a staff member's two-factor sign-in";
    case "draft legal_document": return `drafted the ${KIND[a] ?? words(a)}`;
    case "edit legal_document": return `edited the ${KIND[a] ?? words(a)} draft`;
    case "publish legal_document": return "published a document";
    case "accept legal_document": return `accepted the ${KIND[a] ?? words(a)} (version ${b})`;
    case "password_link_sent staff": return "emailed a staff member a set-password link";
    case "password_reset_requested staff": return "asked for a password reset link";
    case "password_reset staff": return "set a new password with an emailed link";
    case "escalated alert": return a === "2" ? "an unanswered alert was emailed to the service owner" : "an unanswered alert was emailed to the clinic's administrators";
    case "suppress email": return `stopped emails to an address (${a === "manual" ? "blocked by the owner" : a === "complaint" ? "marked as spam" : "it bounced"})`;
    case "unsuppress email": return "allowed emails to a blocked address again";
    case "retry email": return "sent a failed email again";
    case "receipt invoice": return "recorded a payment";
    case "issue invoice": return `issued invoice ${a}`;
    case "payment invoice": return a === "void" ? "voided an invoice" : a === "issued" ? "marked an invoice unpaid again" : "marked an invoice paid";
    case "update billing_account": return "changed the clinic's billing details (fee, plan or invoice address)";
    case "update billing_settings": return "changed the business details printed on invoices";
    case "receipt_removed invoice": return `removed a payment (${a})`;
    case "credit_note invoice": return `issued credit note ${a}`;
    case "report clinic": return `opened the monthly report (${b || a})`;
    case "report billing": return `opened the revenue report (${words(a)})`;
    case "export audit": return "downloaded the audit trail";
    case "move_out patient": return "moved a patient to another clinic";
    case "move_in patient": return "received a patient from another clinic";
    case "assign patient": return a === "0" ? "removed everyone from a patient's care team" : `set a patient's care team (${a} clinician${a === "1" ? "" : "s"})`;
    case "update_own_profile staff": return "changed their own name or email";
    case "sign_out_everywhere staff": return "signed out everywhere";
    case "alert_digest staff": return a === "true" ? "chose a morning digest of routine alerts" : "chose an email per alert";
    case "require_2fa clinic": return a === "true" ? "required two-factor sign-in of all staff" : "required two-factor of administrators only";
    case "assigned_only clinic": return a === "true" ? "switched on need-to-know access" : "switched off need-to-know access";
    case "perf_rule clinic": return a === "off" ? "switched performance-drop alerts off" : a === "cleared" ? "cleared the performance-drop rule" : `set the performance-drop rule (${a})`;
    case "missed_days clinic": return a === "default" ? "set missed-days alerts to the service's default" : a === "0" ? "switched missed-days alerts off" : `set missed-days alerts to ${a} days`;
  }
  return `${words(verb)} ${words(e.entity)}${a ? ` (${words(a)})` : ""}`;
}

export default function Audit({ session }: { session: Session }) {
  const [rows, setRows] = useState<AuditEntry[]>([]);
  const [more, setMore] = useState(true);
  const [error, setError] = useState("");
  const [f, setF] = useState<AuditFilter>({ q: "", from: "", to: "" });
  const load = (before?: string, filter = f) => api.audit(session, before, filter)
    .then((r) => { setRows((x) => (before ? [...x, ...r] : r)); setMore(r.length >= 200); setError(""); })
    .catch((e) => setError(String(e.message ?? e)));
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps
  const download = async () => {
    try {
      const blob = await api.auditCsv(session, f);
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = "thelivu-audit.csv";
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
    } catch (e) { setError(e instanceof Error ? e.message : String(e)); }
  };
  return (
    <>
      <div className="head"><div><h1>Audit trail</h1><div className="sub">Every view and change of patient data, consent, accounts and exports. Entries cannot be edited or deleted.</div></div></div>
      {error && <div className="card msg err">{error}</div>}
      <OwnerAccessCard session={session} />
      <form className="row-btns" style={{ marginBottom: 12, alignItems: "flex-end" }} onSubmit={(e) => { e.preventDefault(); load(undefined, f); }}
        role="search" aria-label="Search the audit trail">
        <label style={{ flex: 1, minWidth: 220 }}>Search (name, action, record ID, address)<input value={f.q} maxLength={100}
          onChange={(e) => setF({ ...f, q: e.target.value })} placeholder="e.g. Priya, export, erase" /></label>
        <label>From<input type="date" value={f.from} onChange={(e) => setF({ ...f, from: e.target.value })} /></label>
        <label>To<input type="date" value={f.to} onChange={(e) => setF({ ...f, to: e.target.value })} /></label>
        <button className="btn sm">Search</button>
        <button type="button" className="btn ghost sm" onClick={download}>Download CSV</button>
      </form>
      <div className="card" style={{ padding: 0, overflow: "auto" }}>
        <table>
          <thead><tr><th>When</th><th>Who</th><th>Role</th><th>What</th><th>Record</th><th>From</th></tr></thead>
          <tbody>{rows.map((e, i) => (
            <tr key={i}>
              <td style={{ whiteSpace: "nowrap" }}>{new Date(e.at).toLocaleString("en-IN", { dateStyle: "medium", timeStyle: "short" })}</td>
              <td>{e.actor_name ?? (e.actor_role.startsWith("platform_") && !can(session.role).ownerSide
                ? "Thelivu team" : <span className="mono">{e.actor_id.slice(0, 8)}</span>)}</td>
              <td>{ROLE_LABEL[e.actor_role as keyof typeof ROLE_LABEL] ?? e.actor_role.replaceAll("_", " ")}</td>
              <td>{describe(e)}</td>
              <td className="mono">{e.entity_id === "*" ? "all" : e.entity_id.slice(0, 8)}</td>
              <td title={e.request_id ? `Request ${e.request_id}` : undefined}>{e.ip ? <><span className="mono">{e.ip}</span><div className="sub">{deviceOf(e.user_agent)}</div></> : "–"}</td>
            </tr>
          ))}</tbody>
        </table>
        {rows.length === 0 && !error && <div className="empty">No entries yet.</div>}
      </div>
      {more && rows.length > 0 && <div style={{ marginTop: 12 }}><button className="btn ghost" onClick={() => load(rows[rows.length - 1].at)}>Show older</button></div>}
      <p className="sub" style={{ marginTop: 12 }}>The download holds up to 10,000 entries matching the search, and is itself recorded in the audit trail. Opening the same list or record again within 10 minutes is recorded once; every change is recorded every time. Search also finds an address or a request ID.</p>
    </>
  );
}
