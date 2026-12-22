// My account: change your own password. Other sessions end; this one continues.
import { FormEvent, useEffect, useState } from "react";
import QRCode from "qrcode";
import { api, saveSession, SIGNED_OUT_EVENT } from "../api/client";
import { deviceOf } from "./Audit";
import { launchApi } from "../api/launch";
import { confirmAction } from "../lib/confirm";
import type { Session } from "../api/types";
import { ROLE_LABEL } from "../lib/roles";

export default function Account({ session, onToken }: { session: Session; onToken: (t: string) => void }) {
  const [cur, setCur] = useState("");
  const [next, setNext] = useState("");
  const [again, setAgain] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (next.length < 12) return setMsg({ ok: false, text: "Use at least 12 characters. A short sentence is easy to remember and hard to guess." });
    if (next !== again) return setMsg({ ok: false, text: "The two new passwords do not match." });
    try {
      onToken(await api.changePassword(session, cur, next));
      setCur(""); setNext(""); setAgain("");
      setMsg({ ok: true, text: "Password changed. You stay signed in here; other browsers are signed out." });
    } catch (e2) {
      setMsg({ ok: false, text: e2 instanceof Error ? e2.message : String(e2) });
    }
  };
  return (
    <>
      {session.needsTwoFactor && <div className="card msg err" role="status" style={{ marginBottom: 16 }}>
        Two-factor sign-in is required for your account. Set it up below; the other pages open after that.</div>}
      <div className="head"><div><h1>My account</h1><div className="sub">{session.name} · {ROLE_LABEL[session.role]}</div></div></div>
      <form className="card" onSubmit={submit} style={{ maxWidth: 520 }} aria-labelledby="pw-h">
        <h2 id="pw-h">Change password</h2>
        <div style={{ display: "grid", gap: 12, marginTop: 10 }}>
          <label>Current password<input type="password" value={cur} onChange={(e) => setCur(e.target.value)} required autoComplete="current-password" /></label>
          <label>New password (12+ characters)<input type="password" value={next} onChange={(e) => setNext(e.target.value)} required minLength={12} maxLength={128} autoComplete="new-password" /></label>
          <label>New password again<input type="password" value={again} onChange={(e) => setAgain(e.target.value)} required autoComplete="new-password" /></label>
        </div>
        <div style={{ marginTop: 14 }}><button className="btn">Change password</button></div>
        {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
      </form>
      <TwoFactor session={session} onToken={onToken} />
      {session.needsTwoFactor
        ? <p className="sub" style={{ maxWidth: 520, marginTop: 16 }}>Alert emails, your name and email, and your recent sign-ins appear here once two-factor sign-in is set up.</p>
        : <>
          {(session.role === "clinic_admin" || session.role === "clinician") && <AlertEmails session={session} />}
          {session.role === "platform_admin" && <OwnerNames session={session} />}
          <Profile session={session} />
          <SignIns session={session} />
        </>}
    </>
  );
}

// Own name and email (GAP G-095). The new email is used for sign-in and for every
// email from then on; the current password confirms the change.
function Profile({ session }: { session: Session }) {
  const [name, setName] = useState(session.name);
  const [email, setEmail] = useState(session.email ?? "");
  const [pw, setPw] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  if (session.demo) return null;
  const save = async (e: FormEvent) => {
    e.preventDefault();
    try {
      await launchApi.setOwnProfile(session, name.trim(), email.trim(), pw);
      saveSession({ ...session, name: name.trim(), email: email.trim().toLowerCase() });
      setPw("");
      setMsg({ ok: true, text: `Saved. Sign in with ${email.trim().toLowerCase()} from now on.` });
    } catch (err) { setMsg({ ok: false, text: err instanceof Error ? err.message : String(err) }); }
  };
  return (
    <form className="card" style={{ maxWidth: 520, marginTop: 16 }} onSubmit={save} aria-labelledby="profile-h">
      <h2 id="profile-h">Name and email</h2>
      <div style={{ display: "grid", gap: 12, marginTop: 10 }}>
        <label>Your name<input value={name} onChange={(e) => setName(e.target.value)} required minLength={2} maxLength={120} /></label>
        <label>Email address (for signing in and alerts)<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" /></label>
        <label>Current password<input type="password" value={pw} onChange={(e) => setPw(e.target.value)} required autoComplete="current-password" /></label>
      </div>
      <button className="btn" style={{ marginTop: 12 }}>Save</button>
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </form>
  );
}

