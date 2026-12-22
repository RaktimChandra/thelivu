// Subscribing clinics (platform admin). Suspending a clinic signs out its staff and
// patients at once and stops sign-in until it is reactivated; no data is deleted.
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { confirmAction } from "../lib/confirm";
import type { Clinic, ClinicIn, Session } from "../api/types";

const EMPTY: ClinicIn = { name: "", city: "", plan: "trial" };

export default function Clinics({ session }: { session: Session }) {
  const [rows, setRows] = useState<Clinic[] | null>(null);
  // Support staff see the list; only the owner adds, suspends or reactivates.
  const owner = session.role === "platform_admin";
  const [f, setF] = useState<ClinicIn>(EMPTY);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const load = () => api.clinics(session).then((r) => setRows(r.map((c) => ({ ...c })))).catch((e) => setMsg({ ok: false, text: String(e.message ?? e) }));
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps

  const add = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await api.addClinic(session, { ...f, name: f.name.trim(), city: f.city.trim() });
      setMsg({ ok: true, text: `${f.name} added. Next: add its first clinic admin on the Staff page.` });
      setF(EMPTY);
      load();
    } catch (e2) {
      setMsg({ ok: false, text: e2 instanceof Error ? e2.message : String(e2) });
    }
  };
  const setStatus = async (c: Clinic, status: Clinic["status"]) => {
    const text = status === "active" ? `Reactivate ${c.name}?` : `Suspend ${c.name}? Its staff and patients are signed out now and cannot sign in until you reactivate it. No data is deleted.`;
    if (!(await confirmAction(text, status === "active" ? "Reactivate" : "Suspend"))) return;
    try {
      await api.setClinicStatus(session, c.id, status);
      setMsg({ ok: true, text: `${c.name} is ${status}.` });
      load();
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };

  return (
    <>
      <div className="head"><div><h1>Clinics</h1><div className="sub">Subscribing clinics. Each clinic sees only its own patients; you see all of them.</div></div></div>
      <div className="card" style={{ padding: 0, marginBottom: 16 }}>
        <table>
          <thead><tr><th>Clinic</th><th>City</th><th>Plan</th><th>Patients</th><th>Staff</th><th>Status</th><th /></tr></thead>
          <tbody>{(rows ?? []).map((c) => (
            <tr key={c.id}>
              <td><b>{c.name}</b></td><td>{c.city}</td><td style={{ textTransform: "capitalize" }}>{c.plan}</td>
              <td>{c.patients}</td><td>{c.staff}</td>
              <td>{c.status === "active" ? <span className="pill ok">active</span> : <span className="pill no">{c.status}</span>}</td>
              <td style={{ textAlign: "right" }}>{owner && (c.status === "active"
                ? <button className="btn ghost sm" onClick={() => setStatus(c, "suspended")}>Suspend</button>
                : <button className="btn sm" onClick={() => setStatus(c, "active")}>Reactivate</button>)}</td>
            </tr>
          ))}</tbody>
        </table>
      </div>
      {owner && <form className="card" onSubmit={add} aria-labelledby="add-clinic-h">
        <h2 id="add-clinic-h">Add a clinic</h2>
        <div className="form" style={{ marginTop: 10 }}>
          <label>Name<input value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} required minLength={3} maxLength={120} /></label>
          <label>City<input value={f.city} onChange={(e) => setF({ ...f, city: e.target.value })} required minLength={2} maxLength={80} /></label>
          <label>Plan<select value={f.plan} onChange={(e) => setF({ ...f, plan: e.target.value as ClinicIn["plan"] })}>
            <option value="trial">Trial</option><option value="standard">Standard</option><option value="research">Research</option>
          </select></label>
        </div>
        <div style={{ marginTop: 14 }}><button className="btn">Add clinic</button></div>
      </form>}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </>
  );
}
