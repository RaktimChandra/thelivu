// Audit trail: who read or changed what, newest first. Clinic admins see their
// clinic; the platform admin sees all. Rows cannot be edited or deleted.
import { useEffect, useState } from "react";
import { api } from "../api/client";
import type { AuditEntry, Session } from "../api/types";

const KIND: Record<string, string> = {
  patient_notice: "patient privacy notice", clinic_agreement: "clinic agreement", data_processing_agreement: "data processing agreement",
  staff_terms: "staff terms", study_consent: "study consent form",
};
const PURPOSE: Record<string, string> = { care: "care", research: "research", product_improvement: "app improvement", model_training: "model training" };
const words = (x: string) => x.replace(/_/g, " ");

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
    case "create patient": return "enrolled a patient";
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
  }
  return `${words(verb)} ${words(e.entity)}${a ? ` (${words(a)})` : ""}`;
}

export default function Audit({ session }: { session: Session }) {
  const [rows, setRows] = useState<AuditEntry[]>([]);
  const [more, setMore] = useState(true);
  const [error, setError] = useState("");
  const load = (before?: string) => api.audit(session, before)
    .then((r) => { setRows((x) => (before ? [...x, ...r] : r)); setMore(r.length >= 200); })
    .catch((e) => setError(String(e.message ?? e)));
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <>
      <div className="head"><div><h1>Audit trail</h1><div className="sub">Every view and change of patient data, consent, accounts and exports. Entries cannot be edited or deleted.</div></div></div>
      {error && <div className="card msg err">{error}</div>}
      <div className="card" style={{ padding: 0, overflow: "auto" }}>
        <table>
          <thead><tr><th>When</th><th>Who</th><th>Role</th><th>What</th><th>Record</th></tr></thead>
          <tbody>{rows.map((e, i) => (
            <tr key={i}>
              <td style={{ whiteSpace: "nowrap" }}>{new Date(e.at).toLocaleString("en-IN", { dateStyle: "medium", timeStyle: "short" })}</td>
              <td>{e.actor_name ?? <span className="mono">{e.actor_id.slice(0, 8)}</span>}</td>
              <td style={{ textTransform: "capitalize" }}>{e.actor_role.replace("_", " ")}</td>
              <td>{describe(e)}</td>
              <td className="mono">{e.entity_id === "*" ? "all" : e.entity_id.slice(0, 8)}</td>
            </tr>
          ))}</tbody>
        </table>
        {rows.length === 0 && !error && <div className="empty">No entries yet.</div>}
      </div>
      {more && rows.length > 0 && <div style={{ marginTop: 12 }}><button className="btn ghost" onClick={() => load(rows[rows.length - 1].at)}>Show older</button></div>}
    </>
  );
}
