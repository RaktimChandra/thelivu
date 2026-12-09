// My account: change your own password. Other sessions end; this one continues.
import { useState } from "react";
import { api } from "../api/client";
import type { Session } from "../api/types";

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
      <div className="head"><div><h1>My account</h1><div className="sub">{session.name} · <span style={{ textTransform: "capitalize" }}>{session.role.replace("_", " ")}</span></div></div></div>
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
    </>
  );
}
