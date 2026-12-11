// The performance-drop alert rule (GAP G-062). Off until the study team agrees
// what counts as a drop; then a clinic admin enters those numbers here, and the
// service checks every hour. The sentence under the form says in words exactly
// what the numbers will do, so the rule can be checked against the protocol.
import { FormEvent, useEffect, useState } from "react";
import { api } from "../api/client";
import type { PerfRule, PerfRuleState, Session } from "../api/types";

/** The rule in one plain sentence. */
export function describeRule(r: PerfRule): string {
  if (!r.enabled) return "Off: no performance-drop alerts are raised for your clinic.";
  const what = {
    accuracy: `accuracy falls by ${r.drop_pct}% or more of its earlier value`,
    level: `the average difficulty level falls by ${r.level_drop} or more`,
    either: `accuracy falls by ${r.drop_pct}% or more of its earlier value, or the average difficulty level falls by ${r.level_drop} or more`,
  }[r.metric];
  const games = r.min_modules === 1 ? "any one game" : `at least ${r.min_modules} games`;
  return `On: an alert is raised when, in ${games}, ${what}, comparing the last ${r.recent_days} days with the ${r.baseline_days} days before them. ` +
    `A game is only compared when both periods have at least ${r.min_trials} real (not practice) answers. ` +
    `One alert at a time per patient, and not again within ${r.recent_days} days of the last one.`;
}

const FIELDS: { k: keyof PerfRule; label: string; min: number; max: number; step?: number }[] = [
  { k: "recent_days", label: "Recent period (days)", min: 3, max: 30 },
  { k: "baseline_days", label: "Compared with the days before (days)", min: 7, max: 90 },
  { k: "min_trials", label: "Least answers per game in each period", min: 10, max: 500 },
  { k: "drop_pct", label: "Accuracy fall (% of earlier value)", min: 5, max: 80 },
  { k: "level_drop", label: "Level fall (levels)", min: 0.5, max: 10, step: 0.5 },
  { k: "min_modules", label: "Games that must fall", min: 1, max: 10 },
];

export default function PerfRuleSetting({ session }: { session: Session }) {
  const [st, setSt] = useState<PerfRuleState | null>(null);
  const [rule, setRule] = useState<PerfRule | null>(null);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  useEffect(() => { api.perfRule(session).then((x) => { setSt(x); setRule(x.rule); }).catch(() => undefined); }, [session]);
  if (!st || !rule) return null;
  const set = <K extends keyof PerfRule>(k: K, v: PerfRule[K]) => setRule({ ...rule, [k]: v });
  const save = async (e: FormEvent) => {
    e.preventDefault();
    if (rule.baseline_days < rule.recent_days) { setMsg({ ok: false, text: "The earlier period must be at least as long as the recent one." }); return; }
    try {
      await api.setPerfRule(session, rule);
      setSt({ ...st, saved: true, rule });
      setMsg({ ok: true, text: rule.enabled ? "Saved. The service checks every hour." : "Saved. Performance-drop alerts are off." });
    } catch (err) { setMsg({ ok: false, text: err instanceof Error ? err.message : String(err) }); }
  };
  return (
    <details className="card" style={{ marginBottom: 12 }}>
      <summary><b>Performance-drop alert</b> · {st.rule.enabled ? "on" : "off"}{!st.saved && " (not set up)"}</summary>
      <p className="sub">Use the definition agreed in your study protocol. Until it is agreed, leave this off. The starting numbers are only a place to begin, not a clinical recommendation.
        The games adjust their difficulty to keep accuracy steady, so a falling level is often the clearer sign.</p>
      <form onSubmit={save}>
        <label className="row-btns" style={{ alignItems: "center", marginBottom: 8 }}>
          <input type="checkbox" checked={rule.enabled} onChange={(e) => set("enabled", e.target.checked)} /> Raise performance-drop alerts
        </label>
        <label>What counts as a drop
          <select value={rule.metric} onChange={(e) => set("metric", e.target.value as PerfRule["metric"])}>
            <option value="level">Difficulty level falls</option>
            <option value="accuracy">Accuracy falls</option>
            <option value="either">Either</option>
          </select>
        </label>
        <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))", gap: 10, marginTop: 8 }}>
          {FIELDS.map((f) => (
            <label key={f.k}>{f.label}
              <input type="number" min={f.min} max={f.max} step={f.step ?? 1} required value={rule[f.k] as number}
                onChange={(e) => set(f.k, Number(e.target.value) as never)} />
            </label>
          ))}
        </div>
        <p className="sub" aria-live="polite" style={{ marginTop: 10 }}>{describeRule(rule)}</p>
        <div className="row-btns">
          <button className="btn" type="submit">Save rule</button>
          <button className="btn ghost" type="button" onClick={() => setRule({ ...st.default, enabled: rule.enabled })}>Starting numbers</button>
        </div>
      </form>
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status" style={{ marginTop: 8 }}>{msg.text}</div>}
    </details>
  );
}
