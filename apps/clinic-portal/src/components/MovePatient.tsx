// The owner moves a patient, with everything recorded about them, to another
// clinic (GAP G-086): when the patient changes hospital or was enrolled at the
// wrong one. Their phone signs in again with the same Thelivu ID and PIN.
import { FormEvent, useEffect, useState } from "react";
import { api } from "../api/client";
import { confirmAction } from "../lib/confirm";
import type { Clinic, PatientSummary, Session } from "../api/types";

export function MovePatient({ session, patient, onMoved }: { session: Session; patient: PatientSummary; onMoved: () => void }) {
  const [clinics, setClinics] = useState<Clinic[]>([]);
  const [to, setTo] = useState("");
  const [why, setWhy] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  // Only the platform admin may list clinics (or move a patient): nobody else asks,
  // so a clinician's patient page makes no request the server would refuse.
  useEffect(() => {
    if (session.role !== "platform_admin") return;
    api.clinics(session).then((c) => setClinics(c.filter((x) => x.status === "active" && x.id !== patient.clinic_id))).catch(() => undefined);
  }, [session, patient.clinic_id]);
  if (session.role !== "platform_admin" || clinics.length === 0) return null;
  const move = async (e: FormEvent) => {
    e.preventDefault();
    const name = clinics.find((c) => c.id === to)?.name ?? "";
    if (!(await confirmAction(`Move this patient and all their records from ${patient.clinic_name} to ${name}? ${patient.clinic_name} will no longer see them, and their phone signs in again.`, "Move patient"))) return;
    try { await api.movePatient(session, patient.id, to, why.trim()); setMsg({ ok: true, text: `Moved to ${name}.` }); onMoved(); }
    catch (err) { setMsg({ ok: false, text: err instanceof Error ? err.message : String(err) }); }
  };
  return (
    <form className="card" style={{ marginTop: 16 }} onSubmit={move} aria-labelledby="move-h">
      <h2 id="move-h">Move to another clinic</h2>
      <div className="row-btns" style={{ alignItems: "flex-end" }}>
        <label>New clinic<select value={to} onChange={(e) => setTo(e.target.value)} required>
          <option value="">Choose…</option>{clinics.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
        </select></label>
        <label style={{ flex: 1 }}>Why (recorded in both clinics' audit trails)<input value={why} onChange={(e) => setWhy(e.target.value)} required minLength={5} maxLength={300} /></label>
        <button className="btn ghost sm">Move</button>
      </div>
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </form>
  );
}
