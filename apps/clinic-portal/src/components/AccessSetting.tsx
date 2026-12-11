// Need-to-know access for the whole clinic (GAP G-075), on the Staff page.
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { confirmAction } from "../lib/confirm";
import type { Session } from "../api/types";

export function AccessSetting({ session }: { session: Session }) {
  const [on, setOn] = useState<boolean | null>(null);
  const [msg, setMsg] = useState("");
  useEffect(() => {
    if (session.role === "clinic_admin") api.clinicAccess(session).then(setOn).catch(() => setOn(null));
  }, [session]);
  if (on === null || session.role !== "clinic_admin") return null;
  const flip = async () => {
    const next = !on;
    const text = next
      ? "Each clinician will then see only the patients assigned to them on each patient's page (Care team) and the patients they enrolled. Assign patients first, or clinicians will find empty lists. Switch on?"
      : "Every clinician will see every patient of your clinic again. Switch off?";
    if (!(await confirmAction(text, next ? "Switch on" : "Switch off"))) return;
    try { await api.setClinicAccess(session, next); setOn(next); setMsg(next ? "Clinicians now see only their assigned patients." : "Every clinician sees every patient again."); }
    catch (e) { setMsg(e instanceof Error ? e.message : String(e)); }
  };
  return (
    <div className="card" style={{ marginBottom: 16 }}>
      <div className="row-btns" style={{ alignItems: "center", justifyContent: "space-between" }}>
        <div><b>Need-to-know access</b> · {on ? "on" : "off"}
          <div className="sub">{on ? "Clinicians see only the patients assigned to them and those they enrolled. Administrators see everyone."
            : "Every clinician sees every patient of the clinic. Larger clinics usually switch this on."}</div></div>
        <button className="btn ghost sm" onClick={flip}>{on ? "Switch off" : "Switch on"}</button>
      </div>
      {msg && <div className="msg ok" role="status">{msg}</div>}
    </div>
  );
}
