import { useEffect, useState } from "react";
import { Navigate, NavLink, Route, Routes } from "react-router-dom";
import { loadSession, saveSession, SIGNED_OUT_EVENT } from "./api/client";
import type { Session } from "./api/types";
import Login from "./pages/Login";
import Patients from "./pages/Patients";
import PatientDetail from "./pages/PatientDetail";
import Alerts from "./pages/Alerts";
import Staff from "./pages/Staff";
import Clinics from "./pages/Clinics";
import Account from "./pages/Account";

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
  if (!session) return <Login onSignIn={(s) => { setEnded(false); signIn(s); }} notice={ended ? "Your session ended. Please sign in again." : ""} />;
  const admin = session.role === "clinic_admin" || session.role === "platform_admin";
  return (
    <div className="shell">
      <aside className="side">
        <div className="brand">
          <img src="./icon.svg" alt="" />
          <div><b>Thelivu</b><small>Clinic portal</small></div>
        </div>
        <nav className="nav">
          <NavLink to="/patients">Patients</NavLink>
          <NavLink to="/alerts">Safety alerts</NavLink>
          {admin && <NavLink to="/staff">Staff</NavLink>}
          {session.role === "platform_admin" && <NavLink to="/clinics">Clinics</NavLink>}
          <NavLink to="/account">My account</NavLink>
        </nav>
        <div className="who">
          {session.name}<br />
          <span style={{ textTransform: "capitalize" }}>{session.role.replace("_", " ")}</span><br />
          <button onClick={signOut}>Sign out</button>
        </div>
      </aside>
      <main className="main">
        {session.demo && <div className="demo-banner">Demo mode · all names and numbers are synthetic. No real participant data.</div>}
        <Routes>
          <Route path="/patients" element={<Patients session={session} />} />
          <Route path="/patients/:id" element={<PatientDetail session={session} />} />
          <Route path="/alerts" element={<Alerts session={session} />} />
          {admin && <Route path="/staff" element={<Staff session={session} />} />}
          {session.role === "platform_admin" && <Route path="/clinics" element={<Clinics session={session} />} />}
          <Route path="/account" element={<Account session={session} onToken={(t) => signIn({ ...session, token: t })} />} />
          <Route path="*" element={<Navigate to="/patients" replace />} />
        </Routes>
      </main>
    </div>
  );
}