// Recent sign-ins and "sign out everywhere" (GAP G-118): if a phone or a shared
// computer was lost, end every session at once.
function SignIns({ session }: { session: Session }) {
  const [rows, setRows] = useState<{ at: string; ip: string | null; user_agent: string | null; two_factor: boolean }[] | null>(null);
  useEffect(() => { launchApi.ownSignIns(session).then(setRows).catch(() => setRows([])); }, [session]);
  const out = async () => {
    if (!(await confirmAction("Sign out of Thelivu on every computer and phone, this one included? You will sign in again here.", "Sign out everywhere"))) return;
    await launchApi.signOutEverywhere(session);
    window.dispatchEvent(new Event(SIGNED_OUT_EVENT));
  };
  return (
    <div className="card" style={{ maxWidth: 720, marginTop: 16 }}>
      <h2>Recent sign-ins</h2>
      <div className="sub">The last 20 times this account signed in. If one was not you, change your password and sign out everywhere.</div>
      <table style={{ marginTop: 8 }}>
        <thead><tr><th>When</th><th>From</th><th>Browser</th><th>Code</th></tr></thead>
        <tbody>{(rows ?? []).map((r, i) => <tr key={i}><td>{new Date(r.at).toLocaleString("en-IN", { dateStyle: "medium", timeStyle: "short" })}</td>
          <td className="mono">{r.ip ?? "–"}</td><td>{deviceOf(r.user_agent)}</td><td>{r.two_factor ? "yes" : "no"}</td></tr>)}</tbody>
      </table>
      <button className="btn ghost sm" style={{ marginTop: 10 }} onClick={out}>Sign out everywhere</button>
    </div>
  );
}

// Two-factor sign-in with an authenticator app (Google or Microsoft Authenticator,
// or a password manager): scan the QR code, then type the code the app shows.
function TwoFactor({ session, onToken }: { session: Session; onToken: (t: string) => void }) {
  const [state, setState] = useState<{ enabled: boolean; required: boolean } | null>(null);
  const [setup, setSetup] = useState<{ secret: string; qr: string } | null>(null);
  const [code, setCode] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  useEffect(() => { api.twoFactorStatus(session).then(setState).catch(() => setState({ enabled: false, required: false })); }, [session]);

  const start = async () => {
    setMsg(null);
    try {
      const r = await api.twoFactorSetup(session);
      setSetup({ secret: r.secret, qr: await QRCode.toDataURL(r.otpauth_uri, { margin: 1, width: 220 }) });
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };
  const confirm = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      onToken(await api.twoFactorConfirm(session, code.replace(/\s/g, "")));
      setSetup(null);
      setCode("");
      setState({ enabled: true, required: state?.required ?? false });
      setMsg({ ok: true, text: "Two-factor sign-in is on. From now on you sign in with your password and a code from the app." });
    } catch (e2) {
      setMsg({ ok: false, text: e2 instanceof Error ? e2.message : String(e2) });
    }
  };

  return (
    <section className="card" style={{ maxWidth: 520, marginTop: 16 }} aria-labelledby="tf-h">
      <h2 id="tf-h">Two-factor sign-in</h2>
      {state?.enabled
        ? <p className="sub"><span className="pill ok">on</span> You sign in with your password and a 6-digit code from your authenticator app. {lostPhone(session.role)}</p>
        : <p className="sub">Adds a 6-digit code from an app on your phone to your password, so a stolen password is not enough. {state?.required ? "Required for your account." : "Recommended for everyone; required for admins."}</p>}
      {!state?.enabled && !setup && <button className="btn" onClick={start}>Set up two-factor sign-in</button>}
      {setup && (
        <form onSubmit={confirm} style={{ display: "grid", gap: 12, marginTop: 8 }}>
          <ol className="sub" style={{ margin: 0, paddingLeft: 18, lineHeight: 1.6 }}>
            <li>Open Google Authenticator, Microsoft Authenticator or your password manager.</li>
            <li>Scan this code, or type the key below.</li>
            <li>Enter the 6-digit code the app shows.</li>
          </ol>
          <img src={setup.qr} width={220} height={220} alt="QR code for your authenticator app" style={{ border: "1px solid var(--line)", borderRadius: 12 }} />
          <div className="mono" style={{ wordBreak: "break-all" }} aria-label="Set-up key">{setup.secret.replace(/(.{4})/g, "$1 ").trim()}</div>
          <label>Code from the app<input value={code} onChange={(e) => setCode(e.target.value)} inputMode="numeric" autoComplete="one-time-code" maxLength={7} required placeholder="123 456" /></label>
          <div><button className="btn">Turn on</button></div>
        </form>
      )}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </section>
  );
}

