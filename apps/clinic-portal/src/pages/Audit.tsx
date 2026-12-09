// Audit trail: who read or changed what, newest first. Clinic admins see their
// clinic; the platform admin sees all. Rows cannot be edited or deleted.
import { useEffect, useState } from "react";
import { api } from "../api/client";
import type { AuditEntry, Session } from "../api/types";

const WHAT: Record<string, string> = {
  read: "viewed", list: "listed", create: "created", export: "exported the data of", acknowledge: "followed up",
  disable: "disabled", reset_pin: "reset the PIN of", sign_out_devices: "signed out the devices of", change_password: "changed the password of",
  enable_2fa: "turned on two-factor for", reset_2fa: "reset two-factor for",
};
function describe(e: AuditEntry): string {
  const [verb, detail] = e.action.split(":");
  const base = WHAT[verb] ?? verb.replace(/_/g, " ");
  const thing = e.entity.replace(/_/g, " ");
  return detail ? `${base} ${thing} (${detail.replace(/_/g, " ")})` : `${base} ${thing}`;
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
