import { useEffect, useState } from "react";
import { Link } from "react-router";
import { api } from "../api/client";
import type { Alert, ClinicSettings, Session } from "../api/types";
import { ago } from "../lib/format";
import PerfRuleSetting from "../components/PerfRuleSetting";
import { alertWhere } from "../lib/alertWhere";

const KIND: Record<string, string> = {
  not_well: "Not feeling well",
  missed_days: "Stopped playing",
  performance_drop: "Performance drop",
};

/** A clinic admin chooses when a patient who stops training raises an alert (GAP G-063). */
function MissedDaysSetting({ session }: { session: Session }) {
  const [cs, setCs] = useState<ClinicSettings | null>(null);
  const [msg, setMsg] = useState("");
  useEffect(() => { api.clinicSettings(session).then(setCs).catch(() => undefined); }, [session]);
  if (!cs) return null;
  const value = cs.missed_days === null ? "default" : String(cs.missed_days);
  const change = async (v: string) => {
    const days = v === "default" ? null : Number(v);
    try {
      await api.setMissedDays(session, days);
      setCs({ ...cs, missed_days: days });
      setMsg(days === 0 ? "Missed-days alerts are off for your clinic." : `Saved: an alert after ${days ?? cs.default_missed_days} days without training.`);
    } catch (e) { setMsg(e instanceof Error ? e.message : String(e)); }
  };
  return (
    <div className="card" style={{ marginBottom: 12 }}>
      <label className="row-btns" style={{ alignItems: "center" }}>
        <span>Alert us when a patient has not trained for</span>
        <select value={value} onChange={(e) => change(e.target.value)} aria-label="Missed-days alert">
          <option value="default">{cs.default_missed_days ? `${cs.default_missed_days} days (the service's default)` : "the service's default (off)"}</option>
          {[2, 3, 4, 5, 7, 10, 14].map((d) => <option key={d} value={d}>{d} days</option>)}
          <option value="0">never (off)</option>
        </select>
      </label>
      {msg && <div className="msg ok" role="status" style={{ marginTop: 8 }}>{msg}</div>}
    </div>
  );
}

// Open safety alerts. A clinician follows the clinic's safety protocol, then records
// briefly what was done; the alert leaves this list and the note stays in the record.
export default function Alerts({ session }: { session: Session }) {
  const [rows, setRows] = useState<Alert[] | null>(null);
  const [error, setError] = useState("");
  const [open, setOpen] = useState<number | null>(null);
  const [note, setNote] = useState("");
  const [msg, setMsg] = useState("");
  const [total, setTotal] = useState(0);
  const [checked, setChecked] = useState<Date | null>(null);
  const load = () => api.alertPage(session).then((r) => { setRows(r.alerts); setTotal(r.open_total); setChecked(new Date()); setError(""); })
    .catch((e) => setError(String(e.message ?? e)));
  const older = () => rows && rows.length > 0 && api.alertPage(session, rows[rows.length - 1].id)
    .then((r) => setRows([...rows, ...r.alerts.filter((a) => !rows.some((x) => x.id === a.id))])).catch((e) => setError(String(e.message ?? e)));
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps
  // New alerts appear without a reload (GAP G-096): every minute while the page is in
  // view and no follow-up is being written.
  useEffect(() => {
    const t = setInterval(() => { if (document.visibilityState === "visible" && open === null) load(); }, 60_000);
    return () => clearInterval(t);
  }, [session, open]); // eslint-disable-line react-hooks/exhaustive-deps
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
      <div className="head"><div><h1>Safety alerts</h1><div className="sub">Raised when a patient taps "I'm not feeling well", stops playing for several days, or (if your clinic switched it on) their results drop. Follow your clinic's safety protocol, then record what was done. An alert left open for a day is emailed to your clinic's administrators, and after two days to the service owner.</div></div></div>
      {error && <div className="card msg err">{error}</div>}
      {session.role === "clinic_admin" && <MissedDaysSetting session={session} />}
      {session.role === "clinic_admin" && <PerfRuleSetting session={session} />}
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
                <td>{alertWhere(a.context)}</td>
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
      {rows && total > rows.length && <div className="row-btns" style={{ marginTop: 12, alignItems: "center" }}>
        <span className="sub">Showing {rows.length} of {total} open alerts.</span>
        <button className="btn ghost sm" onClick={older}>Show older</button></div>}
      {checked && <p className="sub" style={{ marginTop: 12 }} aria-live="off">Checked for new alerts at {checked.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit" })}; this page checks again every minute.</p>}
    </>
  );
}

export { alertWhere };
