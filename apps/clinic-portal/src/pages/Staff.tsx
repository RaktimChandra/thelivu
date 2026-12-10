// Staff of the clinic (clinic admin) or of every clinic (platform admin). People are
// disabled, never deleted, so the audit trail keeps who did what.
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { launchApi } from "../api/launch";
import { confirmAction } from "../lib/confirm";
import type { Clinic, Session, Staff as StaffRow, StaffIn } from "../api/types";

const ROLE = { platform_admin: "Platform admin", clinic_admin: "Clinic admin", clinician: "Clinician" } as const;
const EMPTY: StaffIn = { email: "", name: "", role: "clinician", password: "" };

export default function Staff({ session }: { session: Session }) {
  const [rows, setRows] = useState<StaffRow[] | null>(null);
  const [clinics, setClinics] = useState<Clinic[]>([]);
  const [f, setF] = useState<StaffIn>(EMPTY);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const platform = session.role === "platform_admin";
  const load = () => api.staff(session).then((r) => setRows([...r])).catch((e) => setMsg({ ok: false, text: String(e.message ?? e) }));
  useEffect(() => {
    load();
    if (platform) api.clinics(session).then(setClinics).catch(() => undefined);
  }, [session]); // eslint-disable-line react-hooks/exhaustive-deps

  const add = async (e: React.FormEvent) => {
    e.preventDefault();
    if (f.password.length < 12) return setMsg({ ok: false, text: "The first password needs at least 12 characters." });
    try {
      await api.addStaff(session, { ...f, email: f.email.trim(), name: f.name.trim(), clinic_id: platform ? f.clinic_id : undefined });
      setMsg({ ok: true, text: `${f.name} can now sign in with ${f.email} and the first password. Ask them to change it from "My account".` });
      setF(EMPTY);
      load();
    } catch (e2) {
      setMsg({ ok: false, text: e2 instanceof Error ? e2.message : String(e2) });
    }
  };
  const disable = async (s: StaffRow) => {
    if (!(await confirmAction(`Disable ${s.name}? They are signed out at once and cannot sign in again. Their past actions stay in the audit trail.`, "Disable"))) return;
    try {
      await api.disableStaff(session, s.id);
      setMsg({ ok: true, text: `${s.name} is disabled.` });
      load();
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };
  const reset2fa = async (s: StaffRow) => {
    if (!(await confirmAction(`Reset ${s.name}'s two-factor sign-in? Use this when they have lost their phone. They are signed out and set it up again at their next sign-in.`, "Reset"))) return;
    try {
      await api.resetTwoFactor(session, s.id);
      setMsg({ ok: true, text: `${s.name}'s two-factor sign-in was reset.` });
      load();
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };
  // Blinding (study): only staff marked here see and set patients' study arms.
  const [, bump] = useState(0);
  const seesArm = (s: StaffRow) => (session.demo ? launchApi.isDemoUnblinded(s.id) : !!s.unblinded);
  const toggleArm = async (s: StaffRow) => {
    const on = !seesArm(s);
    const text = on ? `Let ${s.name} see and set patients' study arms? Do this only for the study coordinator, never for staff who assess patients.`
      : `Hide study arms from ${s.name}?`;
    if (!(await confirmAction(text, on ? "Show arms" : "Hide arms"))) return;
    try {
      await launchApi.setUnblinded(session, s.id, on);
      setMsg({ ok: true, text: on ? `${s.name} can now see study arms.` : `${s.name} no longer sees study arms.` });
      bump((n) => n + 1);
      load();
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };
  const clinicName = (id: string | null) => (id ? clinics.find((c) => c.id === id)?.name ?? "—" : "Platform");

  return (
    <>
      <div className="head"><div><h1>Staff</h1><div className="sub">Who can sign in to this portal. Clinicians see and manage patients; clinic admins also manage staff.</div></div></div>
      <div className="card" style={{ padding: 0, marginBottom: 16 }}>
        <table>
          <thead><tr><th>Name</th><th>Email</th><th>Role</th>{platform && <th>Clinic</th>}<th>Two-factor</th>{!platform && <th>Study arms</th>}<th>Status</th><th /></tr></thead>
          <tbody>{(rows ?? []).map((s) => (
            <tr key={s.id}>
              <td><b>{s.name}</b>{s.id === session.userId && <span className="sub"> (you)</span>}</td>
              <td className="mono">{s.email}</td>
              <td>{ROLE[s.role]}</td>
              {platform && <td>{clinicName(s.clinic_id)}</td>}
              <td>{s.two_factor ? <span className="pill ok">on</span> : <span className="pill no">off</span>}</td>
              {!platform && <td>{s.disabled ? "–" : <button className="btn ghost sm" onClick={() => toggleArm(s)}
                aria-label={`${seesArm(s) ? "Hide" : "Show"} study arms for ${s.name}`}>{seesArm(s) ? "sees arms" : "blinded"}</button>}</td>}
              <td>{s.disabled ? <span className="pill no">disabled</span> : <span className="pill ok">active</span>}</td>
              <td style={{ textAlign: "right", whiteSpace: "nowrap" }}>
                {!s.disabled && s.two_factor && s.id !== session.userId && (platform || s.role !== "platform_admin") &&
                  <button className="btn ghost sm" onClick={() => reset2fa(s)} style={{ marginRight: 6 }}>Reset two-factor</button>}
                {!s.disabled && s.id !== session.userId && s.role !== "platform_admin" &&
                  <button className="btn ghost sm" onClick={() => disable(s)}>Disable</button>}</td>
            </tr>
          ))}</tbody>
        </table>
        {rows && rows.length === 0 && <div className="empty">No staff yet.</div>}
      </div>
      <form className="card" onSubmit={add} aria-labelledby="add-staff-h">
        <h2 id="add-staff-h">Add a staff member</h2>
        <div className="form" style={{ marginTop: 10 }}>
          <label>Name<input value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} required minLength={2} maxLength={120} /></label>
          <label>Work email<input type="email" value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} required maxLength={200} autoComplete="off" /></label>
          <label>Role<select value={f.role} onChange={(e) => setF({ ...f, role: e.target.value as StaffIn["role"] })}>
            <option value="clinician">Clinician</option><option value="clinic_admin">Clinic admin</option>
          </select></label>
          {platform
            ? <label>Clinic<select value={f.clinic_id ?? ""} onChange={(e) => setF({ ...f, clinic_id: e.target.value })} required>
                <option value="" disabled>Choose…</option>{clinics.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select></label>
            : <span />}
          <label className="wide">First password (12+ characters; give it to them privately)<input type="text" value={f.password} onChange={(e) => setF({ ...f, password: e.target.value })} required minLength={12} maxLength={128} autoComplete="new-password" /></label>
        </div>
        <div style={{ marginTop: 14 }}><button className="btn">Add</button></div>
      </form>
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </>
  );
}
