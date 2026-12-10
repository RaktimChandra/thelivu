// Forgot password (ask for a link) and reset password (open the emailed link).
// The reset token arrives in the URL after "#", which browsers never send to a
// server; it is removed from the address bar as soon as the page has read it.
import { FormEvent, useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { forgotPassword, resetPassword } from "../api/launch";

function Shell({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="login">
      <div className="card" style={{ display: "grid", gap: 12 }}>
        <div className="brand" style={{ padding: 0 }}>
          <img src="./icon.svg" alt="" width={40} height={40} />
          <div><h1 style={{ fontSize: 24 }}>Thelivu</h1><div className="sub" style={{ marginTop: 0 }}>{title}</div></div>
        </div>
        {children}
      </div>
    </div>
  );
}

export function ForgotPassword({ onBack }: { onBack: () => void }) {
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true); setError("");
    try { await forgotPassword(email.trim()); setSent(true); }
    catch (e2) { setError(e2 instanceof Error ? e2.message : String(e2)); }
    finally { setBusy(false); }
  };
  return (
    <Shell title="Reset your password">
      {sent ? <>
        <div className="msg ok" role="status">If {email.trim()} has a Thelivu account, a reset link is on its way. It works for 30 minutes.</div>
        <div className="sub">No email after a few minutes? Check the spam folder, or ask your clinic administrator to set a new password for you.</div>
        <button className="btn ghost" onClick={onBack}>Back to sign-in</button>
      </> : <form onSubmit={submit} style={{ display: "grid", gap: 12 }}>
        <div className="sub">Enter the email you sign in with. We will send a link to choose a new password.</div>
        <label>Email<input type="email" autoComplete="username" value={email} onChange={(e) => setEmail(e.target.value)} required autoFocus /></label>
        <button className="btn" disabled={busy}>{busy ? "Sending…" : "Send reset link"}</button>
        {error && <div className="msg err" role="alert">{error}</div>}
        <button type="button" className="btn ghost" onClick={onBack}>Back to sign-in</button>
      </form>}
    </Shell>
  );
}

export default function ResetPassword() {
  const loc = useLocation();
  const nav = useNavigate();
  const [token] = useState(() => new URLSearchParams(loc.search).get("token") ?? "");
  // An invitation link (GAP G-097) carries welcome=1: same form, welcoming words.
  const [welcome] = useState(() => new URLSearchParams(loc.search).get("welcome") === "1");
  const [pw, setPw] = useState("");
  const [again, setAgain] = useState("");
  const [state, setState] = useState<"form" | "done">("form");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // Take the token out of the address bar and browser history once read.
  useEffect(() => { if (loc.search) nav("/reset-password", { replace: true }); }, []); // eslint-disable-line react-hooks/exhaustive-deps
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (pw.length < 12) return setError("Use at least 12 characters. A short sentence is easy to remember and hard to guess.");
    if (pw !== again) return setError("The two passwords do not match.");
    setBusy(true); setError("");
    try { await resetPassword(token, pw); setState("done"); }
    catch (e2) { setError(e2 instanceof Error ? e2.message : String(e2)); }
    finally { setBusy(false); }
  };
  if (!token && state === "form") return (
    <Shell title="Reset your password">
      <div className="msg err" role="alert">This link is incomplete. Open the link from the email again, or ask your clinic administrator for a new one.</div>
      <button className="btn" onClick={() => nav("/", { replace: true })}>Back to sign-in</button>
    </Shell>
  );
  return (
    <Shell title={welcome ? "Welcome: choose your password" : "Choose a new password"}>
      {state === "done" ? <>
        <div className="msg ok" role="status">{welcome
          ? "Your account is ready. Sign in with your email address and the password you just chose."
          : "Your password is changed and every other sign-in has ended. Sign in with the new password."}</div>
        <button className="btn" onClick={() => nav("/", { replace: true })}>Go to sign-in</button>
      </> : <form onSubmit={submit} style={{ display: "grid", gap: 12 }}>
        {welcome && <div className="sub">Your clinic has given you access to the Thelivu clinic portal. Choose a password only you know: at least 12 characters. A short sentence works well.</div>}
        <label>{welcome ? "Password" : "New password"} (12+ characters)<input type="password" autoComplete="new-password" value={pw} onChange={(e) => setPw(e.target.value)} required minLength={12} maxLength={128} autoFocus /></label>
        <label>{welcome ? "Password" : "New password"} again<input type="password" autoComplete="new-password" value={again} onChange={(e) => setAgain(e.target.value)} required /></label>
        <button className="btn" disabled={busy}>{busy ? "Saving…" : welcome ? "Set my password" : "Set new password"}</button>
        {error && <div className="msg err" role="alert">{error}</div>}
      </form>}
    </Shell>
  );
}
