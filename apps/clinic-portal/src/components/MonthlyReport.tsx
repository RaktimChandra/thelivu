// Monthly report for the clinic head (GAP G-074) with cohort adherence (G-089):
// the month's figures on screen, and a one-page PDF to forward. Clinic admin: own
// clinic; owner: the clinic chosen.
import { useEffect, useState } from "react";
import { can } from "../lib/roles";
import { API, ApiError, call } from "../api/client";
import type { Session } from "../api/types";

type Ratio = { eligible: number; active: number };
type Monthly = {
  clinic: string; month: string; patients_active: number; patients_enrolled_in_month: number; patients_trained: number; training_days: number;
  median_days_per_patient: number | null; patients_12_plus_days: number; alerts: Record<string, number>; alerts_followed_up: number;
  median_hours_to_follow_up: number | null; still_training: Record<string, Ratio>;
};

const pct = (r?: Ratio) => (r && r.eligible ? `${Math.round((r.active / r.eligible) * 100)}% (${r.active} of ${r.eligible})` : "–");

export function MonthlyReport({ session, clinics }: { session: Session; clinics?: { id: string; name: string }[] }) {
  const thisMonth = new Date().toLocaleDateString("en-CA").slice(0, 7);
  const [month, setMonth] = useState(thisMonth);
  const [clinic, setClinic] = useState(clinics?.[0]?.id ?? "");
  const [m, setM] = useState<Monthly | null>(null);
  const [err, setErr] = useState("");
  const owner = can(session.role).ownerSide;
  const q = `/v1/reports/monthly?month=${month}${owner && clinic ? `&clinic=${clinic}` : ""}`;
  useEffect(() => {
    if (session.demo || (owner && !clinic)) return;
    setErr("");
    call<Monthly>(session, "GET", q).then(setM).catch((e) => { setM(null); setErr(String(e.message ?? e)); });
  }, [session, q, owner, clinic]);
  if (session.demo) return null;
  const download = async () => {
    const res = await fetch(API + q + "&format=pdf", { headers: { Authorization: `Bearer ${session.token}` } });
    if (!res.ok) return setErr(new ApiError(res.status, res.statusText).message);
    const a = document.createElement("a");
    a.href = URL.createObjectURL(await res.blob());
    a.download = `Thelivu-monthly-${month}.pdf`;
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  };
  const totalAlerts = m ? Object.values(m.alerts ?? {}).reduce((a, b) => a + b, 0) : 0;
  return (
    <section className="card" style={{ marginTop: 16 }} aria-labelledby="monthly-h">
      <div className="row-btns" style={{ justifyContent: "space-between", alignItems: "flex-end" }}>
        <h2 id="monthly-h" style={{ margin: 0 }}>Monthly report</h2>
        <div className="row-btns" style={{ alignItems: "flex-end" }}>
          {owner && clinics && <label>Clinic<select value={clinic} onChange={(e) => setClinic(e.target.value)}>
            {clinics.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select></label>}
          <label>Month<input type="month" value={month} max={thisMonth} onChange={(e) => setMonth(e.target.value)} /></label>
          <button className="btn ghost sm" onClick={download} disabled={!m}>Download PDF</button>
        </div>
      </div>
      {err && <div className="msg err" role="alert">{err}</div>}
      {m && <div className="cards" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(170px, 1fr))", marginTop: 12 }}>
        <div><div className="sub">Trained this month</div><b>{m.patients_trained}</b> of {m.patients_active} active</div>
        <div><div className="sub">Days trained (median)</div><b>{m.median_days_per_patient ?? "–"}</b></div>
        <div><div className="sub">Still training, week 1</div><b>{pct(m.still_training?.week_1)}</b></div>
        <div><div className="sub">Week 4</div><b>{pct(m.still_training?.week_4)}</b></div>
        <div><div className="sub">Week 8</div><b>{pct(m.still_training?.week_8)}</b></div>
        <div><div className="sub">Alerts followed up</div><b>{m.alerts_followed_up}</b> of {totalAlerts}{m.median_hours_to_follow_up != null && <> · median {m.median_hours_to_follow_up} h</>}</div>
      </div>}
      <p className="sub" style={{ marginTop: 8 }}>Counts only, no names. "Still training" counts patients enrolled long enough to reach that week by the month's end.</p>
    </section>
  );
}
