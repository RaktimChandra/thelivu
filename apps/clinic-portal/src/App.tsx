import { lazy, Suspense, useCallback, useEffect, useState } from "react";
import { can, home, ROLE_LABEL } from "./lib/roles";
import { IDLE_MINUTES, useIdle } from "./lib/useIdle";
import { Navigate, NavLink, Route, Routes, useLocation, useNavigate } from "react-router";
import { AGREEMENTS_EVENT, api, loadSession, saveSession, SIGNED_OUT_EVENT, TWO_FACTOR_EVENT } from "./api/client";
import type { Session } from "./api/types";
import Login from "./pages/Login";
import Patients from "./pages/Patients";
import Alerts from "./pages/Alerts";
import Staff from "./pages/Staff";
import Clinics from "./pages/Clinics";
import Email from "./pages/Email";
import Errors from "./pages/Errors";
import DataQuality from "./pages/DataQuality";
import ProgressReport from "./pages/ProgressReport";
import Help from "./pages/Help";
import Account from "./pages/Account";
import Audit from "./pages/Audit";
import Agreements from "./pages/Agreements";
import ResetPassword from "./pages/ResetPassword";
// Charts and the document editor load on first use, keeping the first page light.
const PatientDetail = lazy(() => import("./pages/PatientDetail"));
const Legal = lazy(() => import("./pages/Legal"));
const Status = lazy(() => import("./pages/Status"));
const Overview = lazy(() => import("./pages/Overview"));
const Billing = lazy(() => import("./pages/Billing"));
const InvoiceView = lazy(() => import("./pages/InvoiceView"));

