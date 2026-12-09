// Enrol a patient (R1): the server builds the Thelivu ID from name + date of birth
// (only the birth year is stored). The clinician chooses a 4-6 digit PIN with the
// patient and hands over a printed card. The PIN is shown once, here, and is never
// stored in the portal.
import { useState } from "react";
import { api } from "../api/client";
import type { NewPatient, Session } from "../api/types";

const EMPTY: NewPatient = { display_name: "", date_of_birth: "", sex: "undisclosed", language: "ta", study_arm: "intervention", pin: "" };

export function EnrolPatient({ session, onDone }: { session: Session; onDone: () => void }) {
  const [f, setF] = useState<NewPatient>(EMPTY);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const [made, setMade] = useState<{ name: string; tid: string; pin: string; lang: string } | null>(null);
  const set = (k: keyof NewPatient) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErr("");
    if (!/^\d{4,6}$/.test(f.pin)) return setErr("The PIN is 4 to 6 digits.");
    if (/^(\d)\1+$/.test(f.pin) || "0123456789".includes(f.pin) || "9876543210".includes(f.pin))
      return setErr("Please choose a PIN that is not all the same digit or a simple run like 1234.");
    setBusy(true);
    try {
      const r = await api.enrol(session, { ...f, display_name: f.display_name.trim() });
      setMade({ name: f.display_name.trim(), tid: r.thelivu_id, pin: f.pin, lang: f.language });
      setF(EMPTY);
    } catch (e2) {
      setErr(e2 instanceof Error ? e2.message : String(e2));
    } finally {
      setBusy(false);
    }
  };

  if (made) {
    return (
      <section className="card handover" aria-labelledby="handover-h">
        <h2 id="handover-h">Hand-over card</h2>
        <p className="sub no-print">Print this or write it down for the patient now. The PIN is not shown again; if it is lost, reset it from the patient's page.</p>
        <div className="handover-card">
          <div className="sub">Thelivu · {made.name}</div>
          <div className="big mono">{made.tid}</div>
          <div>PIN: <b className="mono">{made.pin}</b></div>
          <div className="sub">Open the Thelivu app, choose {made.lang === "ta" ? "தமிழ்" : made.lang === "hi" ? "हिन्दी" : "English"}, and sign in with this ID and PIN. Train for about 30 minutes a day.</div>
        </div>
        <div className="no-print" style={{ display: "flex", gap: 10, marginTop: 12 }}>
          <button className="btn" onClick={() => window.print()}>Print card</button>
          <button className="btn ghost" onClick={() => { setMade(null); onDone(); }}>Done</button>
        </div>
      </section>
    );
  }

  return (
    <form className="card" onSubmit={submit} aria-labelledby="enrol-h" style={{ marginBottom: 20 }}>
      <h2 id="enrol-h">Enrol a patient</h2>
      <p className="sub" style={{ marginBottom: 12 }}>The Thelivu ID is made from the name and date of birth. Only the birth year is stored. Record consent on the patient's page after enrolment.</p>
      <div className="form">
        <label>Name the patient uses<input value={f.display_name} onChange={set("display_name")} required minLength={2} maxLength={60} autoComplete="off" /></label>
        <label>Date of birth<input type="date" value={f.date_of_birth} onChange={set("date_of_birth")} required max={new Date().toISOString().slice(0, 10)} min="1900-01-01" /></label>
        <label>Sex<select value={f.sex} onChange={set("sex")}>
          <option value="female">Female</option><option value="male">Male</option><option value="other">Other</option><option value="undisclosed">Prefer not to say</option>
        </select></label>
        <label>App language<select value={f.language} onChange={set("language")}>
          <option value="ta">Tamil</option><option value="en">English</option><option value="hi">Hindi</option>
        </select></label>
        <label>Study arm<select value={f.study_arm} onChange={set("study_arm")}>
          <option value="intervention">Intervention</option><option value="control">Control</option><option value="none">Not in the study</option>
        </select></label>
        <label>PIN (chosen with the patient)<input value={f.pin} onChange={set("pin")} inputMode="numeric" pattern="\d{4,6}" maxLength={6} required autoComplete="off" /></label>
      </div>
      <div style={{ marginTop: 14, display: "flex", gap: 10, alignItems: "center" }}>
        <button className="btn" disabled={busy}>{busy ? "Enrolling…" : "Enrol"}</button>
        <button type="button" className="btn ghost" onClick={onDone}>Cancel</button>
        {err && <span className="msg err" role="alert">{err}</span>}
      </div>
    </form>
  );
}
