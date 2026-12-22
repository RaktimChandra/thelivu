// One invoice, laid out to print or save as PDF from the browser. Everything shown
// comes from the copy stored when the invoice was issued, so a reprint years later
// matches the original.
import { FormEvent, useEffect, useState } from "react";
import { can } from "../lib/roles";
import { Link, useParams } from "react-router";
import { launchApi, rupees } from "../api/launch";
import { confirmAction } from "../lib/confirm";
import { toPaise } from "./Billing";
import type { CreditNote, Invoice, Party, Session } from "../api/types";

const pct = (bp: number) => `${(bp / 100).toLocaleString("en-IN")}%`;

/** A credit note, laid out to print on its own (it is a GST document too). */
function CreditNotePrint({ inv, c }: { inv: Invoice; c: CreditNote }) {
  return (
    <article className="card invoice credit-note" aria-label={`Credit note ${c.number}`}>
      <header style={{ display: "flex", justifyContent: "space-between", gap: 16 }}>
        <div><h2 style={{ margin: 0 }}>Credit note</h2><div className="mono">{c.number}</div></div>
        <div style={{ textAlign: "right" }}><div>Issued {c.issued_on}</div><div>Against invoice {inv.number} of {inv.issued_on}</div></div>
      </header>
      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 24, margin: "14px 0" }}>
        <PartyBlock label="From" p={inv.seller} />
        <PartyBlock label="To" p={inv.buyer} />
      </div>
      <table className="tbl">
        <tbody>
          <tr><td>Reason: {c.reason}</td><td style={{ textAlign: "right" }}>{rupees(c.subtotal_paise)}</td></tr>
          {c.cgst_paise > 0 && <tr><td>CGST {pct(inv.gst_bp / 2)}</td><td style={{ textAlign: "right" }}>{rupees(c.cgst_paise)}</td></tr>}
          {c.sgst_paise > 0 && <tr><td>SGST {pct(inv.gst_bp / 2)}</td><td style={{ textAlign: "right" }}>{rupees(c.sgst_paise)}</td></tr>}
          {c.igst_paise > 0 && <tr><td>IGST {pct(inv.gst_bp)}</td><td style={{ textAlign: "right" }}>{rupees(c.igst_paise)}</td></tr>}
          <tr><th>Total credited</th><th style={{ textAlign: "right" }}>{rupees(c.total_paise)}</th></tr>
        </tbody>
      </table>
    </article>
  );
}

function CreditForm({ session, inv, onDone }: { session: Session; inv: Invoice; onDone: (t: string) => void }) {
  const [amount, setAmount] = useState("");
  const [reason, setReason] = useState("");
  const [msg, setMsg] = useState("");
  const save = async (e: FormEvent) => {
    e.preventDefault();
    const p = toPaise(amount);
    if (!(p > 0)) return setMsg("Enter the amount to credit before GST, in rupees.");
    if (!(await confirmAction(`Issue a credit note of ${rupees(p)} plus GST against ${inv.number}? Credit notes are numbered tax documents and cannot be deleted.`, "Issue credit note"))) return;
    try { const c = await launchApi.issueCreditNote(session, inv.id, p, reason.trim()); onDone(`Credit note ${c.number} issued for ${rupees(c.total_paise)}.`); }
    catch (e2) { setMsg(e2 instanceof Error ? e2.message : String(e2)); }
  };
  return (
    <form onSubmit={save} className="card no-print" style={{ marginTop: 12 }} aria-labelledby="cn-h">
      <h2 id="cn-h">Issue a credit note</h2>
      <div className="sub">To reduce what this invoice asks for: a wrong amount, a discount agreed later, or days the service was not delivered. GST is worked out at the invoice's rate. If the clinic has already paid in full, arrange the refund separately.</div>
      <div className="row-btns" style={{ marginTop: 10, alignItems: "flex-end" }}>
        <label>Amount before GST (₹)<input inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} required /></label>
        <label style={{ flex: 1 }}>Reason (printed on the credit note)<input value={reason} onChange={(e) => setReason(e.target.value)} minLength={5} maxLength={300} required /></label>
        <button className="btn sm">Issue credit note</button>
      </div>
      {msg && <div className="msg err" role="alert">{msg}</div>}
    </form>
  );
}

