// Clinic-wide security choices, on the Staff page (clinic admins):
//  - need-to-know access: clinicians see only their assigned patients (GAP G-075);
//  - two-factor sign-in for every staff member, not only admins (GAP G-107).
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { confirmAction } from "../lib/confirm";
import type { Session } from "../api/types";

type Sec = { assigned_only: boolean; require_2fa: boolean; require_2fa_service_wide?: boolean };

export function AccessSetting({ session }: { session: Session }) {
  const [sec, setSec] = useState<Sec | null>(null);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  useEffect(() => {
    if (session.role === "clinic_admin") api.clinicSecurity(session).then(setSec).catch(() => setSec(null));
  }, [session]);
  if (!sec || session.role !== "clinic_admin") return null;
  const flip = async (k: "assigned_only" | "require_2fa") => {
    const next = !sec[k];
    const text = k === "assigned_only"
      ? next
        ? "Each clinician will then see only the patients assigned to them on each patient's page (Care team) and the patients they enrolled. Assign patients first, or clinicians will find empty lists. Switch on?"
        : "Every clinician will see every patient of your clinic again. Switch off?"
      : next
        ? "From their next sign-in, every staff member of your clinic must use an authenticator app code. Anyone who has not set one up will be asked to before they can open patient records. Switch on?"
        : "Clinicians will be able to sign in with a password only. Switch off?";
    if (!(await confirmAction(text, next ? "Switch on" : "Switch off"))) return;
    try {
      await api.setClinicSecurity(session, { [k]: next });
      setSec({ ...sec, [k]: next });
      setMsg({ ok: true, text: k === "assigned_only"
        ? next ? "Clinicians now see only their assigned patients." : "Every clinician sees every patient again."
        : next ? "Two-factor sign-in is now required of all staff, from their next sign-in." : "Two-factor is again required of administrators only." });
    } catch (e) { setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) }); }
  };
  const row = (k: "assigned_only" | "require_2fa", title: string, on: string, off: string, locked = false) => (
    <div className="row-btns" style={{ alignItems: "center", justifyContent: "space-between", marginBottom: 8 }}>
      <div><b>{title}</b> · {sec[k] ? "on" : "off"}<div className="sub">{sec[k] ? on : off}</div></div>
      {!locked && <button className="btn ghost sm" onClick={() => flip(k)}>{sec[k] ? "Switch off" : "Switch on"}</button>}
    </div>
  );
  return (
    <div className="card" style={{ marginBottom: 16 }}>
      {row("assigned_only", "Need-to-know access", "Clinicians see only the patients assigned to them and those they enrolled. Administrators see everyone.",
        "Every clinician sees every patient of the clinic. Larger clinics usually switch this on.")}
      {row("require_2fa", "Two-factor for all staff", sec.require_2fa_service_wide ? "Required for everyone by the service." : "Every staff member signs in with a password and an authenticator code.",
        "Administrators must use an authenticator code; clinicians may. Switching it on protects patient records if a password leaks.", !!sec.require_2fa_service_wide)}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role={msg.ok ? "status" : "alert"}>{msg.text}</div>}
    </div>
  );
}
