// Data quality (GAP G-068): what the study team should look at before analysis.
// Uploads are checked one by one already; this looks across them.
import { useEffect, useState } from "react";
import { can } from "../lib/roles";
import { call } from "../api/client";
import type { Session } from "../api/types";

type Day = { clinic_id: string; clinic_name: string; day: string; trials: number; fast: number; clock_corrected: number; overlapping_sessions: number; patients_over_600: number };

export default function DataQuality({ session }: { session: Session }) {
  const [rows, setRows] = useState<Day[] | null>(null);
  const [err, setErr] = useState("");
  const [days, setDays] = useState(30);
  useEffect(() => {
    if (session.demo) { setRows([]); return; }
    setRows(null);
    call<{ days_with_findings: Day[] }>(session, "GET", `/v1/data-quality?days=${days}`).then((r) => setRows(r.days_with_findings)).catch((e) => setErr(String(e.message ?? e)));
  }, [session, days]);
  const owner = can(session.role).ownerSide;
  return (
    <>
      <div className="head"><div><h1>Data quality</h1>
        <div className="sub">Days with something the study team should look at before analysing the data. Nothing here is deleted or changed: these are flags, not corrections.</div></div></div>
      <div className="card" style={{ marginBottom: 16 }}>
        <label>Period<select value={days} onChange={(e) => setDays(Number(e.target.value))}>
          <option value={7}>Last 7 days</option><option value={30}>Last 30 days</option><option value={90}>Last 90 days</option></select></label>
        <ul className="sub" style={{ margin: "10px 0 0" }}>
          <li><b>Too fast:</b> correct answers in under 150 ms, faster than a person can react. Reaction-time results already leave them out.</li>
          <li><b>Clock corrected:</b> the phone's clock was off by over an hour; the time was corrected using the server's clock.</li>
          <li><b>Overlapping sessions:</b> the same patient in two sessions at once: two phones, or one phone shared and signed in wrongly.</li>
          <li><b>Over 600 answers:</b> patients with more than 600 scored answers in a day, far beyond a 30-minute session.</li>
        </ul>
      </div>
      {err && <div className="msg err" role="alert">{err}</div>}
      <div className="card" style={{ padding: 0 }}>
        <table>
          <thead><tr><th>Day</th>{owner && <th>Clinic</th>}<th>Answers</th><th>Too fast</th><th>Clock corrected</th><th>Overlapping sessions</th><th>Over 600 answers</th></tr></thead>
          <tbody>{(rows ?? []).map((r, i) => (
            <tr key={i}><td>{r.day}</td>{owner && <td>{r.clinic_name}</td>}<td>{r.trials}</td><td>{r.fast || "–"}</td><td>{r.clock_corrected || "–"}</td>
              <td>{r.overlapping_sessions || "–"}</td><td>{r.patients_over_600 || "–"}</td></tr>
          ))}</tbody>
        </table>
        {rows && rows.length === 0 && <div className="empty">Nothing to look at in this period.</div>}
        {!rows && !err && <div className="empty">Loading…</div>}
      </div>
    </>
  );
}
