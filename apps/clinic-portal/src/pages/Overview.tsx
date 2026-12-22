// Overview: the owner's totals across every clinic (a clinic admin sees their own
// clinic). Each clinic line ends with what needs attention, in plain words, so the
// page answers "where should I look today?" rather than only showing counts.
import { MonthlyReport } from "../components/MonthlyReport";
import { OwnerTrends } from "../components/OwnerTrends";
import { can } from "../lib/roles";
import { useEffect, useState } from "react";
import { Link } from "react-router";
import { launchApi, rupees } from "../api/launch";
import { Stat } from "../components/Stat";
import type { ClinicTotals, DayTotals, Overview as OverviewData, Session } from "../api/types";
import { mailWarning } from "./Email";
import { errorsWarning } from "./Errors";

/** Things that need attention for one clinic, most urgent first. */
export function attention(c: ClinicTotals, now = Date.now()): string[] {
  const out: string[] = [];
  if (c.status !== "active") out.push(`Clinic ${c.status}: its staff and patients cannot sign in`);
  if (c.open_alerts > 0) out.push(`${c.open_alerts} safety alert${c.open_alerts === 1 ? "" : "s"} not yet followed up`);
  if (c.overdue_invoices > 0) out.push(`${c.overdue_invoices} invoice${c.overdue_invoices === 1 ? "" : "s"} overdue`);
  if (c.active >= 3 && c.played_7d / c.active < 0.5) out.push(`Low engagement: ${c.played_7d} of ${c.active} active patients played this week`);
  const quiet = c.last_activity ? (now - Date.parse(c.last_activity)) / 86400e3 : Infinity;
  if (c.status === "active" && c.enrolled > 0 && quiet > 7) out.push("No patient has played for over a week");
  if (c.status === "active" && c.enrolled === 0) out.push("No patients enrolled yet: check onboarding");
  if (c.patient_limit && c.enrolled >= 0.9 * c.patient_limit) out.push(`At ${c.enrolled} of ${c.patient_limit} patients: plan limit close`);
  return out;
}

function Trend({ days }: { days: DayTotals[] }) {
  const w = 640, h = 120, max = Math.max(1, ...days.map((d) => d.patients));
  const bw = w / Math.max(1, days.length);
  const label = (d: string) => new Date(d + "T00:00:00Z").toLocaleDateString("en-IN", { day: "numeric", month: "short", timeZone: "UTC" });
  return (
    <svg viewBox={`0 0 ${w} ${h + 18}`} width="100%" role="img"
      aria-label={`Patients who played each day, last ${days.length} days: from ${days[0]?.patients ?? 0} to ${days.at(-1)?.patients ?? 0}, highest ${max}`}>
      {days.map((d, i) => {
        const bh = Math.round((d.patients / max) * h);
        return <rect key={d.day} x={i * bw + 2} y={h - bh} width={bw - 4} height={bh} rx={3} fill={i === days.length - 1 ? "#1e7568" : "#7fb8ab"}>
          <title>{`${label(d.day)}: ${d.patients} patients, ${d.trials} trials`}</title></rect>;
      })}
      {days.length > 0 && <>
        <text x={0} y={h + 14} fontSize={11} fill="#5b6b70">{label(days[0].day)}</text>
        <text x={w} y={h + 14} fontSize={11} fill="#5b6b70" textAnchor="end">{label(days[days.length - 1].day)}</text>
      </>}
    </svg>
  );
}

