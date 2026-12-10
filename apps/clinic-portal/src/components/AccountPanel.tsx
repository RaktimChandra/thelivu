// Patient account: status, app language, PIN reset and "sign out all devices".
// Pausing, withdrawing or resetting the PIN ends the patient's current sign-ins on
// the server at once (API migration 0003); every change is audited.
import { useState } from "react";
import { api } from "../api/client";
import { confirmAction } from "../lib/confirm";
import type { PatientPatch, PatientSummary, Session } from "../api/types";

const STATUS_TEXT = {
  active: "Training normally.",
  paused: "Cannot sign in until reactivated (e.g. admission, illness). Data is kept.",
  withdrawn: "Left the programme or study. Cannot sign in. Data is kept as the consent allows.",
  erased: "This patient's identifying data was erased. The record cannot be changed.",
} as const;

export function AccountPanel({ session, patient, onChanged }: { session: Session; patient: PatientSummary; onChanged: () => void }) {
  const [pin, setPin] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const editable = (session.role === "clinic_admin" || session.role === "clinician") && patient.status !== "erased";
  const canErase = (session.role === "clinic_admin" || session.role === "platform_admin") && patient.status === "withdrawn";
  const [mode, setMode] = useState<"identifiers" | "all">("identifiers");
  const [reason, setReason] = useState("");
  const [typed, setTyped] = useState("");
  const erase = async () => {
    if (reason.trim().length < 5) { setMsg({ ok: false, text: "Say why (for example: patient asked in writing on 3 Jan)." }); return; }
    if (typed.trim().toUpperCase() !== patient.thelivu_id) { setMsg({ ok: false, text: `Type the Thelivu ID ${patient.thelivu_id} to confirm.` }); return; }
    const what = mode === "all" ? "their name and details and all their training data" : "their name and details (de-identified study data is kept)";
    if (!(await confirmAction(`Erase ${what}? This cannot be undone. Consent records and the audit trail are kept.`, "Erase"))) return;
    try {
      const r = await api.erase(session, patient.id, mode, reason.trim());
      setMsg({ ok: true, text: `Erased. ${mode === "all" ? `${r.trials_deleted} trials, ${r.events_deleted} events and ${r.sessions_deleted} sessions deleted.` : "Identifying details removed."}` });
      onChanged();
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };

  const run = async (what: string, f: () => Promise<void>, confirmText?: string) => {
    if (confirmText && !(await confirmAction(confirmText))) return;
    try {
      await f();
      setMsg({ ok: true, text: what });
      onChanged();
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };
  const patch = (p: PatientPatch, what: string, confirmText?: string) => run(what, () => api.patchPatient(session, patient.id, p), confirmText);

  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="acct-h">
      <h2 id="acct-h">Account</h2>
      <p className="sub">Status: <b style={{ textTransform: "capitalize" }}>{patient.status}</b>. {STATUS_TEXT[patient.status as keyof typeof STATUS_TEXT] ?? ""}</p>
      {editable && (
        <div className="acct-grid">
          <div>
            <div className="lbl">Status</div>
            <div className="row-btns">
              {patient.status !== "active" && <button className="btn sm" onClick={() => patch({ status: "active" }, "Reactivated. The patient can sign in again.")}>Reactivate</button>}
              {patient.status === "active" && <button className="btn ghost sm" onClick={() => patch({ status: "paused" }, "Paused. Current sign-ins have ended.", "Pause this patient? Their app will be signed out.")}>Pause</button>}
              {patient.status !== "withdrawn" && <button className="btn ghost sm" onClick={() => patch({ status: "withdrawn" }, "Recorded as withdrawn. Current sign-ins have ended.", "Record this patient as withdrawn? Their app will be signed out. Review consent below if they also withdrew consent.")}>Withdraw</button>}
            </div>
          </div>
          <div>
            <div className="lbl">App language</div>
            <select value={patient.language} onChange={(e) => patch({ language: e.target.value as PatientPatch["language"] }, "Language changed; the app picks it up at the next sign-in.")} aria-label="App language">
              <option value="ta">Tamil</option><option value="en">English</option><option value="hi">Hindi</option>
            </select>
            <div className="inline" style={{ marginTop: 6 }}>App version: {patient.app_version ?? "older than 0.3.4, or not signed in yet"}</div>
          </div>
          <form onSubmit={(e) => { e.preventDefault(); if (!/^\d{4,6}$/.test(pin)) { setMsg({ ok: false, text: "The PIN is 4 to 6 digits." }); return; }
            patch({ pin }, `New PIN set: ${pin}. Give it to the patient; their other sign-ins have ended.`); setPin(""); }}>
            <div className="lbl">Forgotten PIN</div>
            <div className="row-btns">
              <input value={pin} onChange={(e) => setPin(e.target.value)} inputMode="numeric" maxLength={6} placeholder="New 4–6 digit PIN" aria-label="New PIN" style={{ width: 170 }} autoComplete="off" />
              <button className="btn ghost sm">Reset PIN</button>
            </div>
          </form>
          <div>
            <div className="lbl">Patient's data (access request)</div>
            <button className="btn ghost sm" onClick={() => run("Download started: everything held about this patient, as a JSON file.", async () => {
              const data = await api.exportPatient(session, patient.id);
              const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }));
              const a = document.createElement("a");
              a.href = url;
              a.download = `thelivu-${patient.thelivu_id}-data.json`;
              a.click();
              setTimeout(() => URL.revokeObjectURL(url), 5000);
            })}>Download all data</button>
          </div>
          <div>
            <div className="lbl">Lost or shared phone</div>
            <button className="btn ghost sm" onClick={() => run("All devices signed out. The patient signs in again with their ID and PIN.", () => api.signOutDevices(session, patient.id), "Sign this patient out on every phone now?")}>Sign out all devices</button>
          </div>
        </div>
      )}
      {canErase && (
        <div className="erase-box" style={{ marginTop: 16, borderTop: "1px solid var(--line)", paddingTop: 12 }}>
          <div className="lbl">Erase this patient's data (right to erasure)</div>
          <p className="sub">Use when the patient asks for erasure or the retention period has ended. Erasure is final.</p>
          <div className="row-btns" style={{ flexWrap: "wrap" }}>
            <select value={mode} onChange={(e) => setMode(e.target.value as "all")} aria-label="What to erase">
              <option value="identifiers">Name and details only (keep de-identified study data)</option>
              <option value="all">Everything, including training data</option>
            </select>
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={300} placeholder="Reason" aria-label="Reason for erasure" style={{ width: 240 }} />
            <input value={typed} onChange={(e) => setTyped(e.target.value)} placeholder={`Type ${patient.thelivu_id}`} aria-label="Type the Thelivu ID to confirm" style={{ width: 170 }} autoComplete="off" />
            <button className="btn ghost sm danger" onClick={erase}>Erase</button>
          </div>
        </div>
      )}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </section>
  );
}