// Alert emails: each clinic admin and clinician decides whether safety alerts for
// their clinic's patients reach their inbox. Emails name a patient only by their
// Thelivu ID; details stay in the portal.
function AlertEmails({ session }: { session: Session }) {
  const [on, setOn] = useState<boolean | null>(null);
  const [digest, setDigest] = useState(false);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  useEffect(() => {
    launchApi.notifications(session).then(setOn).catch((e) => setMsg({ ok: false, text: String(e.message ?? e) }));
    launchApi.digest(session).then(setDigest).catch(() => undefined);
  }, [session]);
  const toggleDigest = async (next: boolean) => {
    try {
      await launchApi.setDigest(session, next);
      setDigest(next);
      setMsg({ ok: true, text: next ? "Routine alerts now come as one email each morning at 8. \"Not feeling well\" alerts still come at once." : "Each alert is emailed as it happens." });
    } catch (e) { setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) }); }
  };
  const toggle = async (next: boolean) => {
    try {
      await launchApi.setNotifications(session, next);
      setOn(next);
      setMsg({ ok: true, text: next ? "Alert emails are on." : "Alert emails are off. You still see every alert under Safety alerts." });
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };
  return (
    <div className="card" style={{ maxWidth: 520, marginTop: 16 }}>
      <h2>Alert emails</h2>
      <div className="sub">An email when one of your clinic's patients presses "I'm not feeling well", or has not played for several days.</div>
      {on !== null && <label className="check" style={{ marginTop: 10 }}>
        <input type="checkbox" checked={on} onChange={(e) => toggle(e.target.checked)} /> Email me about alerts</label>}
      {on && <label className="check" style={{ marginTop: 6 }}>
        <input type="checkbox" checked={digest} onChange={(e) => toggleDigest(e.target.checked)} /> Send routine alerts (stopped playing, results dropped) as one email each morning. "I'm not feeling well" always comes at once.</label>}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </div>
  );
}

// Whether the owner sees patients' names. Off by default: the clinic is most likely
// the data fiduciary and the owner its processor (GAP-REGISTER G-101).
function OwnerNames({ session }: { session: Session }) {
  const [on, setOn] = useState<boolean | null>(null);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  useEffect(() => { launchApi.access(session).then((a) => setOn(a.patient_names)).catch((e) => setMsg({ ok: false, text: String(e.message ?? e) })); }, [session]);
  const toggle = async (next: boolean) => {
    if (next && !(await confirmAction("Show patients' names to the owner's accounts? Do this only after your lawyer has confirmed that the owner may see them. The change is recorded in the audit trail.", "Show names"))) return;
    try {
      await launchApi.setOwnerNames(session, next);
      setOn(next);
      setMsg({ ok: true, text: next ? "Owner accounts now see patients' names." : "Owner accounts now see pseudonyms (P-…) only." });
    } catch (e) {
      setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });
    }
  };
  return (
    <div className="card" style={{ maxWidth: 520, marginTop: 16 }}>
      <h2>Patients' names in the owner's view</h2>
      <div className="sub">By default you see each patient as a pseudonym such as P-3F9A21C0. Clinics always see their own patients' names.</div>
      {on !== null && <label className="check" style={{ marginTop: 10 }}>
        <input type="checkbox" checked={on} onChange={(e) => toggle(e.target.checked)} /> Show patients' names to owner accounts</label>}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </div>
  );
}

/** Who can turn two-factor off when the phone is lost: for clinic staff their clinic
 *  admin (or the owner); for the owner's team another owner account, or, when there is
 *  none, whoever runs the server (the reset-2fa command, docs/operations/SUPPORT.md). */
export function lostPhone(role: Session["role"]): string {
  if (role.startsWith("platform_")) {
    return "If you lose the phone, another owner account can reset it from Staff; if there is none, the person who runs the server can (the reset-2fa command). Keeping a second owner account avoids that.";
  }
  return role === "clinic_admin"
    ? "If you lose the phone, another clinic admin or the Thelivu owner can reset it from Staff."
    : "If you lose the phone, ask your clinic admin to reset it.";
}
