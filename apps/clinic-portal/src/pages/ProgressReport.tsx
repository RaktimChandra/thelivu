// A one-to-two page progress report for the patient's case file (GAP G-073), laid
// out to print or save as PDF. It states facts from the app (days trained, minutes,
// levels, accuracy, speed) and leaves the clinical interpretation to the clinician,
// with space to write it. Opening it is audited like any view of the record.
import { useEffect, useMemo, useState } from "react";
import { Link, useParams } from "react-router";
import { api } from "../api/client";
import { MODULES, type Outcomes, type PatientSummary, type Progress, type Session } from "../api/types";
import { pct, secs } from "../lib/format";

export interface ModuleLine { id: string; name: string; domain: string; sessions: number; trials: number; firstLevel: number; lastLevel: number;
  firstAcc: number; lastAcc: number }

/** Per game: the first and last day played in the period, for "where they started, where they are". */
export function moduleLines(p: Progress): ModuleLine[] {
  const by = new Map<string, Progress["modules"]>();
  for (const m of p.modules) by.set(m.module_id, [...(by.get(m.module_id) ?? []), m]);
  return [...by.entries()].map(([id, rows]) => {
    const s = [...rows].sort((a, b) => a.day.localeCompare(b.day));
    const info = MODULES[id];
    return { id, name: info?.name ?? id, domain: info?.domain ?? "", sessions: s.length, trials: s.reduce((n, r) => n + r.trials, 0),
      firstLevel: s[0].level_end, lastLevel: s[s.length - 1].level_end, firstAcc: s[0].accuracy, lastAcc: s[s.length - 1].accuracy };
  }).sort((a, b) => a.domain.localeCompare(b.domain) || a.name.localeCompare(b.name));
}

