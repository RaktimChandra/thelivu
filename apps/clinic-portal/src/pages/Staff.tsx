// Staff of the clinic (clinic admin) or of every clinic (platform admin). People are
// disabled, never deleted, so the audit trail keeps who did what.
import { AccessSetting } from "../components/AccessSetting";
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { launchApi } from "../api/launch";
import { confirmAction } from "../lib/confirm";
import type { Clinic, Session, Staff as StaffRow, StaffIn } from "../api/types";
import { can, ROLE_LABEL, rolesToGive } from "../lib/roles";

const EMPTY: StaffIn = { email: "", name: "", role: "clinician", password: "", invite: true };
/** What each role may do, shown when choosing it. */
const ROLE_HELP: Record<StaffIn["role"], string> = {
  clinician: "Clinician: sees and looks after patients (all of the clinic's, or only their own if need-to-know is on).",
  clinic_admin: "Clinic admin: everything a clinician does, plus staff, clinic settings, billing and the audit trail.",
  clinic_viewer: "Viewer: sees the clinic's patients, alerts and audit trail but cannot change anything. For a supervisor, auditor or study monitor.",
  clinic_billing: "Clinic billing: sees the clinic's invoices and receipts only, never patient information. For accounts staff.",
  platform_support: "Owner · support: sees every clinic as the owner does, except billing, and cannot change anything.",
  platform_billing: "Owner · billing: issues invoices and records payments for every clinic; never sees patient information.",
};

/** Access reviews flag people who have not signed in for this long (GAP G-099). */
export const IDLE_DAYS = 90;
const DAY = 864e5;

/** Days since the last sign-in, or null if never signed in. */
export function idleDays(s: StaffRow, now = Date.now()): number | null {
  if (!s.last_sign_in_at) return null;
  return Math.floor((now - Date.parse(s.last_sign_in_at)) / DAY);
}

function lastSeen(s: StaffRow): string {
  if (s.invite_pending) return "invited, password not set";
  const d = idleDays(s);
  if (d === null) return "never";
  if (d <= 0) return "today";
  if (d === 1) return "yesterday";
  return `${d} days ago`;
}

/** Active people who should be reviewed: not signed in for IDLE_DAYS, or never since added that long ago. */
export function needsReview(s: StaffRow, now = Date.now()): boolean {
  if (s.disabled) return false;
  const d = idleDays(s, now);
  if (d !== null) return d >= IDLE_DAYS;
  return now - Date.parse(s.created_at) >= IDLE_DAYS * DAY;
}

