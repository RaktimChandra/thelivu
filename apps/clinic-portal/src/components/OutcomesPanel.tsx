// The client's three outcomes, shown apart (THL-DES-001 C12, ADR-0009): game
// performance, strategy use and daily-life transfer. Readiness and support signals
// sit in their own tab, so nobody reads a hint count as a game score.
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { MODULES, MODULE_IDS, type Outcomes, type Session } from "../api/types";
import { pct, shortDay } from "../lib/format";

const DECISION: Record<string, string> = {
  up: "Steps up next block", down: "Eases next block", stay: "Stays at this level", locked: "Held by clinic", "": "—",
};
const REASON: Record<string, string> = {
  stable_high_accuracy: "two steady blocks at ≥80%", low_accuracy: "block under 60%", two_blocks_below_floor: "two blocks under 70%",
  fatigue: "tiring near the end", accurate_not_yet_quick: "accurate, not yet quick", consolidating: "consolidating",
  at_ceiling: "top level", not_enough_data: "too few scored trials", clinician_lock: "clinician setting",
};

function Spark({ xs }: { xs: number[] }) {
  if (!xs.length) return null;
  const w = 90, h = 26;
  // 40-100% range so block-to-block changes are visible; the shaded band is the 75-80% target.
  const y = (v: number) => h - ((Math.max(0.4, Math.min(1, v)) - 0.4) / 0.6) * h;
  const pts = xs.map((v, i) => `${(i / Math.max(1, xs.length - 1)) * w},${y(v)}`).join(" ");
  const band = y;
  return (
    <svg width={w} height={h} role="img" aria-label={`accuracy trend ${xs.map((x) => Math.round(x * 100) + "%").join(", ")}`}>
      <rect x={0} y={band(0.8)} width={w} height={band(0.75) - band(0.8)} fill="#e3f1ed" />
      <polyline points={pts} fill="none" stroke="#1e7568" strokeWidth={2} />
    </svg>
  );
}

function Bars({ parts }: { parts: { label: string; n: number; color: string }[] }) {
  const total = parts.reduce((a, p) => a + p.n, 0);
  if (!total) return <span className="sub">—</span>;
  return (
    <div className="stackbar" title={parts.map((p) => `${p.label}: ${p.n}`).join(", ")}>
      {parts.filter((p) => p.n > 0).map((p) => (
        <span key={p.label} style={{ flex: p.n, background: p.color }}>{p.n}</span>
      ))}
    </div>
  );
}

