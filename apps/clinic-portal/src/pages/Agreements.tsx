// Shown instead of the portal when the owner has published agreements that this staff
// member, or their clinic, has not accepted yet. Accepting is a deliberate act: read,
// tick, accept. Each acceptance is stored with the version, who accepted and when.
import { useEffect, useState } from "react";
import { api } from "../api/client";
import { Markdown } from "../lib/markdown";
import type { LegalDocument, Session } from "../api/types";
import { KIND_NAMES } from "../lib/legalKinds";

export default function Agreements({ session, onDone, onSignOut }: { session: Session; onDone: () => void; onSignOut: () => void }) {
  const [rows, setRows] = useState<LegalDocument[] | null>(null);
  const [ticked, setTicked] = useState<Record<string, boolean>>({});
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const load = async () => {
    try {
      const p = await api.legalPending(session);
      if (p.length === 0) onDone();
      setRows(p);
    } catch (e) { setErr(e instanceof Error ? e.message : String(e)); }
  };
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps

  const mine = (rows ?? []).filter((d) => d.can_sign);
  const waiting = (rows ?? []).filter((d) => !d.can_sign);
  const accept = async () => {
    setBusy(true); setErr("");
    try {
      for (const d of mine) await api.acceptLegal(session, d.id);
      await load();
    } catch (e) { setErr(e instanceof Error ? e.message : String(e)); }
    setBusy(false);
  };

  return (
    <main className="main" style={{ maxWidth: 860, margin: "0 auto" }}>
      <div className="head"><div><h1>Before you continue</h1>
        <div className="sub">Please read and accept the following. You only need to do this once for each new version.</div></div>
        <button className="btn ghost sm" onClick={onSignOut}>Sign out</button></div>
      {rows === null && !err && <p className="sub">Loading…</p>}
      {mine.map((d) => (
        <section key={d.id} className="card" style={{ marginBottom: 16 }} aria-labelledby={`h-${d.id}`}>
          <h2 id={`h-${d.id}`} style={{ marginTop: 0 }}>{d.title}</h2>
          <div className="sub" style={{ marginBottom: 8 }}>Version {d.version} · {d.party === "clinic" ? "You are accepting this on behalf of your clinic." : "You are accepting this for yourself."}</div>
          <div className="doc-box" tabIndex={0} role="region" aria-label={`${d.title}, text`}><Markdown text={d.body ?? ""} /></div>
          <label className="inline" style={{ marginTop: 12, display: "flex", gap: 8, alignItems: "center" }}>
            <input type="checkbox" checked={!!ticked[d.id]} onChange={(e) => setTicked({ ...ticked, [d.id]: e.target.checked })} />
            I have read and agree to the {KIND_NAMES[d.kind].name.toLowerCase()}{d.party === "clinic" ? ", and I am authorised to accept it for my clinic" : ""}.
          </label>
        </section>
      ))}
      {waiting.length > 0 && (
        <div className="card" style={{ marginBottom: 16 }}>
          <h2 style={{ marginTop: 0 }}>Waiting for your clinic admin</h2>
          <p>Your clinic admin must accept {waiting.map((d) => `the ${KIND_NAMES[d.kind].name.toLowerCase()}`).join(" and ")} before anyone at your clinic can use Thelivu. Please ask them to sign in.</p>
          <button className="btn ghost sm" onClick={load}>Check again</button>
        </div>
      )}
      {mine.length > 0 && (
        <button className="btn" disabled={busy || !mine.every((d) => ticked[d.id])} onClick={accept}>
          {busy ? "Saving…" : mine.length > 1 ? `Accept all ${mine.length}` : "Accept"}
        </button>
      )}
      {err && <div className="msg err" role="alert" style={{ marginTop: 12 }}>{err}</div>}
    </main>
  );
}
