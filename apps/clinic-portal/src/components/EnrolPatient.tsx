// Enrol a patient (R1): the server builds the Thelivu ID from name + date of birth
// (only the birth year is stored). The clinician chooses a 4-6 digit PIN with the
// patient and hands over a printed card. The PIN is shown once, here, and is never
// stored in the portal.
import { useEffect, useState } from "react";
import { launchApi } from "../api/launch";
import { api, ApiError } from "../api/client";
import type { NewPatient, Session, SimilarPatient } from "../api/types";

const EMPTY: NewPatient = { display_name: "", date_of_birth: "", sex: "undisclosed", language: "ta", study_arm: "none", pin: "", guardian_name: "", guardian_relation: "", guardian_consent: false };

/** Completed years on today's date. */

/** The card's instruction in the patient's own language (the app's own words for the
 *  session length; to be checked by a native speaker with the rest). */
export const CARD_LINE: Record<string, string> = {
  ta: "Thelivu செயலியைத் திறந்து, தமிழைத் தேர்ந்தெடுத்து, இந்த ID மற்றும் PIN-ஐக் கொண்டு உள்நுழையுங்கள். தினமும் சுமார் 45 நிமிடங்கள் பயிற்சி செய்யுங்கள்; எப்போது வேண்டுமானாலும் ஓய்வெடுக்கலாம்.",
  hi: "Thelivu ऐप खोलें, हिन्दी चुनें, और इस ID और PIN से साइन इन करें। रोज़ लगभग 45 मिनट अभ्यास करें; जब चाहें आराम कर लें।",
};

export function ageToday(dob: string, now = new Date()): number {
  const [y, m, d] = dob.split("-").map(Number);
  if (!y || !m || !d) return 99;
  let age = now.getFullYear() - y;
  if (now.getMonth() + 1 < m || (now.getMonth() + 1 === m && now.getDate() < d)) age--;
  return age;
}

// onEnrolled: the patient exists now, so the list behind the hand-over card can show them.
export function EnrolPatient({ session, onDone, onEnrolled }: { session: Session; onDone: () => void; onEnrolled?: () => void }) {
  const [f, setF] = useState<NewPatient>(EMPTY);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const [made, setMade] = useState<{ name: string; tid: string; pin: string; lang: string } | null>(null);
  const [canArm, setCanArm] = useState(false);
  const [dups, setDups] = useState<SimilarPatient[] | null>(null);
  useEffect(() => { launchApi.access(session).then((a) => setCanArm(a.study_arm)).catch(() => setCanArm(false)); }, [session]);
  const minor = !!f.date_of_birth && ageToday(f.date_of_birth) < 18;
  const set = (k: keyof NewPatient) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });

  const submit = async (e: React.FormEvent, confirm = false) => {
    e.preventDefault();
    setErr("");
    if (!confirm) setDups(null);
    if (!/^\d{4,6}$/.test(f.pin)) return setErr("The PIN is 4 to 6 digits.");
    if (/^(\d)\1+$/.test(f.pin) || "0123456789".includes(f.pin) || "9876543210".includes(f.pin))
      return setErr("Please choose a PIN that is not all the same digit or a simple run like 1234.");
    if (minor && (!f.guardian_name?.trim() || !f.guardian_relation?.trim() || !f.guardian_consent))
      return setErr("This patient is under 18. Enter the parent's or guardian's name and relationship, and confirm they consented.");
    setBusy(true);
    try {
      const { guardian_name, guardian_relation, guardian_consent, ...base } = f;
      const r = await api.enrol(session, { ...base, display_name: f.display_name.trim(), ...(canArm ? {} : { study_arm: "none" as const }),
        ...(minor ? { guardian_name: guardian_name?.trim(), guardian_relation: guardian_relation?.trim(), guardian_consent } : {}),
        ...(confirm ? { confirm_duplicate: true } : {}) });
      setMade({ name: f.display_name.trim(), tid: r.thelivu_id, pin: f.pin, lang: f.language });
      onEnrolled?.();
      setF(EMPTY);
      setDups(null);
    } catch (e2) {
      if (e2 instanceof ApiError && e2.code === "possible_duplicate") {
        setDups((e2.body.matches as SimilarPatient[]) ?? []);
        return;
      }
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
          <div className="sub">Open the Thelivu app, choose {made.lang === "ta" ? "தமிழ்" : made.lang === "hi" ? "हिन्दी" : "English"}, and sign in with this ID and PIN. Practise for about 45 minutes a day; rest whenever you like.</div>
          {CARD_LINE[made.lang] && <div className="sub" lang={made.lang} style={{ marginTop: 4 }}>{CARD_LINE[made.lang]}</div>}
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
        {canArm && <label>Study arm<select value={f.study_arm} onChange={set("study_arm")}>
          <option value="none">Not in the study</option><option value="intervention">Intervention</option><option value="control">Control</option>
        </select></label>}
        {minor && <>
          <label>Parent or guardian's name<input value={f.guardian_name} onChange={set("guardian_name")} required minLength={2} maxLength={120} /></label>
          <label>Relationship<input value={f.guardian_relation} onChange={set("guardian_relation")} required minLength={2} maxLength={60} placeholder="mother, father, legal guardian" /></label>
          <label className="check" style={{ gridColumn: "1 / -1" }}><input type="checkbox" checked={!!f.guardian_consent}
            onChange={(e) => setF({ ...f, guardian_consent: e.target.checked })} /> The patient is under 18. Their parent or lawful guardian has given consent, recorded on the signed form.</label>
        </>}
        {/* No pattern attribute: the browser's own message ("match the requested format")
            would block ours, which says what is wrong. */}
        <label>PIN (chosen with the patient)<input value={f.pin} onChange={set("pin")} inputMode="numeric" maxLength={6} required autoComplete="off"
          aria-describedby="pin-rule" /><span id="pin-rule" className="field-note">4 to 6 digits, easy for them to remember; not 1234 or 1111.</span></label>
      </div>
      {dups && <div className="card review" role="alert" style={{ marginTop: 14 }}>
        <b>This may be someone already enrolled.</b> Same name and birth year:
        <ul>{dups.map((d) => <li key={d.thelivu_id}><span className="mono">{d.thelivu_id}</span> · {d.display_name} · {d.status}, enrolled {d.enrolled_at.slice(0, 10)}</li>)}</ul>
        <div className="sub">If it is the same person, close this and open their page instead: a second account splits their progress in two.</div>
        <button type="button" className="btn ghost sm" style={{ marginTop: 8 }} onClick={(e) => submit(e, true)}>It is a different person: enrol</button>
      </div>}
      <div style={{ marginTop: 14, display: "flex", gap: 10, alignItems: "center" }}>
        <button className="btn" disabled={busy}>{busy ? "Enrolling…" : "Enrol"}</button>
        <button type="button" className="btn ghost" onClick={onDone}>Cancel</button>
        {err && <span className="msg err" role="alert">{err}</span>}
      </div>
    </form>
  );
}