export function OutcomesPanel({ session, patientId }: { session: Session; patientId: string }) {
  const [o, setO] = useState<Outcomes | null>(null);
  const [tab, setTab] = useState<"game" | "strategy" | "transfer" | "readiness">("game");
  const [err, setErr] = useState("");
  useEffect(() => {
    setO(null);
    api.outcomes(session, patientId).then(setO).catch((e) => setErr(String(e.message ?? e)));
  }, [session, patientId]);
  if (err) return <div className="card msg err">Could not load outcomes: {err}</div>;
  if (!o) return <div className="card empty">Loading outcomes…</div>;
  const byId = <T extends { module_id: string }>(xs: T[]) => Object.fromEntries(xs.map((x) => [x.module_id, x])) as Record<string, T>;
  const game = byId(o.game), strat = byId(o.strategy), tr = byId(o.transfer);
  const domains = Array.from(new Set(MODULE_IDS.map((m) => MODULES[m].domain)));
  const r = o.readiness;
  return (
    <div className="card" style={{ marginTop: 16 }}>
      <div className="head" style={{ marginBottom: 8 }}>
        <div>
          <h2>Three outcomes</h2>
          <p className="sub">Game performance, strategy use and daily-life practice are tracked separately, as the study design asks. Training prototypes; not validated assessments.</p>
        </div>
        <div className="tabs" role="tablist" aria-label="Outcome">
          {(["game", "strategy", "transfer", "readiness"] as const).map((t) => (
            <button key={t} role="tab" aria-selected={tab === t} className={tab === t ? "on" : ""} onClick={() => setTab(t)}>
              {{ game: "Game", strategy: "Strategy use", transfer: "Daily life", readiness: "Readiness" }[t]}
            </button>
          ))}
        </div>
      </div>
      {tab === "game" && (
        <table className="tbl">
          <thead><tr><th>Task</th><th>Level</th><th>Blocks</th><th>Last block</th><th>Recent accuracy</th><th>Next</th></tr></thead>
          <tbody>
            {domains.map((dom) => [
              <tr key={dom} className="group"><td colSpan={6}>{dom}</td></tr>,
              ...MODULE_IDS.filter((m) => MODULES[m].domain === dom).map((m) => {
                const g = game[m];
                return (
                  <tr key={m}>
                    <td><b className="task">{MODULES[m].task}</b> {MODULES[m].name}<div className="sub">{MODULES[m].target}</div></td>
                    <td>{g ? `${g.level} / ${MODULES[m].levels}` : <span className="sub">not played</span>}</td>
                    <td>{g?.blocks ?? ""}</td>
                    <td>{g ? pct(g.last_accuracy) : ""}{g && g.fatigue_blocks > 0 && <span className="pill warn" title="Fatigue signal in a block">tiring</span>}</td>
                    <td>{g?.recent_accuracy && <Spark xs={g.recent_accuracy} />}</td>
                    <td>{g ? <>{DECISION[g.last_decision]}<div className="sub">{REASON[g.last_reason] ?? g.last_reason}</div></> : ""}</td>
                  </tr>
                );
              }),
            ])}
          </tbody>
        </table>
      )}
      {tab === "strategy" && (
        <>
          <p className="sub">After each task the patient is asked whether its strategy helped (for example, “Did grouping the items help?”).</p>
          <table className="tbl">
            <thead><tr><th>Task</th><th>Answers</th><th>Helped · a little · not really · other</th></tr></thead>
            <tbody>
              {MODULE_IDS.filter((m) => strat[m]).map((m) => {
                const a = strat[m].answers;
                return (
                  <tr key={m}>
                    <td><b className="task">{MODULES[m].task}</b> {MODULES[m].name}</td>
                    <td>{strat[m].responses}</td>
                    <td><Bars parts={[{ label: "helped", n: a.helped ?? 0, color: "#1e7568" }, { label: "a little", n: a.little ?? 0, color: "#7fb8ab" },
                      { label: "not really", n: a.not_really ?? 0, color: "#4f6585" }, { label: "other", n: a.other ?? 0, color: "#d49a33" }]} /></td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          {!o.strategy.length && <div className="empty">No strategy answers yet.</div>}
        </>
      )}
      {tab === "transfer" && (
        <>
          <p className="sub">Everyday activities the patient chose to try, with their own rating. Optional and self-reported.</p>
          <table className="tbl">
            <thead><tr><th>Task skill</th><th>Times tried</th><th>Easy · OK · hard</th><th>Last</th></tr></thead>
            <tbody>
              {MODULE_IDS.filter((m) => tr[m]).map((m) => {
                const t = tr[m].ratings;
                return (
                  <tr key={m}>
                    <td><b className="task">{MODULES[m].task}</b> {MODULES[m].name}</td>
                    <td>{tr[m].logs}</td>
                    <td><Bars parts={[{ label: "easy", n: t.easy ?? 0, color: "#1e7568" }, { label: "OK", n: t.ok ?? 0, color: "#7fb8ab" }, { label: "hard", n: t.hard ?? 0, color: "#d49a33" }]} /></td>
                    <td>{shortDay(tr[m].last_at.slice(0, 10))}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          {!o.transfer.length && <div className="empty">No daily-life practice logged yet.</div>}
        </>
      )}
      {tab === "readiness" && (
        <div className="cards">
          <div className="stat"><div className="k">Text size</div><div className="v">{r?.text_scale ? `${Math.round(r.text_scale * 100)}%` : "—"}</div><div className="n">from the vision check</div></div>
          <div className="stat"><div className="k">Captions</div><div className="v">{r?.captions ? "On" : "Off"}</div><div className="n">{r?.heard_voice === false ? "did not hear the voice" : "heard the voice"}</div></div>
          <div className="stat"><div className="k">Reading support</div><div className="v">{r?.reading_support ? "On" : "Off"}</div><div className="n">self-rated reading</div></div>
          <div className="stat"><div className="k">Touch speed</div><div className="v">{r?.motor_median_ms ? `${(r.motor_median_ms / 1000).toFixed(2)} s` : "—"}</div><div className="n">time goals ×{r?.motor_factor?.toFixed(2) ?? "1.00"}</div></div>
          <div className="stat"><div className="k">Familiar places</div><div className="v" style={{ fontSize: 15 }}>{r?.familiar ? Object.entries(r.familiar).map(([k, v]) => `${k}: ${v}`).join(" · ") : "—"}</div><div className="n">scenario familiarity</div></div>
          <div className="stat"><div className="k">Support used</div><div className="v">{o.hints} hints</div><div className="n">{o.break_offers} break offers after tiring blocks</div></div>
          <p className="sub" style={{ gridColumn: "1 / -1" }}>Checked {o.readiness_at ? shortDay(o.readiness_at.slice(0, 10)) : "never"}. These settings change how tasks are shown, not what they train.</p>
        </div>
      )}
    </div>
  );
}
