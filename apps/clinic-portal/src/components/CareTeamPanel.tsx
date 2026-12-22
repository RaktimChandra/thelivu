// Who looks after this patient (GAP G-075). When the clinic has switched on
// "clinicians see only their assigned patients", only the clinicians ticked here
// (and whoever enrolled the patient) can open this record. A clinic admin edits
// the list; clinicians see it.
import { useEffect, useState } from "react";
import { can } from "../lib/roles";
import { api } from "../api/client";
import type { CareTeam, Session } from "../api/types";

export function CareTeamPanel({ session, patientId }: { session: Session; patientId: string }) {
  const [team, setTeam] = useState<CareTeam | null>(null);
  const [picked, setPicked] = useState<string[]>([]);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const admin = session.role === "clinic_admin";
  useEffect(() => {
    api.careTeam(session, patientId).then((t) => { setTeam(t); setPicked(t.clinicians.filter((c) => c.assigned).map((c) => c.id)); }).catch(() => undefined);
  }, [session, patientId]);
  if (!team || can(session.role).ownerSide) return null;
  const save = async () => {
    try { await api.setCareTeam(session, patientId, picked); setMsg({ ok: true, text: "Care team saved." }); }
    catch (e) { setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) }); }
  };
  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="care-h">
      <h2 id="care-h">Care team</h2>
      <p className="sub">{team.assigned_only
        ? "Your clinic shows each patient only to the clinicians looking after them. Only the people ticked here, the person who enrolled this patient and your clinic's administrators can open this record."
        : "Your clinic lets every clinician see every patient. You can still record who looks after this patient; it matters if your clinic switches on need-to-know access (Staff page)."}</p>
      {team.clinicians.length === 0 && <div className="empty">Your clinic has no clinicians yet.</div>}
      <div className="chips" role="group" aria-label="Clinicians looking after this patient">
        {team.clinicians.map((c) => (
          <label key={c.id} className="row-btns" style={{ alignItems: "center", gap: 6 }}>
            <input type="checkbox" disabled={!admin} checked={picked.includes(c.id)}
              onChange={(e) => setPicked(e.target.checked ? [...picked, c.id] : picked.filter((x) => x !== c.id))} />
            {c.name}
          </label>
        ))}
      </div>
      {admin && team.clinicians.length > 0 && <button className="btn sm" onClick={save}>Save care team</button>}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </section>
  );
}
