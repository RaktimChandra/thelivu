// App errors (owner only; GAP G-006, G-083). Patients' phones and staff browsers
// report their own errors here, so a broken game or page is found before a
// patient gives up or a clinic phones in. Reports carry no identity: no patient,
// staff member or clinic, and IDs, email addresses, numbers and tokens are
// removed from the text before it is stored.
import { useEffect, useState } from "react";
import { launchApi } from "../api/launch";
import { ago } from "../lib/format";
import type { ClientError, SecurityEvent, Session } from "../api/types";

/** One line for the Overview: null when nothing new. */
export function errorsWarning(list: ClientError[], now = Date.now()): string | null {
  const recent = list.filter((e) => now - Date.parse(e.last_at) < 864e5);
  if (recent.length === 0) return null;
  const n = recent.reduce((a, e) => a + e.count, 0);
  return `${n} error${n === 1 ? "" : "s"} reported by phones or browsers in the last day`;
}

export default function Errors({ session }: { session: Session }) {
  const [days, setDays] = useState(7);
  const [list, setList] = useState<ClientError[] | null>(null);
  const [err, setErr] = useState("");
  const [source, setSource] = useState<"" | "app" | "portal">("");
  const [sec, setSec] = useState<SecurityEvent[]>([]);
  useEffect(() => { launchApi.securityEvents(session, Math.max(days, 7)).then(setSec).catch(() => setSec([])); }, [session, days]);
  useEffect(() => {
    setList(null);
    launchApi.clientErrors(session, days).then(setList).catch((e) => setErr(String(e.message ?? e)));
  }, [session, days]);
  const shown = (list ?? []).filter((e) => !source || e.source === source);
  return (
    <>
      <div className="head"><div><h1>App errors</h1>
        <div className="sub">Errors that patients' phones and staff browsers reported on their own. They carry no names or IDs. A new error after a release usually means something to fix before more people meet it.</div></div></div>
      <div className="card" style={{ display: "flex", gap: 12, alignItems: "end", flexWrap: "wrap", marginBottom: 16 }}>
        <label>Period<select value={days} onChange={(e) => setDays(Number(e.target.value))}>
          <option value={1}>Last day</option><option value={7}>Last 7 days</option><option value={30}>Last 30 days</option><option value={90}>Last 90 days</option>
        </select></label>
        <label>From<select value={source} onChange={(e) => setSource(e.target.value as typeof source)}>
          <option value="">Phones and browsers</option><option value="app">Patients' phones</option><option value="portal">Staff browsers</option>
        </select></label>
      </div>
      {err && <div className="msg err" role="alert">{err}</div>}
      <div className="card" style={{ padding: 0 }}>
        <table>
          <thead><tr><th>Last seen</th><th>From</th><th>Version</th><th>Times</th><th>Where</th><th>Error</th></tr></thead>
          <tbody>{shown.map((e, i) => (
            <tr key={i}>
              <td title={new Date(e.last_at).toLocaleString()}>{ago(e.last_at)}</td>
              <td>{e.source === "app" ? "Phone" : "Browser"}<div className="sub">{e.platform}</div></td>
              <td className="mono">{e.app_version || "–"}</td>
              <td>{e.count}</td>
              <td className="mono" style={{ maxWidth: 260, wordBreak: "break-all" }}>{e.place || "–"}</td>
              <td style={{ maxWidth: 380 }}>{e.message}</td>
            </tr>
          ))}</tbody>
        </table>
        {list && shown.length === 0 && <div className="empty">No errors reported in this period.</div>}
        {!list && !err && <div className="empty">Loading…</div>}
      </div>
      <h2 style={{ marginTop: 24 }}>Sign-in attempts</h2>
      <div className="card" style={{ padding: 0 }}>
        <table>
          <thead><tr><th>Last seen</th><th>What</th><th>From address</th><th>Failed tries</th><th>Accounts tried</th></tr></thead>
          <tbody>{sec.map((e, i) => (
            <tr key={i}><td>{ago(e.last_at)}</td><td>{e.kind === "patient_pin_failures" ? "Wrong patient PINs" : "Wrong staff passwords"}</td>
              <td className="mono">{e.ip}</td><td>{e.failures}</td><td>{e.accounts}</td></tr>
          ))}</tbody>
        </table>
        {sec.length === 0 && <div className="empty">No bursts of failed sign-ins.</div>}
      </div>
      <p className="sub" style={{ marginTop: 8 }}>Listed when one address fails to sign in 30 times within an hour, across any accounts. Many accounts from one address usually means someone guessing PINs or passwords; one account usually means a patient who forgot their PIN. Accounts lock for 15 minutes after 5 failures either way. If the address is not a clinic you know, tell the hosting provider and consider blocking it.</p>
      <p className="sub" style={{ marginTop: 12 }}>A phone sends its errors at its next sync, so an error can appear here up to a few hours after it happened. A crash of the app itself (rather than an error inside it) is not caught yet. Reports are kept for 180 days.</p>
    </>
  );
}
