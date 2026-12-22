// Everything that happened for one patient, newest first: training sessions and
// games, strategy and everyday-practice answers, comfort checks, "not feeling well"
// presses, consent and notice changes, difficulty overrides and staff actions.
import { alertWhere } from "../lib/alertWhere";
import { useEffect, useMemo, useState } from "react";
import { api } from "../api/client";
import { MODULES, type ActivityItem, type Session } from "../api/types";

type Group = "training" | "answers" | "safety" | "consent" | "staff";
const GROUP: Record<ActivityItem["kind"], Group> = {
  session: "training", block: "training", hint: "training", break_offer: "training", readiness: "training",
  strategy_response: "answers", transfer_log: "answers",
  alert: "safety",
  consent: "consent", legal: "consent",
  override: "staff", staff_action: "staff",
};
const GROUP_NAME: Record<Group, string> = { training: "Training", answers: "Strategy & daily life", safety: "Safety", consent: "Consent", staff: "Staff actions" };
const PURPOSE: Record<string, string> = { care: "care", research: "research", product_improvement: "product improvement", model_training: "model training" };

const modName = (id: string | null) => (id ? (MODULES as Record<string, { name: string }>)[id]?.name ?? id : "");
const yesNo = (v: unknown) => (v ? "yes" : "no");

/** An audit action on a patient, in plain words. */
export function staffAction(action: string): string {
  const [verb, arg = ""] = action.split(/:(.*)/s);
  switch (verb) {
    case "create": return "enrolled the patient";
    case "export": return "downloaded all the patient's data";
    case "sign_out_devices": return "signed out all the patient's devices";
    case "reset_pin": return "reset the PIN";
    case "update": return "updated the account";
    case "status": return `set the status to ${arg}`;
    case "override": return `changed the difficulty of ${modName(arg)}`;
    case "consent_granted": return `recorded consent for ${PURPOSE[arg] ?? arg}`;
    case "consent_withdrawn": return `recorded withdrawal of consent for ${PURPOSE[arg] ?? arg}`;
    case "erase": return arg === "all" ? "erased all the patient's data" : "erased the patient's identifying details";
    default: return action.replaceAll("_", " ").replace(":", ": ");
  }
}

export function describe(a: ActivityItem): string {
  const d = a.detail as Record<string, any>;
  switch (a.kind) {
    case "session": return `Training session: ${Math.round(Number(d.minutes ?? 0))} min, ${d.games ?? 0} games${d.complete ? " (complete)" : ""}`;
    case "block": {
      const dec = d.decision?.decision ?? d.decision;
      const lv = d.level_start != null && d.level_end != null && d.level_start !== d.level_end ? `, level ${d.level_start} → ${d.level_end}` : d.level_end != null ? `, level ${d.level_end}` : "";
      return `${modName(a.module_id)}: ${d.accuracy != null ? `${Math.round(Number(d.accuracy) * 100)}% correct` : "played"}${lv}${dec === "stay" && d.fatigue ? " (tired, kept level)" : ""}`;
    }
    case "strategy_response": return `${modName(a.module_id)}: strategy answer "${String(d.answer ?? "").replaceAll("_", " ")}"`;
    case "transfer_log": return `${modName(a.module_id)}: used it in daily life: ${String(d.rating ?? "").replaceAll("_", " ")}`;
    case "readiness": return "Comfort check done (text size, hearing, tapping speed)";
    case "break_offer": return `Offered a break${d.accepted != null ? `: ${d.accepted ? "took it" : "carried on"}` : ""}`;
    case "hint": return `${modName(a.module_id)}: asked for a hint`;
    case "alert": return `Pressed "I'm not feeling well"${d.context ? ` (${alertWhere(String(d.context))})` : ""}${d.acknowledged_at ? ", acknowledged" : ", not yet acknowledged"}`;
    case "consent": return `Consent for ${PURPOSE[d.purpose] ?? d.purpose}: ${d.granted ? "granted" : "withdrawn"} (${d.method === "app" ? "patient's choice in the app" : `form ${d.version}`}${d.given_by === "representative" ? ", by representative" : ""})`;
    case "legal": {
      const c = d.choices as Record<string, boolean> | undefined;
      return `Read the privacy notice v${d.version}${c ? `; research ${yesNo(c.research)}, app improvement ${yesNo(c.product_improvement)}, model training ${yesNo(c.model_training)}` : ""}`;
    }
    case "override": return `${modName(a.module_id)}: difficulty set${d.level != null ? ` to level ${d.level}` : ""}${d.locked ? ", locked" : ""}${d.reason ? ` ("${d.reason}")` : ""}`;
    case "staff_action": return `${d.by ?? "Staff"} ${staffAction(String(d.action ?? ""))}`;
  }
}

export function ActivityPanel({ session, patientId }: { session: Session; patientId: string }) {
  const [days, setDays] = useState(14);
  const [rows, setRows] = useState<ActivityItem[] | null>(null);
  const [err, setErr] = useState("");
  const [off, setOff] = useState<Set<Group>>(new Set());
  useEffect(() => {
    setRows(null);
    api.activity(session, patientId, days).then(setRows).catch((e) => setErr(String(e.message ?? e)));
  }, [session, patientId, days]);
  const shown = useMemo(() => (rows ?? []).filter((a) => !off.has(GROUP[a.kind])), [rows, off]);
  const toggle = (g: Group) => setOff((s) => { const n = new Set(s); if (n.has(g)) n.delete(g); else n.add(g); return n; });

  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="act-h">
      <div style={{ display: "flex", justifyContent: "space-between", gap: 12, flexWrap: "wrap" }}>
        <div><h2 id="act-h" style={{ margin: 0 }}>Activity</h2><p className="sub" style={{ margin: "4px 0 0" }}>Everything recorded for this patient, newest first.</p></div>
        <div className="tabs" role="group" aria-label="Activity period">
          {[7, 14, 30, 90].map((n) => <button key={n} className={n === days ? "on" : ""} onClick={() => setDays(n)}>{n} days</button>)}
        </div>
      </div>
      <div className="chips" role="group" aria-label="Show">
        {(Object.keys(GROUP_NAME) as Group[]).map((g) => (
          <button key={g} aria-pressed={!off.has(g)} onClick={() => toggle(g)}>{GROUP_NAME[g]}</button>
        ))}
      </div>
      {err && <div className="msg err">{err}</div>}
      {!rows && !err && <div className="sub">Loading…</div>}
      {rows && shown.length === 0 && <div className="sub">Nothing recorded in this period.</div>}
      <ul className="timeline" style={{ maxHeight: 460, overflow: "auto" }} tabIndex={0} aria-label="Activity, newest first">
        {shown.map((a, i) => (
          <li key={i}>
            <span className="t">{new Date(a.at).toLocaleString("en-IN", { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" })}</span>
            <span className={`i ${a.kind}`} aria-hidden="true" />
            <span>{describe(a)}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}