function PartyBlock({ label, p }: { label: string; p: Party }) {
  return (
    <div>
      <div className="inline">{label}</div>
      <b>{p.name}</b>
      <div style={{ whiteSpace: "pre-line" }}>{p.address}</div>
      {p.gstin && <div>GSTIN {p.gstin}</div>}
      <div className="inline">State code {p.state_code}</div>
    </div>
  );
}

export default function InvoiceView({ session }: { session: Session }) {
  const { id = "" } = useParams();
  const [inv, setInv] = useState<Invoice | null>(null);
  const [err, setErr] = useState("");
  const [note, setNote] = useState("");
  const [removing, setRemoving] = useState<number | null>(null);
  const [why, setWhy] = useState("");
  const load = () => launchApi.invoice(session, id).then(setInv).catch((e) => setErr(e instanceof Error ? e.message : String(e)));
  useEffect(() => { load(); }, [session, id]); // eslint-disable-line react-hooks/exhaustive-deps
  if (err) return <div className="card msg err" role="alert">{err}</div>;
  if (!inv) return <div className="empty">Loading…</div>;
  const owner = can(session.role).billingWrite;
  const done = (t: string) => { setNote(t); load(); };
  const removePayment = async (e: FormEvent) => {
    e.preventDefault();
    if (!removing) return;
    try { await launchApi.removeReceipt(session, inv.id, removing, why.trim()); setRemoving(null); setWhy(""); done("Payment removed; the invoice is open again for that amount."); }
    catch (e2) { setNote(e2 instanceof Error ? e2.message : String(e2)); }
  };
  const months = Math.round((Date.parse(inv.period_end) - Date.parse(inv.period_start)) / (30.44 * 86400e3));
  return (
    <div className="invoice-page">
      <div className="row-btns no-print" style={{ marginBottom: 12 }}>
        <Link to="/billing" className="btn ghost sm">Back to billing</Link>
        <button className="btn sm" onClick={() => window.print()}>Print</button>
        {!session.demo && <button className="btn ghost sm" onClick={async () => {
          try {
            const a = document.createElement("a");
            a.href = URL.createObjectURL(await launchApi.invoicePdf(session, inv.id));
            a.download = `Thelivu-${inv.number.replace(/[/\\ ]/g, "-")}.pdf`;
            a.click();
            setTimeout(() => URL.revokeObjectURL(a.href), 1000);
          } catch (e) { setNote(e instanceof Error ? e.message : String(e)); }
        }}>Download PDF</button>}
      </div>
      <article className="card invoice" aria-label={`${inv.title} ${inv.number}`}>
        <header style={{ display: "flex", justifyContent: "space-between", gap: 16, alignItems: "flex-start" }}>
          <div><h1 style={{ margin: 0 }}>{inv.title}</h1><div className="mono">{inv.number}</div></div>
          <div style={{ textAlign: "right" }}>
            <div>Issued {inv.issued_on}</div><div>Due {inv.due_on}</div>
            {inv.po_number && <div>Your PO no. <b>{inv.po_number}</b></div>}
            {inv.status === "paid" && <div className="pill ok">Settled {inv.paid_on}</div>}
            {inv.status === "void" && <div className="pill no">VOID: {inv.void_reason}</div>}
          </div>
        </header>
        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 24, margin: "20px 0" }}>
          <PartyBlock label="From" p={inv.seller} />
          <PartyBlock label="Bill to" p={inv.buyer} />
        </div>
        <div className="inline" style={{ marginBottom: 8 }}>Place of supply: state code {inv.buyer.state_code}</div>
        <table className="tbl">
          <thead><tr><th>Description</th><th>SAC</th><th style={{ textAlign: "right" }}>Amount</th></tr></thead>
          <tbody>
            <tr><td>Thelivu clinic subscription, {inv.period_start} to {inv.period_end}{months > 1 ? ` (${months} months)` : ""}</td>
              <td>{inv.sac_code || "–"}</td><td style={{ textAlign: "right" }}>{rupees(inv.subtotal_paise)}</td></tr>
            {inv.cgst_paise > 0 && <tr><td colSpan={2}>CGST {pct(inv.gst_bp / 2)}</td><td style={{ textAlign: "right" }}>{rupees(inv.cgst_paise)}</td></tr>}
            {inv.sgst_paise > 0 && <tr><td colSpan={2}>SGST {pct(inv.gst_bp / 2)}</td><td style={{ textAlign: "right" }}>{rupees(inv.sgst_paise)}</td></tr>}
            {inv.igst_paise > 0 && <tr><td colSpan={2}>IGST {pct(inv.gst_bp)}</td><td style={{ textAlign: "right" }}>{rupees(inv.igst_paise)}</td></tr>}
            <tr><th colSpan={2}>Total</th><th style={{ textAlign: "right" }}>{rupees(inv.total_paise)}</th></tr>
          </tbody>
        </table>
        {inv.title === "Bill of supply" && <p className="inline">The supplier is not registered for GST; no GST is charged.</p>}
        {inv.payment_note && <p><b>How to pay:</b> {inv.payment_note}</p>}
        <p className="inline">Please quote {inv.number} with your payment. This document was generated by the Thelivu portal.</p>
      </article>
      {note && <div className="msg ok no-print" role="status" style={{ marginTop: 12 }}>{note}</div>}
      {inv.status !== "void" && (inv.received_paise + inv.tds_paise + inv.credited_paise > 0 || owner) && (
        <div className="card no-print" style={{ marginTop: 12 }} role="region" aria-label="Payments and credit notes">
          <h2>Payments and credit notes</h2>
          <table className="tbl">
            <thead><tr><th>Date</th><th>What</th><th>Reference</th><th style={{ textAlign: "right" }}>Amount</th>{owner && <th />}</tr></thead>
            <tbody>
              {(inv.payments ?? []).map((p) => <tr key={`p${p.id}`}><td>{p.received_on}</td>
                <td>Payment{p.tds_paise ? ` (incl. TDS ${rupees(p.tds_paise)})` : ""}</td><td className="mono">{p.ref}</td>
                <td style={{ textAlign: "right" }}>{rupees(p.amount_paise + p.tds_paise)}</td>
                {owner && <td style={{ textAlign: "right" }}>{removing === p.id
                  ? <form className="row-btns" onSubmit={removePayment} style={{ justifyContent: "flex-end" }}>
                      <input value={why} onChange={(e) => setWhy(e.target.value)} minLength={5} maxLength={300} required autoFocus
                        aria-label={`Why remove the payment ${p.ref}`} placeholder="Why? e.g. cheque bounced" />
                      <button className="btn sm">Remove</button><button type="button" className="btn ghost sm" onClick={() => setRemoving(null)}>Cancel</button>
                    </form>
                  : <button className="btn ghost sm" aria-label={`Remove the payment ${p.ref}`} onClick={() => { setRemoving(p.id); setWhy(""); }}>Remove</button>}</td>}</tr>)}
              {(inv.credit_notes ?? []).map((c) => <tr key={c.id}><td>{c.issued_on}</td><td>Credit note: {c.reason}</td><td className="mono">{c.number}</td>
                <td style={{ textAlign: "right" }}>{rupees(c.total_paise)}</td>{owner && <td />}</tr>)}
              <tr className="group"><td colSpan={3}>Still due</td><td style={{ textAlign: "right" }}>{rupees(inv.balance_paise)}</td>{owner && <td />}</tr>
            </tbody>
          </table>
        </div>)}
      {(inv.credit_notes ?? []).map((c) => <div key={c.id} style={{ marginTop: 12 }}><CreditNotePrint inv={inv} c={c} /></div>)}
      {owner && inv.status !== "void" && inv.credited_paise < inv.total_paise && <CreditForm session={session} inv={inv} onDone={done} />}
    </div>
  );
}
