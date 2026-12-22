// Enrol many patients from a spreadsheet (GAP G-085). The clinic saves its list as
// CSV (Excel: File > Save as > CSV) with columns name, date_of_birth, and optionally
// sex, language, study_arm. Every row is checked by the server first; if any row
// needs fixing, nobody is enrolled. Each patient gets a random PIN, shown once on a
// PIN sheet to print and cut into cards.
import { ChangeEvent, useState } from "react";
import { api, ApiError } from "../api/client";
import { isoDate, parseCsv } from "../lib/csv";
import type { BulkResult, BulkRow, Session } from "../api/types";

const LANG: Record<string, string> = { tamil: "ta", ta: "ta", hindi: "hi", hi: "hi", english: "en", en: "en" };
const SEX: Record<string, string> = { f: "female", female: "female", m: "male", male: "male", other: "other", "": "" };

export function toRows(records: Record<string, string>[]): BulkRow[] {
  return records.map((r) => ({
    display_name: r.name ?? r.display_name ?? "",
    date_of_birth: isoDate(r.date_of_birth ?? r.dob ?? ""),
    sex: SEX[(r.sex ?? "").toLowerCase()] ?? (r.sex ?? "").toLowerCase(),
    language: LANG[(r.language ?? "").toLowerCase()] ?? (r.language ?? "").toLowerCase(),
    study_arm: (r.study_arm ?? "").toLowerCase(),
  }));
}

export function BulkEnrol({ session, onDone, onEnrolled }: { session: Session; onDone: () => void; onEnrolled?: () => void }) {
  const [rows, setRows] = useState<BulkRow[]>([]);
  const [problems, setProblems] = useState<{ row: number; problem: string }[]>([]);
  const [dupWarning, setDupWarning] = useState(false);
  const [done, setDone] = useState<BulkResult[] | null>(null);
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const read = async (e: ChangeEvent<HTMLInputElement>) => {
    setProblems([]); setMsg(""); setDupWarning(false);
    const file = e.target.files?.[0];
    if (!file) return;
    const text = await new Promise<string>((ok, fail) => {
      const r = new FileReader();
      r.onload = () => ok(String(r.result ?? ""));
      r.onerror = () => fail(r.error);
      r.readAsText(file);
    });
    const parsed = toRows(parseCsv(text));
    if (parsed.length === 0) setMsg("No rows found. The first row must name the columns: name, date_of_birth.");
    if (parsed.length > 200) setMsg("At most 200 patients at a time: split the file.");
    setRows(parsed.slice(0, 200));
  };
  const send = async (confirm: boolean) => {
    setBusy(true); setMsg("");
    try { setDone(await api.bulkEnrol(session, rows, confirm)); onEnrolled?.(); }
    catch (e) {
      if (e instanceof ApiError && (e.code === "rows_invalid" || e.code === "possible_duplicate")) {
        setProblems((e.body.rows as { row: number; problem: string }[]) ?? []);
        setDupWarning(e.code === "possible_duplicate");
      } else setMsg(e instanceof Error ? e.message : String(e));
    } finally { setBusy(false); }
  };

  if (done) {
    return (
      <section className="card handover" aria-labelledby="pins-h">
        <h2 id="pins-h">PIN sheet: {done.length} patients enrolled</h2>
        <p className="sub no-print">Print this now and cut it into cards, one per patient. The PINs are not shown again; a lost PIN is reset from the patient's page.</p>
        <div className="pin-sheet">{done.map((d) => (
          <div className="handover-card" key={d.thelivu_id}>
            <div className="sub">Thelivu · {d.display_name}</div>
            <div className="big mono">{d.thelivu_id}</div>
            <div>PIN: <b className="mono">{d.pin}</b></div>
          </div>
        ))}</div>
        <div className="no-print" style={{ display: "flex", gap: 10, marginTop: 12 }}>
          <button className="btn" onClick={() => window.print()}>Print PIN sheet</button>
          <button className="btn ghost" onClick={() => { setDone(null); onDone(); }}>Done</button>
        </div>
      </section>
    );
  }
  return (
    <section className="card" aria-labelledby="bulk-h" style={{ marginBottom: 20 }}>
      <h2 id="bulk-h">Enrol from a spreadsheet</h2>
      <p className="sub">Save the list as CSV with a first row naming the columns <span className="mono">name, date_of_birth</span> and, if you like, <span className="mono">sex, language, study_arm</span>. Dates like 17/05/1990 or 1990-05-17. Adults only: enrol anyone under 18 one by one, with their guardian's consent. Up to 200 at a time.</p>
      <label>CSV file<input type="file" accept=".csv,text/csv" onChange={read} /></label>
      {rows.length > 0 && <>
        <div style={{ overflow: "auto", maxHeight: 320, marginTop: 12 }}>
          <table>
            <thead><tr><th>Row</th><th>Name</th><th>Date of birth</th><th>Sex</th><th>Language</th><th>Study arm</th><th>Problem</th></tr></thead>
            <tbody>{rows.map((r, i) => {
              const p = problems.filter((x) => x.row === i + 1).map((x) => x.problem).join("; ");
              return <tr key={i} className={p ? "warn-row" : undefined}><td>{i + 1}</td><td>{r.display_name}</td><td className="mono">{r.date_of_birth || "?"}</td>
                <td>{r.sex}</td><td>{r.language}</td><td>{r.study_arm}</td><td className={p ? "msg err" : undefined}>{p}</td></tr>;
            })}</tbody>
          </table>
        </div>
        {problems.length > 0 && <div className="msg err" role="alert">{dupWarning
          ? `${problems.length} row(s) look like people already enrolled. Nobody was enrolled. Remove them from the file, or enrol anyway if they are different people.`
          : `${problems.length} row(s) need fixing. Nobody was enrolled.`}</div>}
        <div className="row-btns" style={{ marginTop: 12 }}>
          <button className="btn" disabled={busy} onClick={() => send(false)}>{busy ? "Enrolling…" : `Enrol ${rows.length} patients`}</button>
          {dupWarning && <button className="btn ghost" disabled={busy} onClick={() => send(true)}>They are different people: enrol all</button>}
        </div>
      </>}
      {msg && <div className="msg err" role="alert">{msg}</div>}
      <button className="btn ghost sm" style={{ marginTop: 10 }} onClick={onDone}>Cancel</button>
    </section>
  );
}
