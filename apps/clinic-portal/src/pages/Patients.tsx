import { BulkEnrol } from "../components/BulkEnrol";
import { can } from "../lib/roles";
import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router";
import { api } from "../api/client";
import { launchApi } from "../api/launch";
import type { PatientSummary, Session, RosterCounts } from "../api/types";
import { Stat } from "../components/Stat";
import { EnrolPatient } from "../components/EnrolPatient";
import { ago } from "../lib/format";

const LANG = { en: "English", ta: "Tamil", hi: "Hindi" } as const;

export default function Patients({ session }: { session: Session }) {
  const [rows, setRows] = useState<PatientSummary[] | null>(null);
  const [error, setError] = useState("");
  const [q, setQ] = useState("");
  const [enrolling, setEnrolling] = useState(false);
  const [bulk, setBulk] = useState(false);
  const [reload, setReload] = useState(0);
  const [clinic, setClinic] = useState("");
  const [total, setTotal] = useState(0);
  const [counts, setCounts] = useState<RosterCounts | null>(null);
  const [found, setFound] = useState<PatientSummary[] | null>(null);
  // Blinding: the arm column shows only for staff allowed to see study arms.
  const [canArm, setCanArm] = useState(false);
  useEffect(() => { launchApi.access(session).then((a) => setCanArm(a.study_arm)).catch(() => setCanArm(false)); }, [session]);
  const owner = can(session.role).ownerSide;
  const canEnrol = session.role === "clinic_admin" || session.role === "clinician";
  const nav = useNavigate();
  useEffect(() => {
    api.roster(session).then((r) => { setRows(r.patients); setTotal(r.total); setCounts(r.counts ?? null); }).catch((e) => setError(String(e.message ?? e)));
  }, [session, reload]);
  // Past one page (very large rosters), search asks the server instead of filtering what is loaded.
  const partial = rows !== null && total > rows.length;
  useEffect(() => {
    if (!partial || q.trim().length < 2) { setFound(null); return; }
    const t = setTimeout(() => api.roster(session, q.trim()).then((r) => setFound(r.patients)).catch(() => setFound(null)), 300);
    return () => clearTimeout(t);
  }, [partial, q, session]);
  const clinics = useMemo(() => [...new Map((rows ?? []).filter((p) => p.clinic_id).map((p) => [p.clinic_id!, p.clinic_name ?? ""])).entries()], [rows]);
  const shown = useMemo(
    () => (found ?? rows ?? []).filter((p) => (p.display_name + p.thelivu_id.replaceAll("-", "")).toLowerCase().includes(q.toLowerCase().replaceAll("-", "")) && (!clinic || p.clinic_id === clinic)),
    [rows, found, q, clinic],
  );
  if (error) return <div className="card msg err">Could not load patients: {error}</div>;
  if (!rows) return <div className="empty">Loading…</div>;
  const scope = clinic ? rows.filter((p) => p.clinic_id === clinic) : rows;
  const active = scope.filter((p) => p.status === "active");
  const signedIn = active.filter((p) => p.signed_in_today).length;
  // Someone enrolled in the last 3 days who has not trained yet is not "missing".
  const since = (iso?: string | null) => (iso ? Date.now() - new Date(iso).getTime() : Infinity);
  const notSeen3 = active.filter((p) => since(p.last_active) > 3 * 86400e3 && since(p.enrolled_at) > 3 * 86400e3).length;
  const alertsLoaded = scope.reduce((a, p) => a + p.open_alerts, 0);
  // Past one page, the figures come from the server and count every patient (GAP G-079).
  const server = partial && !clinic && counts;
  const fig = server
    ? { active: counts.active, others: counts.total - counts.active, signedIn: counts.signed_in_today, notSeen3: counts.not_seen_3, alerts: counts.open_alerts }
    : { active: active.length, others: scope.length - active.length, signedIn, notSeen3, alerts: alertsLoaded };
  return (
    <>
      <div className="head">
        <div><h1>Patients</h1><div className="sub">{owner
          ? `Every patient of every clinic (${clinics.length} clinics). Select a patient for progress, activity and consent.`
          : "Today's sign-ins and training at a glance. Select a patient for progress and difficulty."}</div></div>
        <div style={{ display: "flex", gap: 10, flexWrap: "wrap" }}>
          {owner && clinics.length > 1 && (
            <select value={clinic} onChange={(e) => setClinic(e.target.value)} aria-label="Clinic">
              <option value="">All clinics</option>
              {clinics.map(([id, name]) => <option key={id} value={id}>{name}</option>)}
            </select>
          )}
          <input placeholder="Search name or Thelivu ID" value={q} onChange={(e) => setQ(e.target.value)} aria-label="Search patients" style={{ width: 260 }} />
          {canEnrol && !enrolling && !bulk && <button className="btn" onClick={() => setEnrolling(true)}>Enrol patient</button>}
          {canEnrol && !enrolling && !bulk && <button className="btn ghost" onClick={() => setBulk(true)}>From a spreadsheet</button>}
        </div>
      </div>
      {enrolling && <EnrolPatient session={session} onDone={() => { setEnrolling(false); setReload((n) => n + 1); }} onEnrolled={() => setReload((n) => n + 1)} />}
      {bulk && <BulkEnrol session={session} onDone={() => { setBulk(false); setReload((n) => n + 1); }} onEnrolled={() => setReload((n) => n + 1)} />}
      <div className="cards">
        <Stat k="Active patients" v={fig.active} n={`${fig.others} paused, withdrawn or erased`} />
        <Stat k="Signed in today" v={`${fig.signedIn} / ${fig.active}`} n="of active patients" />
        <Stat k="Not seen for 3+ days" v={fig.notSeen3} n="Consider a reminder call" warn={fig.notSeen3 > 0} />
        <Stat k="Open safety alerts" v={fig.alerts} n="'I'm not feeling well' presses" warn={fig.alerts > 0} />
      </div>
      {partial && <div className="msg" role="status" style={{ marginBottom: 8 }}>
        Showing the first {rows.length.toLocaleString("en-IN")} of {total.toLocaleString("en-IN")} patients; {server ? "the figures above count all of them" : "the figures above count these"}. Search by name or Thelivu ID to find anyone.</div>}
      <div className="card" style={{ padding: 0, overflow: "auto" }}>
        <table>
          <thead>
            <tr><th>Patient</th>{owner && <th>Clinic</th>}<th>Thelivu ID</th><th>Today</th><th>Trials today</th><th>Last 7 days</th><th>Last active</th>{canArm && <th>Arm</th>}<th>Language</th></tr>
          </thead>
          <tbody>
            {shown.map((p) => (
              <tr key={p.id} className="row" tabIndex={0} onClick={() => nav(`/patients/${p.id}`)} onKeyDown={(e) => e.key === "Enter" && nav(`/patients/${p.id}`)}>
                <td><b>{p.display_name}</b> {p.open_alerts > 0 && <span className="pill alert">alert</span>} {p.status !== "active" && <span className="pill no">{p.status}</span>}</td>
                {owner && <td>{p.clinic_name}</td>}
                <td className="mono">{p.thelivu_id}</td>
                <td>{p.signed_in_today ? <span className="pill ok"><span className="dot" />signed in</span> : <span className="pill no">not yet</span>}</td>
                <td>{p.trials_today}</td>
                <td><span className="week" role="img" aria-label={`${p.days_active_7} of 7 days`}>{Array.from({ length: 7 }, (_, i) => <i key={i} className={i < p.days_active_7 ? "on" : ""} />)}</span> {p.days_active_7}/7</td>
                <td>{ago(p.last_active)}</td>
                {canArm && <td style={{ textTransform: "capitalize" }}>{p.study_arm ?? "–"}</td>}
                <td>{LANG[p.language]}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {shown.length === 0 && <div className="empty">{rows !== null && rows.length === 0 && !q && !clinic
          ? (canEnrol ? "No patients yet. Use “Enrol patient” to add the first one." : "No patients yet.")
          : "No patients match."}</div>}
      </div>
    </>
  );
}
