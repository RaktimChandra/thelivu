// Email delivery (owner only; GAP G-057, G-058). Password links, invitations,
// alerts and invoices go out by email. This page shows emails that are stuck or
// were given up, lets the owner send one again once the cause is fixed, and keeps
// the list of addresses that bounced or complained, which are not mailed again.
import { FormEvent, useEffect, useState } from "react";
import { launchApi } from "../api/launch";
import { confirmAction } from "../lib/confirm";
import { ago } from "../lib/format";
import type { MailHealth, Session } from "../api/types";

const KIND: Record<string, string> = {
  password_reset: "Password link", invite: "Invitation", alert: "Alert", escalation: "Alert escalation", invoice: "Invoice",
};
const REASON: Record<string, string> = { bounce: "Bounced", complaint: "Marked as spam", manual: "Blocked by you" };

/** One line for the Overview: null when all is well. */
export function mailWarning(m: MailHealth["health"], now = Date.now()): string | null {
  const parts: string[] = [];
  if (m.failed > 0) parts.push(`${m.failed} email${m.failed === 1 ? " was" : "s were"} not delivered`);
  if (m.retrying > 0) parts.push(`${m.retrying} ${m.retrying === 1 ? "is" : "are"} being retried`);
  if (m.oldest_queued && now - Date.parse(m.oldest_queued) > 15 * 60e3) parts.push("emails have waited over 15 minutes to go out");
  return parts.length ? parts.join("; ") : null;
}

export default function Email({ session }: { session: Session }) {
  const [data, setData] = useState<MailHealth | null>(null);
  // Support staff see delivery; only the owner resends, blocks or unblocks.
  const owner = session.role === "platform_admin";
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [block, setBlock] = useState({ email: "", detail: "" });
  const load = () => launchApi.mail(session).then(setData).catch((e) => setMsg({ ok: false, text: String(e.message ?? e) }));
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps
  const act = async (f: () => Promise<void>, ok: string) => {
    try { await f(); setMsg({ ok: true, text: ok }); load(); }
    catch (e) { setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) }); }
  };
  const addBlock = async (e: FormEvent) => {
    e.preventDefault();
    await act(() => launchApi.mailBlock(session, block.email.trim(), block.detail.trim()), `${block.email.trim()} will not be emailed.`);
    setBlock({ email: "", detail: "" });
  };
  const h = data?.health;
  const warn = h ? mailWarning(h) : null;
  return (
    <>
      <div className="head"><div><h1>Email delivery</h1>
        <div className="sub">Password links, invitations, safety alerts and invoices go out by email. Check here when someone says an email never came.</div></div></div>
      {h && <div className={`card ${warn ? "review" : ""}`} style={{ marginBottom: 16 }} role="status" aria-live="polite">
        <b>{warn ? `Attention: ${warn}.` : "All emails are going out normally."}</b>
        <div className="sub" style={{ marginTop: 4 }}>Waiting to send: {h.queued} · being retried: {h.retrying} · not delivered (30 days): {h.failed} · blocked addresses: {h.suppressed}</div>
      </div>}
      <div className="card" style={{ padding: 0, marginBottom: 16 }}>
        <h2 style={{ padding: "14px 16px 0" }}>Emails with a problem</h2>
        <table>
          <thead><tr><th>To</th><th>What</th><th>When</th><th>Tries</th><th>Problem</th><th /></tr></thead>
          <tbody>{(data?.problems ?? []).map((p) => (
            <tr key={p.id}>
              <td className="mono">{p.to}</td><td>{KIND[p.kind] ?? p.kind}</td><td>{ago(p.created_at)}</td><td>{p.attempts}</td>
              <td style={{ maxWidth: 320 }}>{p.suppressed ? `Not sent: this address is blocked (${(REASON[p.suppressed] ?? p.suppressed).toLowerCase()})` : p.last_error}</td>
              <td style={{ textAlign: "right" }}>{owner && p.attempts >= 8 && !p.suppressed && !["password_reset", "invite"].includes(p.kind) &&
                <button className="btn ghost sm" onClick={() => act(() => launchApi.mailRetry(session, p.id), "It will be sent again within a minute.")}>Send again</button>}</td>
            </tr>
          ))}</tbody>
        </table>
        {data && data.problems.length === 0 && <div className="empty">No problems in the last 30 days.</div>}
        <p className="sub" style={{ padding: "0 16px 14px" }}>Password links and invitations are never sent again from here, because they expire: send a new one from the Staff page. The email's text is never shown here.</p>
      </div>
      <div className="card" style={{ padding: 0, marginBottom: 16 }}>
        <h2 style={{ padding: "14px 16px 0" }}>Blocked addresses</h2>
        <table>
          <thead><tr><th>Address</th><th>Why</th><th>Detail</th><th>Since</th><th /></tr></thead>
          <tbody>{(data?.suppressions ?? []).map((x) => (
            <tr key={x.email}>
              <td className="mono">{x.email}</td><td>{REASON[x.reason]}</td><td>{x.detail || "–"}</td><td>{ago(x.created_at)}</td>
              <td style={{ textAlign: "right" }}>{owner && <button className="btn ghost sm" aria-label={`Unblock ${x.email}`} onClick={async () => {
                if (await confirmAction(`Email ${x.email} again? Do this only after the address was fixed or the person asked. Mailing an address that keeps bouncing can get the service's email suspended.`, "Unblock"))
                  await act(() => launchApi.mailUnblock(session, x.email), `${x.email} can be emailed again.`);
              }}>Unblock</button>}</td>
            </tr>
          ))}</tbody>
        </table>
        {data && data.suppressions.length === 0 && <div className="empty">No blocked addresses.</div>}
      </div>
      {owner && <form className="card" onSubmit={addBlock} aria-labelledby="block-h">
        <h2 id="block-h">Block an address</h2>
        <div className="sub">For example when a staff member has left and their mailbox is closed.</div>
        <div className="form" style={{ marginTop: 10 }}>
          <label>Email<input type="email" value={block.email} onChange={(e) => setBlock({ ...block, email: e.target.value })} required maxLength={200} /></label>
          <label className="wide" style={{ gridColumn: "span 2" }}>Note (optional)<input value={block.detail} maxLength={200} onChange={(e) => setBlock({ ...block, detail: e.target.value })} /></label>
          <div><button className="btn">Block</button></div>
        </div>
      </form>}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
    </>
  );
}
