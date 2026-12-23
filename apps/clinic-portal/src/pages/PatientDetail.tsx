import { FormEvent, useEffect, useMemo, useState } from "react";
import { AXIS, C } from "../lib/chart";
import { can } from "../lib/roles";
import { Link, useParams } from "react-router";
import { Bar, BarChart, CartesianGrid, Legend, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { api, ApiError } from "../api/client";
import { MODULES, MODULE_IDS, type Override, type PatientSummary, type Progress, type Session } from "../api/types";
import { Stat } from "../components/Stat";
import { OutcomesPanel } from "../components/OutcomesPanel";
import { ConsentPanel } from "../components/ConsentPanel";
import { AccountPanel } from "../components/AccountPanel";
import { CareTeamPanel } from "../components/CareTeamPanel";
import { MovePatient } from "../components/MovePatient";
import { ActivityPanel } from "../components/ActivityPanel";
import { overrideProblem, pct, secs, shortDay } from "../lib/format";


export default function PatientDetail({ session }: { session: Session }) {
  const { id = "" } = useParams();
  const [days, setDays] = useState(30);
  const [prog, setProg] = useState<Progress | null>(null);
  const [who, setWho] = useState<PatientSummary | null>(null);
  const [mod, setMod] = useState("");
  const [error, setError] = useState("");
  const [missing, setMissing] = useState(false);
  const [rev, setRev] = useState(0);
  useEffect(() => {
    api.patients(session).then((ps) => setWho(ps.find((p) => p.id === id) ?? null)).catch(() => undefined);
  }, [session, id, rev]);
  useEffect(() => {
    setProg(null);
    setMissing(false);
    api.progress(session, id, days).then(setProg).catch((e) => {
      // 404: not one of this person's patients (another clinic's, or erased). Said plainly, not as an error.
      if (e instanceof ApiError && e.status === 404) setMissing(true);
      else setError(String(e.message ?? e));
    });
  }, [session, id, days]);

  const daily = useMemo(() => (prog?.days ?? []).map((d) => ({
    ...d, label: shortDay(d.day), acc: d.accuracy == null ? null : Math.round(d.accuracy * 100),
    rt: d.rt_median_ms == null ? null : +(d.rt_median_ms / 1000).toFixed(2),
  })), [prog]);
  const perMod = useMemo(() => (prog?.modules ?? []).filter((m) => m.module_id === (mod || prog?.modules[0]?.module_id)).map((m) => ({
    label: shortDay(m.day), level: m.level_end, acc: Math.round(m.accuracy * 100),
    rt: m.rt_median_ms == null ? null : +(m.rt_median_ms / 1000).toFixed(2),
  })), [prog, mod]);

  if (missing) return (
    <div className="card" role="region" aria-labelledby="missing-h">
      <h1 id="missing-h">Patient not found</h1>
      <p className="sub">There is no patient with this link among the patients you can see. They may be at another clinic, or their record was erased.</p>
      <Link className="btn" to="/patients">Back to patients</Link>
    </div>
  );
  if (error) return (
    <div className="card msg err" role="alert">Could not load this patient's progress: {error} <Link to="/patients">Back to patients</Link></div>
  );
  if (!prog) return <div className="empty">Loading…</div>;
  const d = prog.days;
  const sum = (f: (x: typeof d[number]) => number) => d.reduce((a, x) => a + f(x), 0);
  const first = d.slice(0, 5), last = d.slice(-5);
  const avg = (xs: typeof d, f: (x: typeof d[number]) => number | null) => {
    const v = xs.map(f).filter((x): x is number => x != null);
    return v.length ? v.reduce((a, b) => a + b, 0) / v.length : null;
  };
  const rtFirst = avg(first, (x) => x.rt_median_ms), rtLast = avg(last, (x) => x.rt_median_ms);
  const modsSeen = MODULE_IDS.filter((m) => prog.modules.some((x) => x.module_id === m));
  const shownMod = modsSeen.includes(mod) ? mod : modsSeen[0] ?? "";

  return (
    <>
      <div className="head">
        <div>
          <div className="sub" style={{ marginBottom: 6 }}><Link to="/patients">Patients</Link> / {who?.display_name ?? "Patient"}{can(session.role).ownerSide && who?.clinic_name ? ` · ${who.clinic_name}` : ""}</div>
          <h1>{who?.display_name ?? "Patient"} <span className="mono" style={{ fontSize: 15, color: "#4f625d" }}>{who?.thelivu_id}</span></h1>
        </div>
        <div className="row-btns">
          <div className="tabs" role="group" aria-label="Period">
            {[14, 30, 90].map((n) => <button key={n} className={n === days ? "on" : ""} onClick={() => setDays(n)}>{n} days</button>)}
          </div>
          <Link className="btn ghost sm" to={`/patients/${id}/report`}>Progress report to print</Link>
        </div>
      </div>
      <div className="cards">
        <Stat k="Days trained" v={`${d.length} / ${days}`} n={`${d.filter((x) => x.complete).length} complete days (30 min or 3 games)`} />
        <Stat k="Minutes trained" v={Math.round(sum((x) => x.minutes))} n={`${Math.round(sum((x) => x.minutes) / Math.max(1, d.length))} min per training day`} />
        <Stat k="Accuracy (recent)" v={pct(avg(last, (x) => x.accuracy))} n={`from ${pct(avg(first, (x) => x.accuracy))} at the start`} />
        <Stat k="Typical response time" v={secs(rtLast)} n={rtFirst && rtLast ? `${Math.round((1 - rtLast / rtFirst) * 100)}% faster than at the start` : ""} />
      </div>
      <div className="grid2">
        <div className="card chart-card">
          <h3>Daily training time</h3><p className="sub">Minutes per day (R3, R13). Dark bars are complete days: 30 minutes or 3 games, the same rule the app uses to tell the patient "done".</p>
          <ResponsiveContainer width="100%" height={220}>
            <BarChart data={daily} margin={{ left: -18, right: 8 }}>
              <CartesianGrid stroke={C.line} vertical={false} />
              <XAxis dataKey="label" tick={AXIS} minTickGap={14} /><YAxis tick={AXIS} />
              <Tooltip />
              <Bar dataKey="minutes" name="Minutes" radius={[4, 4, 0, 0]} fill={C.teal} isAnimationActive={false}
                shape={(p: any) => <rect x={p.x} y={p.y} width={p.width} height={p.height} rx={3} fill={p.payload.complete ? C.teal : C.tealSoft} />} />
            </BarChart>
          </ResponsiveContainer>
        </div>
        <div className="card chart-card">
          <h3>Accuracy and response time</h3><p className="sub">All tasks, per day (R15). Block adaptation keeps accuracy around 70–80%.</p>
          <ResponsiveContainer width="100%" height={220}>
            <LineChart data={daily} margin={{ left: -18, right: 0 }}>
              <CartesianGrid stroke={C.line} vertical={false} />
              <XAxis dataKey="label" tick={AXIS} minTickGap={14} />
              <YAxis yAxisId="a" domain={[40, 100]} tick={AXIS} unit="%" />
              <YAxis yAxisId="r" orientation="right" tick={AXIS} unit="s" />
              <Tooltip /><Legend wrapperStyle={{ fontSize: 12 }} />
              <Line yAxisId="a" dataKey="acc" name="Accuracy %" stroke={C.teal} strokeWidth={2.5} dot={false} connectNulls />
              <Line yAxisId="r" dataKey="rt" name="Median RT (s)" stroke={C.turmeric} strokeWidth={2.5} dot={false} connectNulls />
            </LineChart>
          </ResponsiveContainer>
        </div>
        <div className="card chart-card">
          <h3>Errors</h3><p className="sub">Omissions (no answer) and commissions (wrong answer) per day.</p>
          <ResponsiveContainer width="100%" height={220}>
            <BarChart data={daily} margin={{ left: -18, right: 8 }}>
              <CartesianGrid stroke={C.line} vertical={false} />
              <XAxis dataKey="label" tick={AXIS} minTickGap={14} /><YAxis allowDecimals={false} tick={AXIS} />
              <Tooltip /><Legend wrapperStyle={{ fontSize: 12 }} />
              <Bar dataKey="omissions" name="Omissions" stackId="e" fill={C.slate} isAnimationActive={false} />
              <Bar dataKey="commissions" name="Commissions" stackId="e" fill={C.turmeric} isAnimationActive={false} />
            </BarChart>
          </ResponsiveContainer>
        </div>
        <div className="card chart-card">
          <h3>Progression by task</h3><p className="sub">Level at the end of each day (R11). Levels change between blocks, after steady performance.</p>
          <select aria-label="Task" value={shownMod} onChange={(e) => setMod(e.target.value)} style={{ marginBottom: 8 }}>
            {modsSeen.map((m) => <option key={m} value={m}>{MODULES[m].task} {MODULES[m].name}</option>)}
          </select>
          <ResponsiveContainer width="100%" height={180}>
            <LineChart data={perMod} margin={{ left: -18, right: 8 }}>
              <CartesianGrid stroke={C.line} vertical={false} />
              <XAxis dataKey="label" tick={AXIS} minTickGap={14} /><YAxis domain={[1, MODULES[shownMod]?.levels ?? 10]} allowDecimals={false} tick={AXIS} />
              <Tooltip />
              <Line type="stepAfter" dataKey="level" name="Level" stroke={C.night} strokeWidth={2.5} dot={{ r: 3 }} />
            </LineChart>
          </ResponsiveContainer>
        </div>
      </div>
      <OutcomesPanel session={session} patientId={id} />
      <OverrideForm session={session} patientId={id} />
      <ActivityPanel session={session} patientId={id} />
      <ConsentPanel session={session} patientId={id} />
      <CareTeamPanel session={session} patientId={id} />
      {who && <AccountPanel session={session} patient={who} onChanged={() => setRev((n) => n + 1)} />}
      {who && <MovePatient session={session} patient={who} onMoved={() => setRev((n) => n + 1)} />}
    </>
  );
}

function OverrideForm({ session, patientId }: { session: Session; patientId: string }) {
  const [module, setModule] = useState(MODULE_IDS[0]);
  const [o, setO] = useState<Override>({ level: null, locked: false, floor: null, ceiling: null, goal_scale: 1, reason: "" });
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const num = (v: string) => (v === "" ? null : Number(v));
  async function save(e: FormEvent) {
    e.preventDefault();
    const problem = overrideProblem(o);
    if (problem) return setMsg({ ok: false, text: problem });
    try {
      await api.putOverride(session, patientId, module, o);
      setMsg({ ok: true, text: `Saved. It reaches ${MODULES[module].name} on the patient's phone at the next sync.` });
    } catch (err) {
      setMsg({ ok: false, text: err instanceof Error ? err.message : "Could not save." });
    }
  }
  return (
    <form className="card" style={{ marginTop: 16 }} onSubmit={save}>
      <h2>Adjust difficulty</h2>
      <p className="sub" style={{ marginBottom: 14 }}>Each task adapts by itself between blocks: it steps up after two steady blocks at 80% or more, eases after a hard block, and holds when the patient tires. Use this only with a clinical reason (R16); every change is audited.</p>
      <div className="form">
        <label>Game<select value={module} onChange={(e) => setModule(e.target.value)}>
          {MODULE_IDS.map((k) => <option key={k} value={k}>{MODULES[k].task} {MODULES[k].name}</option>)}
        </select></label>
        <label>Set level<input type="number" min={1} max={MODULES[module].levels} value={o.level ?? ""} onChange={(e) => setO({ ...o, level: num(e.target.value) })} /></label>
        <label>Lowest level<input type="number" min={1} max={MODULES[module].levels} value={o.floor ?? ""} onChange={(e) => setO({ ...o, floor: num(e.target.value) })} /></label>
        <label>Highest level<input type="number" min={1} max={MODULES[module].levels} value={o.ceiling ?? ""} onChange={(e) => setO({ ...o, ceiling: num(e.target.value) })} /></label>
        <label>Time goal scale<select value={o.goal_scale ?? 1} onChange={(e) => setO({ ...o, goal_scale: Number(e.target.value) })}>
          {[0.75, 1, 1.25, 1.5, 2].map((v) => <option key={v} value={v}>{v === 1 ? "Standard" : v < 1 ? `${v}× (stricter)` : `${v}× (more time)`}</option>)}
        </select></label>
        <label className="check" style={{ alignSelf: "center" }}><input type="checkbox" checked={o.locked} onChange={(e) => setO({ ...o, locked: e.target.checked })} />Hold at this level</label>
        <label className="wide">Reason (kept in the audit trail)<input value={o.reason} onChange={(e) => setO({ ...o, reason: e.target.value })} placeholder="e.g. Fatigue reported this week; hold level for 7 days" /></label>
      </div>
      <div style={{ marginTop: 14, display: "flex", gap: 10, alignItems: "center" }}>
        <button className="btn">Save change</button>
        {msg && <span className={"msg " + (msg.ok ? "ok" : "err")} role="status">{msg.text}</span>}
      </div>
    </form>
  );
}