export default function Overview({ session }: { session: Session }) {
  const [data, setData] = useState<OverviewData | null>(null);
  const [err, setErr] = useState("");
  const [mailNote, setMailNote] = useState<string | null>(null);
  const [errNote, setErrNote] = useState<string | null>(null);
  useEffect(() => { launchApi.overview(session).then(setData).catch((e) => setErr(e instanceof Error ? e.message : String(e))); }, [session]);
  // The owner is warned here when emails are not getting through (GAP G-058).
  useEffect(() => {
    if (can(session.role).ownerSide) launchApi.mail(session).then((m) => setMailNote(mailWarning(m.health))).catch(() => undefined);
    if (can(session.role).ownerSide) launchApi.clientErrors(session, 1).then((l) => setErrNote(errorsWarning(l))).catch(() => undefined);
  }, [session]);
  if (err) return <div className="card msg err" role="alert">{err}</div>;
  if (!data) return <div className="empty">Loading…</div>;
  const owner = can(session.role).ownerSide;
  // Support staff and viewers never see billing figures (the server blanks them too).
  const money = can(session.role).billing;
  const sum = (f: (c: ClinicTotals) => number) => data.clinics.reduce((n, c) => n + f(c), 0);
  const active = sum((c) => c.active), played = sum((c) => c.played_7d);
  const monthly = sum((c) => (c.status === "active" ? c.monthly_fee_paise : 0));
  const outstanding = sum((c) => c.outstanding_paise), overdue = sum((c) => c.overdue_invoices);
  const alerts = sum((c) => c.open_alerts);
  const flagged = data.clinics.map((c) => ({ c, notes: attention(c) })).filter((x) => x.notes.length > 0);
  return (
    <>
      <div className="head"><div><h1>Overview</h1>
        <div className="sub">{owner ? "Every clinic at a glance: patients, engagement, safety follow-up and billing." : "Your clinic at a glance."}</div></div></div>
      {owner && mailNote && <div className="card review" role="alert" style={{ marginBottom: 16 }}>
        <b>Email problem:</b> {mailNote}. Password links, alerts or invoices may not have reached people. <Link to="/email">Open Email delivery</Link>
      </div>}
      {owner && errNote && <div className="card" role="status" style={{ marginBottom: 16 }}>
        <b>App errors:</b> {errNote}. <Link to="/errors">Open App errors</Link>
      </div>}
      <div className="cards" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(140px, 1fr))" }}>
        {owner && <Stat k="Clinics" v={data.clinics.filter((c) => c.status === "active").length} n={`${data.clinics.length} in total`} />}
        <Stat k="Patients enrolled" v={sum((c) => c.enrolled)} n={`${active} active`} />
        <Stat k="Played this week" v={active ? `${Math.round((100 * played) / active)}%` : "–"} n={`${played} of ${active} active patients`} warn={active >= 3 && played / active < 0.5} />
        <Stat k="Alerts waiting" v={alerts} n="not yet followed up" warn={alerts > 0} />
        {owner && money && <Stat k="Monthly contract value" v={rupees(monthly)} n="before GST, active clinics" />}
        {money && <Stat k="Unpaid invoices" v={rupees(outstanding)} n={overdue ? `${overdue} overdue` : "none overdue"} warn={overdue > 0} />}
      </div>

      <div className="card" style={{ marginBottom: 16 }}>
        <h2>Patients who played each day</h2>
        <div className="sub">Last 30 days{owner ? ", all clinics" : ""}. A steady or rising line means patients keep up their training; a falling line is worth a look.</div>
        {data.days.some((d) => d.patients > 0) ? <Trend days={data.days} />
          : <div className="empty">No patient has played in the last 30 days yet. The chart fills in as patients train.</div>}
      </div>

      <div className="card" style={{ marginBottom: 16 }}>
        <h2>Needs attention</h2>
        {flagged.length === 0
          ? <div className="sub">Nothing needs attention right now.</div>
          : <ul style={{ margin: "8px 0 0", paddingLeft: 18, lineHeight: 1.7 }}>
              {flagged.map(({ c, notes }) => <li key={c.clinic_id}><b>{c.name}</b>: {notes.join(" · ")}</li>)}
            </ul>}
      </div>

      <div className="card" style={{ padding: 0 }} role="region" aria-label="Clinics" tabIndex={0}>
        <table>
          <thead><tr><th>Clinic</th><th>Enrolled</th><th>Played this week</th><th>Trials (30 days)</th><th>Alerts</th><th>Staff</th>
            <th>Last activity</th>{owner && money && <th>Fee / month</th>}{money && <th>Unpaid</th>}</tr></thead>
          <tbody>{data.clinics.map((c) => (
            <tr key={c.clinic_id}>
              <td><b>{c.name}</b><div className="inline">{c.city} · {c.plan}{c.status !== "active" && <> · <span className="pill no">{c.status}</span></>}</div></td>
              <td>{c.enrolled}{c.patient_limit ? <span className="inline"> / {c.patient_limit}</span> : null}</td>
              <td>{c.played_7d} <span className="inline">of {c.active}</span></td>
              <td>{c.trials_30d.toLocaleString("en-IN")}</td>
              <td>{c.open_alerts > 0 ? <Link to="/alerts" className="pill warn">{c.open_alerts}</Link> : 0}</td>
              <td>{c.staff}</td>
              <td>{c.last_activity ? new Date(c.last_activity).toLocaleString("en-IN", { dateStyle: "medium", timeStyle: "short" }) : "never"}</td>
              {owner && money && <td>{c.monthly_fee_paise ? rupees(c.monthly_fee_paise) : <span className="inline">not set</span>}</td>}
              {money && <td>{c.outstanding_paise ? <>{rupees(c.outstanding_paise)}{c.overdue_invoices > 0 && <span className="pill warn" style={{ marginLeft: 6 }}>overdue</span>}</> : "–"}</td>}
            </tr>
          ))}</tbody>
        </table>
      </div>
      {owner && <OwnerTrends session={session} />}
      <MonthlyReport session={session} clinics={owner ? data.clinics.filter((c) => c.status === "active").map((c) => ({ id: c.clinic_id, name: c.name })) : undefined} />
    </>
  );
}
