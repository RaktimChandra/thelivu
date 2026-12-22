// Service status for clinics (G-185), without signing in: is the service up, and
// what does an outage mean for patients and staff. It asks the service itself every
// minute; there is nothing to configure.
import { useCallback, useEffect, useState } from "react";
import { API } from "../api/client";

type Check = "checking" | "ok" | "slow" | "down";
export interface StatusResult { api: Check; version: string; ms: number }

/** Ask the service whether it is ready (database included), with a time limit. */
export async function checkService(fetcher: typeof fetch = fetch, timeoutMs = 8000): Promise<StatusResult> {
  const started = performance.now();
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), timeoutMs);
  try {
    const ready = await fetcher(`${API}/readyz`, { signal: ctrl.signal, cache: "no-store" });
    const ms = Math.round(performance.now() - started);
    if (!ready.ok) return { api: "down", version: "", ms };
    let version = "";
    try {
      const st = await fetcher(`${API}/v1/app/status`, { signal: ctrl.signal, cache: "no-store" });
      version = ((await st.json()) as { api_version?: string }).api_version ?? "";
    } catch { /* the version is a detail */ }
    return { api: ms > 3000 ? "slow" : "ok", version, ms };
  } catch {
    return { api: "down", version: "", ms: Math.round(performance.now() - started) };
  } finally {
    clearTimeout(timer);
  }
}

const SAY: Record<Check, { pill: string; title: string; text: string }> = {
  checking: { pill: "", title: "Checking…", text: "" },
  ok: { pill: "ok", title: "Everything is working", text: "Patients can sign in and their training is reaching the clinic. Staff can use this portal." },
  slow: { pill: "warn", title: "Working, but slow", text: "The service answered, but slowly. Pages may take longer to open; nothing is lost." },
  down: { pill: "no", title: "The service cannot be reached", text: "Staff cannot sign in to this portal for now, and new results are not reaching the clinic." },
};

export default function Status() {
  const [r, setR] = useState<StatusResult>({ api: "checking", version: "", ms: 0 });
  const [at, setAt] = useState<Date | null>(null);
  const run = useCallback(() => { checkService().then((x) => { setR(x); setAt(new Date()); }); }, []);
  useEffect(() => { run(); const t = setInterval(run, 60_000); return () => clearInterval(t); }, [run]);
  const s = SAY[r.api];
  return (
    <div className="login">
      <main className="card" style={{ width: "min(520px, 92vw)" }}>
        <div className="brand" style={{ padding: 0 }}>
          <img src="./icon.svg" alt="" width={40} height={40} />
          <div><h1 style={{ fontSize: 24 }}>Thelivu</h1><div className="sub" style={{ marginTop: 0 }}>Service status</div></div>
        </div>
        <h2 aria-live="polite" style={{ margin: 0 }}>{s.pill && <span className={`pill ${s.pill}`} style={{ marginRight: 8, verticalAlign: "middle" }}>{r.api === "ok" ? "up" : r.api}</span>}{s.title}</h2>
        {s.text && <p style={{ margin: 0 }}>{s.text}</p>}
        {r.api === "down" && <div className="msg" role="note">
          <b>Patients can keep training.</b> The app works on the phone without the service. Results wait on the phone and are sent on their own once the service is back, so nothing is lost.
          A patient who feels unwell should contact the clinic in the usual way: the app's alert reaches the clinic only once the service is back.
        </div>}
        <div className="sub">{at ? `Checked at ${at.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit" })}; checked again every minute.` : "Checking now."}
          {r.version && ` Service version ${r.version}.`}</div>
        <button className="btn ghost" onClick={run}>Check again</button>
        <a className="linkish" href="./">Back to sign-in</a>
      </main>
    </div>
  );
}
