import { useEffect, useState } from "react";
import { Link } from "react-router";
import { api } from "../api/client";
import type { Alert, Session } from "../api/types";
import { ago } from "../lib/format";

const KIND: Record<string, string> = {
  not_well: "Not feeling well",
  missed_days: "Stopped playing",
  performance_drop: "Performance drop",
};

// Open safety alerts. A clinician follows the clinic's safety protocol, then records
// briefly what was done; the alert leaves this list and the note stays in the record.
export default function Alerts({ session }: { session: Session }) {
  const [rows, setRows] = useState<Alert[] | null>(null);
  const [error, setError] = useState("");
  const [open, setOpen] = useState<number | null>(null);
  const [note, setNote] = useState("");
  const [msg, setMsg] = useState("");
  const load = () => api.alerts(session).then(setRows).catch((e) => setError(String(e.message ?? e)));
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps
  const canAck = session.role === "clinic_admin" || session.role === "clinician";

  const ack = async (a: Alert) => {
    try {
      await api.ackAlert(session, a.id, note.trim());
      setMsg(`Recorded for ${a.display_name}.`);
      setOpen(null);
      setNote("");
      load();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <>
      <div className="head"><div><h1>Safety alerts</h1><div className="sub">Raised when a patient taps "I'm not feeling well" or stops playing for several days. Follow your clinic's safety protocol, then record what was done. An alert left open for a day is emailed to your clinic's administrators, and after two days to the service owner.</div></div></div>
      {error && <div className="card msg err">{error}</div>}
      {msg && <div className="msg ok" role="status" style={{ marginBottom: 10 }}>{msg}</div>}
      {rows && rows.length === 0 && <div className="card empty">No open alerts.</div>}
      {rows && rows.length > 0 && (
        <div className="card" style={{ padding: 0 }}>
          <table>
            <thead><tr><th>Patient</th><th>Alert</th><th>When</th><th>Where in the app</th><th /></tr></thead>
            <tbody>{rows.map((a) => (
              <tr key={a.id}>
                <td><Link to={`/patients/${a.patient_id}`}><b>{a.display_name}</b></Link></td>
                <td>{KIND[a.kind] ?? a.kind}</td>
                <td>{ago(a.created_at)}{(a.escalation_level ?? 0) > 0 &&
                  <span className="pill warn" style={{ marginLeft: 8 }} title={a.escalation_level === 2 ? "Emailed to the clinic's administrators and to the owner" : "Emailed to the clinic's administrators"}>
                    {a.escalation_level === 2 ? "escalated to owner" : "escalated"}</span>}</td>
                <td className="mono">{a.context || "–"}</td>
                <td style={{ width: "45%" }}>
                  {canAck && open !== a.id && <button className="btn ghost sm" onClick={() => { setOpen(a.id); setNote(""); setMsg(""); }}>Record follow-up</button>}
                  {open === a.id && (
                    <form className="row-btns" onSubmit={(e) => { e.preventDefault(); ack(a); }}>
                      <input autoFocus value={note} onChange={(e) => setNote(e.target.value)} minLength={3} maxLength={300} required
                        placeholder="e.g. Called; resting today, review Friday" aria-label="What was done" style={{ flex: 1, minWidth: 220 }} />
                      <button className="btn sm">Save</button>
                      <button type="button" className="btn ghost sm" onClick={() => setOpen(null)}>Cancel</button>
                    </form>
                  )}
                </td>
              </tr>
            ))}</tbody>
          </table>
        </div>
      )}
    </>
  );
}