export default function App() {
  const [session, setSession] = useState<Session | null>(loadSession());
  const signIn = (s: Session) => { saveSession(s); setSession(s); };
  const signOut = () => { saveSession(null); setSession(null); };
  const [ended, setEnded] = useState(false);
  useEffect(() => {
    // The server ended this sign-in (expired, password changed elsewhere, account disabled).
    const onEnd = () => { saveSession(null); setSession(null); setEnded(true); };
    window.addEventListener(SIGNED_OUT_EVENT, onEnd);
    return () => window.removeEventListener(SIGNED_OUT_EVENT, onEnd);
  }, []);
  const nav = useNavigate();
  const loc = useLocation();
  // Sign out after a quiet spell on real accounts (not in the synthetic demo).
  const [idleEnded, setIdleEnded] = useState(false);
  const onIdle = useCallback(() => { saveSession(null); setSession(null); setIdleEnded(true); }, []);
  const [secondsLeft, stillHere] = useIdle(!!session && !session.demo, onIdle);
  useEffect(() => {
    // The server requires two-factor for this admin: send them to set it up.
    const on2fa = () => { setSession((s) => (s ? { ...s, needsTwoFactor: true } : s)); nav("/account"); };
    window.addEventListener(TWO_FACTOR_EVENT, on2fa);
    return () => window.removeEventListener(TWO_FACTOR_EVENT, on2fa);
  }, [nav]);
  // On a phone the links scroll sideways: keep the current page's link in view.
  useEffect(() => {
    document.querySelector(".nav a.active")?.scrollIntoView?.({ inline: "center", block: "nearest" });
  }, [loc.pathname]);
  // Clinic staff must accept the owner's current agreements before working.
  const [gate, setGate] = useState(false);
  const staffRole = !!session && can(session.role).clinicStaff;
  useEffect(() => {
    if (!session || !staffRole || session.needsTwoFactor) { setGate(false); return; }
    api.legalPending(session).then((p) => setGate(p.length > 0)).catch(() => {});
    const on = () => setGate(true);
    window.addEventListener(AGREEMENTS_EVENT, on);
    return () => window.removeEventListener(AGREEMENTS_EVENT, on);
  }, [session?.token, staffRole, session?.needsTwoFactor]); // eslint-disable-line react-hooks/exhaustive-deps
  if (!session && loc.pathname === "/reset-password") return <ResetPassword />;
  if (loc.pathname === "/status") return <Suspense fallback={null}><Status /></Suspense>;
  if (!session) return <Login onSignIn={(s) => { setEnded(false); setIdleEnded(false); signIn(s); if (s.needsTwoFactor) nav("/account"); }} notice={idleEnded ? `Signed out after ${IDLE_MINUTES} minutes without activity, to protect patient data on shared computers.` : ended ? "Your session ended. Please sign in again." : ""} />;
  if (gate) return <Agreements session={session} onDone={() => setGate(false)} onSignOut={signOut} />;
  const c = can(session.role);
  return (
    <div className="shell">
      <aside className="side">
        <div className="brand">
          <img src="./icon.svg" alt="" />
          <div><b>Thelivu</b><small>Clinic portal</small></div>
        </div>
        <nav className="nav">
          {c.overview && <NavLink to="/overview">Overview</NavLink>}
          {c.patients && <NavLink to="/patients">Patients</NavLink>}
          {c.alerts && <NavLink to="/alerts">Safety alerts</NavLink>}
          {c.staff && <NavLink to="/staff">Staff</NavLink>}
          {c.service && <NavLink to="/clinics">Clinics</NavLink>}
          {c.service && <NavLink to="/email">Email delivery</NavLink>}
          {c.service && <NavLink to="/errors">App errors</NavLink>}
          {c.dataQuality && <NavLink to="/data-quality">Data quality</NavLink>}
          {c.billing && <NavLink to="/billing">Billing</NavLink>}
          {c.audit && <NavLink to="/audit">Audit trail</NavLink>}
          <NavLink to="/legal">{c.owner ? "Notices & agreements" : "Agreements"}</NavLink>
          <NavLink to="/account">My account</NavLink>
          <NavLink to="/help">Help</NavLink>
        </nav>
        <div className="who">
          {session.name}<br />
          <span>{ROLE_LABEL[session.role]}{session.clinicName && <> · <b className="who-clinic">{session.clinicName}</b></>}</span><br />
          <button onClick={signOut}>Sign out</button>
        </div>
      </aside>
      <main className="main">
        {secondsLeft !== null && <div className="confirm-back" role="alertdialog" aria-labelledby="idle-h" aria-describedby="idle-d">
          <div className="card confirm-box"><h2 id="idle-h">Still there?</h2>
            <p id="idle-d">For patient privacy you will be signed out in {secondsLeft} seconds.</p>
            <div className="row-btns"><button className="btn" onClick={stillHere} autoFocus>Stay signed in</button>
              <button className="btn ghost" onClick={signOut}>Sign out now</button></div></div></div>}
        {c.readOnly && !session.needsTwoFactor && <div className="demo-banner view-only" role="status">View only · you can look at everything here but not change it.</div>}
        {session.demo && <div className="demo-banner">Demo mode · all names and numbers are synthetic. No real participant data.</div>}
        <Suspense fallback={<div className="empty">Loading…</div>}>
        {/* Two-factor still to set up: only My account works, so every address shows it
            (no page asks the server for what it would refuse). */}
        {session.needsTwoFactor
          ? <Account session={session} onToken={(t) => signIn({ ...session, token: t, needsTwoFactor: false })} />
          : <Routes>
          {c.patients && <Route path="/patients" element={<Patients session={session} />} />}
          {c.patients && <Route path="/patients/:id" element={<PatientDetail session={session} />} />}
          {c.patients && <Route path="/patients/:id/report" element={<ProgressReport session={session} />} />}
          {c.alerts && <Route path="/alerts" element={<Alerts session={session} />} />}
          {c.staff && <Route path="/staff" element={<Staff session={session} />} />}
          {c.service && <Route path="/clinics" element={<Clinics session={session} />} />}
          {c.service && <Route path="/email" element={<Email session={session} />} />}
          {c.service && <Route path="/errors" element={<Errors session={session} />} />}
          {c.dataQuality && <Route path="/data-quality" element={<DataQuality session={session} />} />}
          <Route path="/account" element={<Account session={session} onToken={(t) => signIn({ ...session, token: t, needsTwoFactor: false })} />} />
          {c.audit && <Route path="/audit" element={<Audit session={session} />} />}
          {c.overview && <Route path="/overview" element={<Overview session={session} />} />}
          {c.billing && <Route path="/billing" element={<Billing session={session} />} />}
          {c.billing && <Route path="/billing/invoices/:id" element={<InvoiceView session={session} />} />}
          <Route path="/legal" element={<Legal session={session} />} />
          <Route path="/help" element={<Help session={session} />} />
          <Route path="*" element={<Navigate to={home(session.role)} replace />} />
        </Routes>}
        </Suspense>
      </main>
    </div>
  );
}