export default function Staff({ session }: { session: Session }) {
  const [rows, setRows] = useState<StaffRow[] | null>(null);
  const [clinics, setClinics] = useState<Clinic[]>([]);
  const [f, setF] = useState<StaffIn>(EMPTY);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [which, setWhich] = useState("");
  // The owner and support see every clinic's staff; only the owner and clinic admins change anything.
  const platform = can(session.role).ownerSide;
  const manage = session.role === "platform_admin" || session.role === "clinic_admin";
  const ownerSideRole = (r: StaffRow["role"]) => r.startsWith("platform_");
  const load = () => api.staff(session).then((r) => setRows([...r])).catch((e) => setMsg({ ok: false, text: String(e.message ?? e) }));
  useEffect(() => {
    load();
    if (platform) api.clinics(session).then(setClinics).catch(() => undefined);
  }, [session]); // eslint-disable-line react-hooks/exhaustive-deps

  const add = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!f.invite && f.password.length < 12) return setMsg({ ok: false, text: "The first password needs at least 12 characters." });
    try {
      await api.addStaff(session, { ...f, password: f.invite ? "" : f.password, email: f.email.trim(), name: f.name.trim(), clinic_id: platform && !ownerSideRole(f.role) ? f.clinic_id : undefined });
      setMsg({ ok: true, text: f.invite
        ? `An invitation is on its way to ${f.email.trim()}. ${f.name.trim()} chooses their own password with the link, which works for 3 days.`
        : `${f.name} can now sign in with ${f.email} and the first password. Ask them to change it from "My account".` });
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
  const sendLink = async (s: StaffRow) => {
    const what = s.invite_pending ? "a new invitation" : "a link to set a new password";
    if (!(await confirmAction(`Email ${s.name} ${what}? They choose the password themselves; you never see it. Their current sign-ins end when they use the link.`, "Send"))) return;
    try {
      const kind = await api.sendStaffLink(session, s.id);
      setMsg({ ok: true, text: kind === "invite"
        ? `A new invitation is on its way to ${s.email}. It works for 3 days.`
        : `A set-password link is on its way to ${s.email}. It works for 30 minutes, once.` });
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
  // The owner sees every clinic's staff; with many clinics, one at a time.
  const shown = (rows ?? []).filter((s) => !platform || which === "" || (which === "platform" ? !s.clinic_id : s.clinic_id === which));
  const review = (rows ?? []).filter((s) => needsReview(s) && s.id !== session.userId);

  return (
    <>
      <div className="head"><div><h1>Staff</h1><div className="sub">Who can sign in to this portal and what each person may do.</div></div></div>
      <AccessSetting session={session} />
      {review.length > 0 && (
        <div className="card review" role="note" style={{ marginBottom: 16 }}>
          <h2>Access review</h2>
          <p className="sub" style={{ margin: "4px 0 0" }}>
            {review.length === 1 ? "1 person has" : `${review.length} people have`} not signed in for {IDLE_DAYS} days or more: {review.map((s) => s.name).join(", ")}.
            If they have left or no longer need access, disable their account. Accounts nobody uses are a common way in for attackers.
          </p>
        </div>
      )}
      {platform && clinics.length > 0 && (
        <div className="row-btns" style={{ marginBottom: 12, alignItems: "center" }}>
          <label style={{ margin: 0 }}>Show staff of{" "}
            <select value={which} onChange={(e) => setWhich(e.target.value)} style={{ width: "auto", display: "inline-block", marginLeft: 6 }}>
              <option value="">every clinic</option>
              <option value="platform">the owner's team</option>
              {clinics.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </label>
          <span className="sub">{shown.length} of {(rows ?? []).length}</span>
        </div>
      )}
      <div className="card" style={{ padding: 0, marginBottom: 16 }}>
        <table>
          <thead><tr><th>Name</th><th>Email</th><th>Role</th>{platform && <th>Clinic</th>}<th>Two-factor</th>{!platform && <th>Study arms</th>}<th>Last sign-in</th><th>Status</th><th /></tr></thead>
          <tbody>{shown.map((s) => (
            <tr key={s.id}>
              <td><b>{s.name}</b>{s.id === session.userId && <span className="sub"> (you)</span>}</td>
              <td className="mono">{s.email}</td>
              <td>{ROLE_LABEL[s.role]}</td>
              {platform && <td>{clinicName(s.clinic_id)}</td>}
              <td>{s.two_factor ? <span className="pill ok">on</span> : <span className="pill no">off</span>}</td>
              {!platform && <td>{s.disabled || !manage ? (seesArm(s) ? "sees arms" : "blinded") : <button className="btn ghost sm" onClick={() => toggleArm(s)}
                aria-label={`${seesArm(s) ? "Hide" : "Show"} study arms for ${s.name}`}>{seesArm(s) ? "sees arms" : "blinded"}</button>}</td>}
              <td>{s.disabled ? "–" : needsReview(s) ? <span className="pill warn" title={`Not signed in for ${IDLE_DAYS}+ days`}>{lastSeen(s)}</span> : lastSeen(s)}</td>
              <td>{s.disabled ? <span className="pill no">disabled</span> : s.invite_pending ? <span className="pill warn">invited</span> : <span className="pill ok">active</span>}</td>
              <td style={{ textAlign: "right", whiteSpace: "nowrap" }}>{manage && <>
                {!s.disabled && s.id !== session.userId && (platform || s.role !== "platform_admin") &&
                  <button className="btn ghost sm" onClick={() => sendLink(s)} style={{ marginRight: 6 }}
                    aria-label={`${s.invite_pending ? "Resend invitation to" : "Send a set-password link to"} ${s.name}`}>{s.invite_pending ? "Resend invite" : "Send password link"}</button>}
                {!s.disabled && s.two_factor && s.id !== session.userId && (platform || s.role !== "platform_admin") &&
                  <button className="btn ghost sm" onClick={() => reset2fa(s)} style={{ marginRight: 6 }}>Reset two-factor</button>}
                {!s.disabled && s.id !== session.userId && s.role !== "platform_admin" &&
                  <button className="btn ghost sm" onClick={() => disable(s)}>Disable</button>}</>}</td>
            </tr>
          ))}</tbody>
        </table>
        {rows && rows.length === 0 && <div className="empty">No staff yet.</div>}
      </div>
      {manage && <form className="card" onSubmit={add} aria-labelledby="add-staff-h">
        <h2 id="add-staff-h">Add a staff member</h2>
        <div className="form" style={{ marginTop: 10 }}>
          <label>Name<input value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} required minLength={2} maxLength={120} /></label>
          <label>Work email<input type="email" value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} required maxLength={200} autoComplete="off" /></label>
          <label>Role<select value={f.role} onChange={(e) => setF({ ...f, role: e.target.value as StaffIn["role"] })}>
            {rolesToGive(session.role).map((r) => <option key={r} value={r}>{ROLE_LABEL[r]}</option>)}
          </select></label>
          {session.role === "platform_admin" && !ownerSideRole(f.role)
            ? <label>Clinic<select value={f.clinic_id ?? ""} onChange={(e) => setF({ ...f, clinic_id: e.target.value })} required>
                <option value="" disabled>Choose…</option>{clinics.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select></label>
            : <span />}
          <fieldset className="wide choice">
            <legend>How they get their password</legend>
            <label className="inline"><input type="radio" name="how" checked={!!f.invite} onChange={() => setF({ ...f, invite: true, password: "" })} />
              Email them an invitation; they choose their own password (recommended)</label>
            <label className="inline"><input type="radio" name="how" checked={!f.invite} onChange={() => setF({ ...f, invite: false })} />
              I set a first password and give it to them privately</label>
          </fieldset>
          {!f.invite && <label className="wide">First password (12+ characters)<input type="text" value={f.password} onChange={(e) => setF({ ...f, password: e.target.value })} required minLength={12} maxLength={128} autoComplete="new-password" /></label>}
        </div>
        <p className="sub" style={{ margin: "10px 0 0" }}>{ROLE_HELP[f.role]}</p>
        <div style={{ marginTop: 14 }}><button className="btn">{f.invite ? "Send invitation" : "Add"}</button></div>
      </form>}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </>
  );
}
