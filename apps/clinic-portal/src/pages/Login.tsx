import { FormEvent, useState } from "react";
import { ApiError, demoSession, login } from "../api/client";
import type { Role, Session } from "../api/types";
import { ROLE_LABEL } from "../lib/roles";
import { ForgotPassword } from "./ResetPassword";

// Demo-only builds (VITE_DEMO_ONLY=1, e.g. a shared preview) have no server: only the
// synthetic-data entries are offered.
const DEMO_ONLY = import.meta.env.VITE_DEMO_ONLY === "1";
/** An optional line a deployment adds under sign-in (for one study's own server, for
 *  example "Research use in the SRM MCH&RC / SCARF study."). Empty for the service sold to many clinics. */
const SIGNIN_NOTE = ((import.meta.env.VITE_SIGNIN_NOTE as string | undefined) ?? "").trim();
// Production builds (VITE_NO_DEMO=1) offer no synthetic-data mode: real clinic staff only.
const NO_DEMO = import.meta.env.VITE_NO_DEMO === "1" && !DEMO_ONLY;
// The demo's other roles, so a visitor can see exactly what each kind of account sees.
const OTHER_DEMO_ROLES: Role[] = ["clinician", "clinic_viewer", "clinic_billing", "platform_support", "platform_billing"];

export default function Login({ onSignIn, notice = "" }: { onSignIn: (s: Session) => void; notice?: string }) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [needOtp, setNeedOtp] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [forgot, setForgot] = useState(false);
  const [demoRole, setDemoRole] = useState<Role>("clinician");
  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      onSignIn(await login(email, password, needOtp ? otp.replace(/\s/g, "") : ""));
    } catch (err) {
      if (err instanceof ApiError && err.code === "otp_required") {
        setNeedOtp(true);
        setError("");
        return;
      }
      setError(err instanceof Error ? err.message : "Sign-in failed.");
    } finally {
      setBusy(false);
    }
  }
  if (forgot) return <ForgotPassword onBack={() => setForgot(false)} />;
  return (
    <div className="login">
      <form className="card" onSubmit={submit}>
        <div className="brand" style={{ padding: 0 }}>
          <img src="./icon.svg" alt="" width={40} height={40} />
          <div><h1 style={{ fontSize: 24 }}>Thelivu</h1><div className="sub" style={{ marginTop: 0 }}>Clinic portal</div></div>
        </div>
        {notice && <div className="msg err" role="status">{notice}</div>}
        {DEMO_ONLY && <div className="sub">Preview with synthetic data only. Nothing you do here is saved or sent anywhere.</div>}
        {!DEMO_ONLY && <>
        <label>Email<input type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} required /></label>
        <label>Password<input type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} required /></label>
        {needOtp && <label>Code from your authenticator app<input value={otp} onChange={(e) => setOtp(e.target.value)} inputMode="numeric"
          autoComplete="one-time-code" maxLength={7} required autoFocus placeholder="123 456" /></label>}
        <button className="btn" disabled={busy}>{busy ? "Signing in…" : needOtp ? "Verify and sign in" : "Sign in"}</button>
        {error && <div className="msg err" role="alert">{error}</div>}
        <button type="button" className="linkish" onClick={() => setForgot(true)}>Forgot your password?</button>
        </>}
        {!NO_DEMO && <>
        <button type="button" className={DEMO_ONLY ? "btn" : "btn ghost"} onClick={() => onSignIn(demoSession())}>Explore with synthetic demo data</button>
        <button type="button" className="btn ghost" onClick={() => onSignIn(demoSession("platform_admin"))}>Demo as platform admin (all clinics)</button>
        <div className="demo-role">
          <label>Or see it as<select value={demoRole} onChange={(e) => setDemoRole(e.target.value as Role)}>
            {OTHER_DEMO_ROLES.map((r) => <option key={r} value={r}>{ROLE_LABEL[r]}</option>)}
          </select></label>
          <button type="button" className="btn ghost" onClick={() => onSignIn(demoSession(demoRole))}>Explore as {ROLE_LABEL[demoRole]}</button>
        </div>
        </>}
        {!DEMO_ONLY && <a className="linkish" href="./status">Is the service working? See its status</a>}
        <div className="sub" style={{ fontSize: 12.5 }}>For authorised clinic staff. Access is logged.{SIGNIN_NOTE && <> {SIGNIN_NOTE}</>}</div>
      </form>
    </div>
  );
}