export default function ProgressReport({ session }: { session: Session }) {
  const { id = "" } = useParams();
  const [days, setDays] = useState(30);
  const [prog, setProg] = useState<Progress | null>(null);
  const [out, setOut] = useState<Outcomes | null>(null);
  const [who, setWho] = useState<PatientSummary | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => { api.patients(session).then((ps) => setWho(ps.find((p) => p.id === id) ?? null)).catch(() => undefined); }, [session, id]);
  useEffect(() => {
    setProg(null);
    Promise.all([api.progress(session, id, days), api.outcomes(session, id)]).then(([p, o]) => { setProg(p); setOut(o); })
      .catch((e) => setErr(e instanceof Error ? e.message : String(e)));
  }, [session, id, days]);
  const lines = useMemo(() => (prog ? moduleLines(prog) : []), [prog]);
  if (err) return <div className="card msg err" role="alert">{err}</div>;
  if (!prog || !out) return <div className="empty">Loading…</div>;
  const played = prog.days.filter((d) => d.trials > 0);
  const minutes = Math.round(prog.days.reduce((n, d) => n + d.minutes, 0));
  const complete = prog.days.filter((d) => d.complete).length;
  // The server lists only days with training; the period is the last `days` days.
  const local = (t: number) => new Date(t).toLocaleDateString("en-CA"); // YYYY-MM-DD in the reader's time zone
  const to = local(Date.now());
  const from = local(Date.now() - (days - 1) * 864e5);
  const half = Math.floor(played.length / 2);
  const mean = (xs: typeof played, f: (d: typeof played[number]) => number | null) => {
    const v = xs.map(f).filter((x): x is number => x != null);
    return v.length ? v.reduce((a, b) => a + b, 0) / v.length : null;
  };
  const accA = mean(played.slice(0, half), (d) => d.accuracy), accB = mean(played.slice(half), (d) => d.accuracy);
  const rtA = mean(played.slice(0, half), (d) => d.rt_median_ms), rtB = mean(played.slice(half), (d) => d.rt_median_ms);
  const now = new Date().toLocaleString("en-IN", { dateStyle: "medium", timeStyle: "short" });
  return (
    <div className="invoice-page">
      <div className="row-btns no-print" style={{ marginBottom: 12 }}>
        <Link to={`/patients/${id}`} className="btn ghost sm">Back to the patient</Link>
        <label>Period<select value={days} onChange={(e) => setDays(Number(e.target.value))}>
          <option value={30}>last 30 days</option><option value={60}>last 60 days</option><option value={90}>last 90 days</option></select></label>
        <button className="btn sm" onClick={() => window.print()}>Print or save as PDF</button>
      </div>
      <article className="card invoice report" aria-label="Progress report">
        <header style={{ display: "flex", justifyContent: "space-between", gap: 16 }}>
          <div><h1 style={{ margin: 0 }}>Thelivu progress report</h1>
            <div><b>{who?.display_name ?? "Patient"}</b> · <span className="mono">{who?.thelivu_id}</span>{who?.clinic_name ? ` · ${who.clinic_name}` : ""}</div></div>
          <div style={{ textAlign: "right" }}><div>{from} to {to}</div><div className="inline">Printed {now} by {session.name}</div></div>
        </header>
        <h2>Attendance</h2>
        <table className="tbl"><tbody>
          <tr><td>Days with training</td><td>{played.length} of {days}</td></tr>
          <tr><td>Days the daily session was completed</td><td>{complete}</td></tr>
          <tr><td>Total training time</td><td>{minutes} minutes{played.length ? ` (about ${Math.round(minutes / played.length)} a training day)` : ""}</td></tr>
          <tr><td>Last training</td><td>{who?.last_active ? new Date(who.last_active).toLocaleDateString("en-IN", { dateStyle: "medium" }) : "–"}</td></tr>
        </tbody></table>
        <h2>Overall performance</h2>
        <table className="tbl"><thead><tr><th /><th>First half of the period</th><th>Second half</th></tr></thead><tbody>
          <tr><td>Accuracy</td><td>{pct(accA)}</td><td>{pct(accB)}</td></tr>
          <tr><td>Typical response time</td><td>{secs(rtA)}</td><td>{secs(rtB)}</td></tr>
        </tbody></table>
        <p className="inline">Accuracy and speed also depend on difficulty: as levels rise, the same accuracy means better performance.</p>
        <h2>Games</h2>
        {lines.length === 0 ? <p>No games played in this period.</p> :
          <table className="tbl"><thead><tr><th>Game</th><th>Area</th><th>Days</th><th>Level (start → now)</th><th>Accuracy (first → last day)</th></tr></thead>
            <tbody>{lines.map((l) => <tr key={l.id}><td>{l.name}</td><td>{l.domain}</td><td>{l.sessions}</td>
              <td>{l.firstLevel} → {l.lastLevel}</td><td>{pct(l.firstAcc)} → {pct(l.lastAcc)}</td></tr>)}</tbody></table>}
        <h2>Comfort and help</h2>
        <table className="tbl"><tbody>
          <tr><td>Hints used</td><td>{out.hints}</td></tr>
          <tr><td>Breaks offered</td><td>{out.break_offers}</td></tr>
          <tr><td>Last comfort check</td><td>{out.readiness_at ? new Date(out.readiness_at).toLocaleDateString("en-IN", { dateStyle: "medium" }) : "–"}</td></tr>
          <tr><td>Open safety alerts</td><td>{who?.open_alerts ?? 0}</td></tr>
        </tbody></table>
        <h2>Clinician's notes</h2>
        <div className="write-here" role="img" aria-label="Space for the clinician's notes" />
        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 24, marginTop: 24 }}>
          <div className="sign-line">Clinician's name and signature</div><div className="sign-line">Date</div>
        </div>
        <p className="inline" style={{ marginTop: 16 }}>Figures come from the Thelivu app as recorded on the patient's phone. Thelivu is a research tool for cognitive training; it is not a diagnostic test. Keep this page with the patient's confidential records.</p>
      </article>
    </div>
  );
}
