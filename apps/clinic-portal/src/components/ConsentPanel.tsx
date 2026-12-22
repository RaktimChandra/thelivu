// Consent per purpose (append-only, audited). "Care" is use by the patient's own
// clinic; research, product improvement and model training decide whether
// de-identified rows may leave the clinic. Withdrawal takes effect at once.
import { useEffect, useState } from "react";
import { api, call } from "../api/client";
import { confirmAction } from "../lib/confirm";
import type { Consent, ConsentPurpose, Session } from "../api/types";

const PURPOSES: { id: ConsentPurpose; name: string; what: string }[] = [
  { id: "care", name: "Care", what: "This clinic uses the data to plan and review the patient's training." },
  { id: "research", name: "Research", what: "De-identified data may be used in the approved study analysis." },
  { id: "product_improvement", name: "Product improvement", what: "De-identified data may be used to improve the app." },
  { id: "model_training", name: "Model training", what: "De-identified data may be used to train models, under the data-sharing agreement." },
];

export function ConsentPanel({ session, patientId }: { session: Session; patientId: string }) {
  const [rows, setRows] = useState<Consent[] | null>(null);
  // Consent is recorded by the patient's own clinic from the signed form; the owner reads it.
  const canRecord = session.role === "clinic_admin" || session.role === "clinician";
  // The version printed on the clinic's own signed form; never a built-in guess,
  // since each clinic and study has its own. Starts from this patient's last record.
  const [version, setVersion] = useState("");
  // ICMR 2017: a legally authorised representative signs when the patient cannot
  // consent; an impartial witness attends when the person cannot read.
  const [givenBy, setGivenBy] = useState<"participant" | "representative">("participant");
  const [rep, setRep] = useState("");
  const [witness, setWitness] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const load = () => api.consents(session, patientId).then((r) => {
    setRows(r);
    const last = [...r].sort((a, b) => b.recorded_at.localeCompare(a.recorded_at))[0];
    if (last) setVersion((v) => v || last.version);
  }).catch((e) => setMsg({ ok: false, text: String(e.message ?? e) }));
  useEffect(() => { load(); }, [session, patientId]); // eslint-disable-line react-hooks/exhaustive-deps
  // Research exports that already held this patient's pseudonymised data (GAP G-115).
  const [exports, setExports] = useState<{ id: number; at: string; purpose: string; recipient: string }[]>([]);
  useEffect(() => {
    if (session.demo) return;
    call<{ exports: { id: number; at: string; purpose: string; recipient: string }[] }>(session, "GET", `/v1/patients/${patientId}/research-exports`)
      .then((r) => setExports(r.exports)).catch(() => setExports([]));
  }, [session, patientId]);

  const current = (p: ConsentPurpose) => rows?.find((r) => r.purpose === p);
  const record = async (purpose: ConsentPurpose, granted: boolean) => {
    if (!granted && !(await confirmAction("Record that the patient has withdrawn this consent? It applies from now on.", "Record withdrawal"))) return;
    if (!/^[A-Za-z0-9._-]{1,32}$/.test(version.trim())) {
      setMsg({ ok: false, text: "Enter the version printed on the signed consent form (for example, ICF-v2)." });
      return;
    }
    if (granted && givenBy === "representative" && rep.trim().length < 3) {
      setMsg({ ok: false, text: "Enter the representative's name and relationship (for example, Lakshmi, mother)." });
      return;
    }
    try {
      await api.recordConsent(session, patientId, { purpose, granted, version: version.trim(), given_by: givenBy,
        ...(givenBy === "representative" ? { representative: rep.trim() } : {}), ...(witness.trim() ? { witness: witness.trim() } : {}) });
      setMsg({ ok: true, text: `${granted ? "Consent recorded" : "Withdrawal recorded"}: ${PURPOSES.find((x) => x.id === purpose)?.name}.` });
      load();
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };

  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="consent-h">
      <h2 id="consent-h">Consent</h2>
      <p className="sub">Record what the patient agreed to on the signed form. Every change is kept and audited; the latest entry for each purpose is in force.</p>
      {canRecord && <>
      <label className="inline">Consent form version
        <input value={version} onChange={(e) => setVersion(e.target.value)} pattern="[A-Za-z0-9._\-]{1,32}" maxLength={32} placeholder="as printed, e.g. ICF-v2" style={{ width: 200, marginLeft: 8 }} />
      </label>
      <div style={{ display: "flex", gap: 16, flexWrap: "wrap", marginTop: 10, alignItems: "center" }}>
        <label className="inline">Signed by
          <select value={givenBy} onChange={(e) => setGivenBy(e.target.value as "participant")} style={{ marginLeft: 8 }}>
            <option value="participant">the patient</option>
            <option value="representative">a legal representative</option>
          </select>
        </label>
        {givenBy === "representative" && (
          <label className="inline">Name and relationship
            <input value={rep} onChange={(e) => setRep(e.target.value)} maxLength={120} placeholder="e.g. Lakshmi, mother" style={{ width: 200, marginLeft: 8 }} />
          </label>
        )}
        <label className="inline">Impartial witness (if the signer cannot read)
          <input value={witness} onChange={(e) => setWitness(e.target.value)} maxLength={120} style={{ width: 180, marginLeft: 8 }} />
        </label>
      </div>
      </>}
      <table className="tbl" style={{ marginTop: 12 }}>
        <thead><tr><th>Purpose</th><th>Status</th><th>Since</th><th /></tr></thead>
        <tbody>
          {PURPOSES.map((p) => {
            const c = current(p.id);
            return (
              <tr key={p.id}>
                <td><b>{p.name}</b><div className="sub">{p.what}</div></td>
                <td>{!c ? <span className="pill no">not recorded</span> : c.granted ? <span className="pill ok">granted</span> : <span className="pill warn">withdrawn</span>}</td>
                <td className="sub">{c ? <>
                  {new Date(c.recorded_at).toLocaleDateString("en-IN")} · {c.version}
                  {c.method === "app" && <div>chosen by the patient in the app</div>}
                  {c.given_by === "representative" && <div>by {c.representative}</div>}
                  {c.witness && <div>witness: {c.witness}</div>}
                </> : "—"}</td>
                <td style={{ textAlign: "right", whiteSpace: "nowrap" }}>
                  {!canRecord ? null : c?.granted
                    ? <button type="button" className="btn ghost sm" onClick={() => record(p.id, false)}>Record withdrawal</button>
                    : <button type="button" className="btn sm" onClick={() => record(p.id, true)}>Record consent</button>}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
      {exports.length > 0 && <div className="sub" style={{ marginTop: 10 }}>
        <b>Already shared for research (pseudonymised):</b> {exports.map((e) => `${e.purpose.replace("_", " ")} to ${e.recipient} on ${e.at.slice(0, 10)}`).join("; ")}.
        If the patient withdraws consent, tell these recipients to delete their data, as the data-sharing agreement requires.</div>}
    </section>
  );
}
