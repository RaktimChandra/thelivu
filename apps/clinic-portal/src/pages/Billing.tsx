// Billing. The owner sets each clinic's contract (fee, cycle, patient limit), issues
// GST invoices and records payments; a clinic admin sees their plan and invoices.
// Not paying never locks patients out: billing only caps new enrolments (ADR-0014).
import { Fragment, useEffect, useState } from "react";
import { OwnerTrends } from "../components/OwnerTrends";
import { can } from "../lib/roles";
import { Link } from "react-router";
import { launchApi, rupees } from "../api/launch";
import { confirmAction } from "../lib/confirm";
import type { BillingAccount, BillingAccountIn, BillingSettings, Invoice, MonthRow, Session } from "../api/types";

const STATES: [string, string][] = [["33", "Tamil Nadu"], ["29", "Karnataka"], ["32", "Kerala"], ["36", "Telangana"], ["37", "Andhra Pradesh"],
  ["34", "Puducherry"], ["27", "Maharashtra"], ["07", "Delhi"], ["19", "West Bengal"], ["24", "Gujarat"], ["09", "Uttar Pradesh"], ["08", "Rajasthan"]];
const stateName = (c: string) => STATES.find(([k]) => k === c)?.[1] ?? (c ? `state ${c}` : "not set");
const err = (e: unknown) => (e instanceof Error ? e.message : String(e));
// The date where the reader is (India), not in UTC: after midnight IST, UTC is still the day before.
const today = () => new Date().toLocaleDateString("en-CA");

function Status({ i }: { i: Invoice }) {
  if (i.status === "paid") return <span className="pill ok">settled {i.paid_on}</span>;
  if (i.status === "void") return <span className="pill no">void</span>;
  const part = i.balance_paise < i.total_paise ? `part paid, ${rupees(i.balance_paise)} left; ` : "";
  return i.due_on < today() ? <span className="pill warn">{part}overdue since {i.due_on}</span> : <span className="pill">{part}due {i.due_on}</span>;
}

/** Rupees typed by a person ("10,000.50") to paise. NaN when not a number. */
export function toPaise(v: string): number {
  const n = Number(v.replace(/[,₹\s]/g, ""));
  return v.trim() === "" ? 0 : Number.isFinite(n) ? Math.round(n * 100) : NaN;
}

/** India's financial year starts on 1 April. */
function fyStart(d = new Date()): string {
  const y = d.getMonth() < 3 ? d.getFullYear() - 1 : d.getFullYear();
  return `${y}-04-01`;
}

function download(blob: Blob, name: string) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}

/** Month-by-month report (GAP G-132) with CSV files for the accountant. The owner sees it
 *  as revenue across clinics; a clinic sees what it was billed and what it paid. */
function Report({ session, owner }: { session: Session; owner: boolean }) {
  const [from, setFrom] = useState(fyStart());
  const [to, setTo] = useState(today());
  const [rows, setRows] = useState<MonthRow[] | null>(null);
  const [msg, setMsg] = useState("");
  const show = async (e?: React.FormEvent) => {
    e?.preventDefault();
    try { setMsg(""); setRows(await launchApi.monthlyReport(session, from, to)); } catch (e2) { setMsg(err(e2)); }
  };
  const csv = async (kind: "monthly" | "register") => {
    try { download(await launchApi.reportCsv(session, kind, from, to), `thelivu-${kind}-${from}-to-${to}.csv`); } catch (e2) { setMsg(err(e2)); }
  };
  const sum = (k: keyof MonthRow) => (rows ?? []).reduce((n, r) => n + (r[k] as number), 0);
  return (
    <div className="card" style={{ marginTop: 16 }} role="region" aria-labelledby="report-h">
      <h2 id="report-h">{owner ? "Revenue report" : "Billing history"}</h2>
      <div className="sub">{owner
        ? "Invoiced by issue date, money and TDS by the date received, net of credit notes. The invoice register lists every invoice and credit note with GSTIN and tax split, for your accountant and the GST return."
        : "What Thelivu billed your clinic, by invoice date, and what you paid, by the date it was received, net of credit notes. The invoice register lists every invoice with GSTIN and tax split, for your accountant and your input tax credit."}</div>
      <form className="row-btns" onSubmit={show} style={{ marginTop: 10, alignItems: "flex-end" }}>
        <label>From<input type="date" value={from} onChange={(e) => setFrom(e.target.value)} required /></label>
        <label>To<input type="date" value={to} onChange={(e) => setTo(e.target.value)} required /></label>
        <button className="btn sm">Show</button>
        <button type="button" className="btn ghost sm" onClick={() => csv("monthly")}>Download summary (CSV)</button>
        <button type="button" className="btn ghost sm" onClick={() => csv("register")}>Download invoice register (CSV)</button>
        <button type="button" className="btn ghost sm" onClick={async () => {
          try { download(await launchApi.accountingCsv(session, from, to), `thelivu-accounting-${from}-to-${to}.csv`); } catch (e2) { setMsg(err(e2)); }
        }}>For Zoho Books or Tally (CSV)</button>
      </form>
      {msg && <div className="msg err" role="alert">{msg}</div>}
      {rows && (rows.length === 0 ? <div className="empty">Nothing invoiced, credited or received in this period.</div> :
        <table className="tbl" style={{ marginTop: 12 }}>
          <thead><tr><th>Month</th>{owner && <th>Clinic</th>}<th>Invoiced</th><th>Credit notes</th><th>Taxable value</th><th>GST</th><th>Received</th><th>TDS</th></tr></thead>
          <tbody>
            {rows.map((r) => <tr key={r.month + r.clinic_id}><td>{r.month}</td>{owner && <td>{r.clinic_name}</td>}<td>{rupees(r.invoiced_paise)}</td>
              <td>{rupees(r.credited_paise)}</td><td>{rupees(r.taxable_paise)}</td><td>{rupees(r.gst_paise)}</td><td>{rupees(r.received_paise)}</td><td>{rupees(r.tds_paise)}</td></tr>)}
            <tr className="group"><td colSpan={owner ? 2 : 1}>Total</td><td>{rupees(sum("invoiced_paise"))}</td><td>{rupees(sum("credited_paise"))}</td>
              <td>{rupees(sum("taxable_paise"))}</td><td>{rupees(sum("gst_paise"))}</td><td>{rupees(sum("received_paise"))}</td><td>{rupees(sum("tds_paise"))}</td></tr>
          </tbody>
        </table>)}
    </div>
  );
}

function SettingsForm({ session, onSaved }: { session: Session; onSaved: () => void }) {
  const [f, setF] = useState<BillingSettings | null>(null);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [open, setOpen] = useState(false);
  useEffect(() => {
    launchApi.billingSettings(session).then((x) => { setF(x); setOpen(!x.seller_name.trim() || !x.seller_address.trim() || !x.seller_state_code); })
      .catch((e) => setMsg({ ok: false, text: err(e) }));
  }, [session]);
  if (!f) return msg ? <div className="msg err">{msg.text}</div> : null;
  const set = (k: keyof BillingSettings, v: string | number) => setF({ ...f, [k]: v });
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    try { await launchApi.putBillingSettings(session, f); setMsg({ ok: true, text: "Saved. New invoices use these details." }); onSaved(); }
    catch (e2) { setMsg({ ok: false, text: err(e2) }); }
  };
  const missing = !f.seller_name.trim() || !f.seller_address.trim() || !f.seller_state_code;
  return (
    <details className="card" style={{ marginBottom: 16 }} open={open} onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary><h2 style={{ display: "inline" }}>Your business details</h2>{missing && <span className="pill warn" style={{ marginLeft: 8 }}>needed before the first invoice</span>}</summary>
      <form onSubmit={save}>
        <div className="sub">Printed on every invoice. Your accountant should confirm the GSTIN, state and SAC code. Without a GSTIN, documents are issued as a bill of supply with no GST.</div>
        <div className="form" style={{ marginTop: 10 }}>
          <label>Legal name<input value={f.seller_name} onChange={(e) => set("seller_name", e.target.value)} maxLength={160} /></label>
          <label style={{ gridColumn: "span 2" }}>Address<input value={f.seller_address} onChange={(e) => set("seller_address", e.target.value)} maxLength={400} /></label>
          <label>GSTIN<input value={f.seller_gstin} onChange={(e) => set("seller_gstin", e.target.value.toUpperCase().trim())} maxLength={15} placeholder="33ABCDE1234F1Z5" /></label>
          <label>State<select value={f.seller_state_code} onChange={(e) => set("seller_state_code", e.target.value)}>
            <option value="">Choose…</option>{STATES.map(([k, v]) => <option key={k} value={k}>{v} ({k})</option>)}</select></label>
          <label>SAC code<input value={f.sac_code} onChange={(e) => set("sac_code", e.target.value.trim())} maxLength={8} inputMode="numeric" /></label>
          <label>Invoice prefix<input value={f.invoice_prefix} onChange={(e) => set("invoice_prefix", e.target.value.toUpperCase())} maxLength={4} /></label>
          <label>Payment terms (days)<input type="number" min={0} max={90} value={f.payment_terms_days} onChange={(e) => set("payment_terms_days", Number(e.target.value))} /></label>
          <label style={{ gridColumn: "1 / -1" }}>How to pay (bank account or UPI, printed on invoices)<input value={f.payment_note} onChange={(e) => set("payment_note", e.target.value)} maxLength={600} /></label>
        </div>
        <div style={{ marginTop: 12 }}><button className="btn">Save business details</button></div>
        {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status">{msg.text}</div>}
      </form>
    </details>
  );
}

function AccountForm({ session, a, onDone }: { session: Session; a: BillingAccount; onDone: (text: string) => void }) {
  const [f, setF] = useState<BillingAccountIn>({ legal_name: a.legal_name, address: a.address, state_code: a.state_code, gstin: a.gstin,
    billing_email: a.billing_email ?? "", monthly_fee_paise: a.monthly_fee_paise, cycle_months: a.cycle_months, gst_bp: a.gst_bp,
    patient_limit: a.patient_limit, next_period_start: a.next_period_start, po_number: a.po_number ?? "" });
  const [msg, setMsg] = useState("");
  // Typed as people write rupees here ("12,000", "1,20,000"), not as a browser number field, which refuses commas.
  const [fee, setFee] = useState(a.monthly_fee_paise ? String(a.monthly_fee_paise / 100) : "");
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    const paise = toPaise(fee);
    if (Number.isNaN(paise) || paise < 0) { setMsg("Fee per month: type an amount in rupees, such as 12,000."); return; }
    try { await launchApi.putBillingAccount(session, a.clinic_id, { ...f, monthly_fee_paise: paise }); onDone(`${a.clinic_name}: billing saved.`); }
    catch (e2) { setMsg(err(e2)); }
  };
  return (
    <form onSubmit={save} style={{ padding: "4px 0 8px" }} aria-label={`Billing for ${a.clinic_name}`}>
      <div className="form">
        <label>Legal name on invoice<input value={f.legal_name} onChange={(e) => setF({ ...f, legal_name: e.target.value })} maxLength={160} /></label>
        <label style={{ gridColumn: "span 2" }}>Billing address<input value={f.address} onChange={(e) => setF({ ...f, address: e.target.value })} maxLength={400} /></label>
        <label>State<select value={f.state_code} onChange={(e) => setF({ ...f, state_code: e.target.value })}>
          <option value="">Choose…</option>{STATES.map(([k, v]) => <option key={k} value={k}>{v} ({k})</option>)}</select></label>
        <label>Clinic GSTIN (if any)<input value={f.gstin} onChange={(e) => setF({ ...f, gstin: e.target.value.toUpperCase().trim() })} maxLength={15} /></label>
        <label>Invoices go to (email)<input type="email" value={f.billing_email} onChange={(e) => setF({ ...f, billing_email: e.target.value.trim() })} /></label>
        <label>Fee per month (₹)<input inputMode="decimal" value={fee} placeholder="e.g. 12,000" onChange={(e) => setFee(e.target.value)} /></label>
        <label>Billed every<select value={f.cycle_months} onChange={(e) => setF({ ...f, cycle_months: Number(e.target.value) as BillingAccountIn["cycle_months"] })}>
          <option value={1}>month</option><option value={3}>3 months</option><option value={6}>6 months</option><option value={12}>year</option></select></label>
        <label>GST rate (%)<input type="number" min={0} max={28} step="0.01" value={f.gst_bp / 100} onChange={(e) => setF({ ...f, gst_bp: Math.round(Number(e.target.value) * 100) })} /></label>
        <label>Patient limit (empty = none)<input type="number" min={1} value={f.patient_limit ?? ""}
          onChange={(e) => setF({ ...f, patient_limit: e.target.value ? Number(e.target.value) : null })} /></label>
        <label>Next period starts<input type="date" value={f.next_period_start ?? ""} onChange={(e) => setF({ ...f, next_period_start: e.target.value || null })} /></label>
        <label style={{ gridColumn: "span 2" }}>Hospital's purchase order no. (printed on invoices)<input value={f.po_number} maxLength={60}
          onChange={(e) => setF({ ...f, po_number: e.target.value })} placeholder="e.g. PO/2026/118" /></label>
      </div>
      <div className="row-btns" style={{ marginTop: 10 }}><button className="btn sm">Save</button>
        <button type="button" className="btn ghost sm" onClick={() => onDone("")}>Cancel</button></div>
      {msg && <div className="msg err" role="alert">{msg}</div>}
    </form>
  );
}

function PaymentForm({ session, i, onDone }: { session: Session; i: Invoice; onDone: (text: string) => void }) {
  const [on, setOn] = useState(today());
  const [amount, setAmount] = useState((i.balance_paise / 100).toFixed(2));
  const [tds, setTds] = useState("");
  const [ref, setRef] = useState("");
  const [msg, setMsg] = useState("");
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    const a = toPaise(amount), t = toPaise(tds);
    if (Number.isNaN(a) || Number.isNaN(t) || a < 0 || t < 0 || a + t === 0) return setMsg("Enter the amount received and/or the TDS deducted, in rupees.");
    try {
      const out = await launchApi.recordReceipt(session, i.id, { received_on: on, amount_paise: a, tds_paise: t, ref: ref.trim(), note: "" });
      onDone(out.status === "paid" ? `${i.number} is settled.` : `Payment recorded. ${rupees(out.balance_paise)} is still due on ${i.number}.`);
    } catch (e2) { setMsg(err(e2)); }
  };
  return (
    <form onSubmit={save} aria-label={`Record payment for ${i.number}`}>
      <div className="row-btns" style={{ alignItems: "flex-end" }}>
        <label>Received on<input type="date" value={on} max={today()} onChange={(e) => setOn(e.target.value)} required /></label>
        <label>Amount received (₹)<input inputMode="decimal" value={amount} onChange={(e) => setAmount(e.target.value)} /></label>
        <label>TDS deducted (₹)<input inputMode="decimal" value={tds} onChange={(e) => setTds(e.target.value)} placeholder="0" /></label>
        <label>UTR, UPI or cheque number<input value={ref} onChange={(e) => setRef(e.target.value)} minLength={3} maxLength={120} required /></label>
        <button className="btn sm">Save payment</button><button type="button" className="btn ghost sm" onClick={() => onDone("")}>Cancel</button>
      </div>
      <div className="inline" style={{ marginTop: 6 }}>{rupees(i.balance_paise)} is due. Hospitals often pay in parts and deduct TDS (usually 10% of the fee): enter the TDS too, it counts towards the invoice. Keep the TDS certificate (Form 16A) for your income-tax return.</div>
      {msg && <div className="msg err" role="alert">{msg}</div>}
    </form>
  );
}

function VoidForm({ session, i, onDone }: { session: Session; i: Invoice; onDone: (text: string) => void }) {
  const [reason, setReason] = useState("");
  const [msg, setMsg] = useState("");
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    try { await launchApi.setPayment(session, i.id, { status: "void", void_reason: reason.trim() }); onDone(`${i.number} is void. Issue a corrected invoice if one is due.`); }
    catch (e2) { setMsg(err(e2)); }
  };
  return (
    <form onSubmit={save} className="row-btns" aria-label={`Void ${i.number}`}>
      <label style={{ flex: 1 }}>Why is {i.number} void? (kept with the invoice)<input value={reason} onChange={(e) => setReason(e.target.value)} minLength={5} maxLength={300} required /></label>
      <button className="btn sm">Void invoice</button><button type="button" className="btn ghost sm" onClick={() => onDone("")}>Cancel</button>
      {msg && <div className="msg err" role="alert">{msg}</div>}
    </form>
  );
}

export default function Billing({ session }: { session: Session }) {
  // The owner and the owner's billing staff see and run every clinic's billing.
  const owner = can(session.role).billingWrite;
  const [accounts, setAccounts] = useState<BillingAccount[] | null>(null);
  const [invoices, setInvoices] = useState<Invoice[]>([]);
  const [invTotal, setInvTotal] = useState(0);
  const [editing, setEditing] = useState("");
  const [paying, setPaying] = useState("");
  const [voiding, setVoiding] = useState("");
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const load = () => Promise.all([launchApi.billingAccounts(session), launchApi.invoicePage(session)])
    .then(([a, i]) => { setAccounts(a); setInvoices(i.invoices); setInvTotal(i.total); }).catch((e) => setMsg({ ok: false, text: err(e) }));
  const olderInvoices = () => launchApi.invoicePage(session, invoices.length)
    .then((r) => setInvoices([...invoices, ...r.invoices])).catch((e) => setMsg({ ok: false, text: err(e) }));
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps
  const done = (text: string) => { setEditing(""); setPaying(""); setVoiding(""); if (text) setMsg({ ok: true, text }); load(); };
  const issue = async (a: BillingAccount) => {
    const cycle = a.cycle_months === 1 ? "one month" : `${a.cycle_months} months`;
    if (!(await confirmAction(`Issue an invoice to ${a.clinic_name} for ${cycle} at ${rupees(a.monthly_fee_paise)} a month, plus GST? Invoice numbers cannot be reused; a mistake is voided, not deleted.`, "Issue invoice"))) return;
    try { const inv = await launchApi.issueInvoice(session, a.clinic_id); done(`Invoice ${inv.number} issued for ${rupees(inv.total_paise)}.`); }
    catch (e) { setMsg({ ok: false, text: err(e) }); }
  };
  const unpay = async (i: Invoice) => {
    if (!(await confirmAction(`Mark ${i.number} as unpaid again (for example, the payment bounced)? Every payment recorded against it is removed. To remove only one, open the invoice.`, "Mark unpaid"))) return;
    try { await launchApi.setPayment(session, i.id, { status: "issued" }); done(`${i.number} is unpaid again.`); }
    catch (e) { setMsg({ ok: false, text: err(e) }); }
  };
  if (!accounts) return msg ? <div className="card msg err">{msg.text}</div> : <div className="empty">Loading…</div>;
  const mine = accounts[0];
  return (
    <>
      <div className="head"><div><h1>Billing</h1><div className="sub">{owner
        ? "Each clinic's contract, invoices and payments. Patients are never locked out for non-payment; the patient limit only stops new enrolments."
        : "Your clinic's plan and invoices. Questions about an invoice: write to the Thelivu team."}</div></div></div>
      {owner && <SettingsForm session={session} onSaved={load} />}
      {!owner && mine && <div className="cards">
        <div className="card stat"><div className="k">Fee</div><div className="v">{mine.monthly_fee_paise ? rupees(mine.monthly_fee_paise) : "–"}</div><div className="n">per month, before GST</div></div>
        <div className="card stat"><div className="k">Billed every</div><div className="v">{mine.cycle_months === 12 ? "year" : mine.cycle_months === 1 ? "month" : `${mine.cycle_months} months`}</div><div className="n">{mine.next_period_start ? `next period from ${mine.next_period_start}` : "from the first invoice"}</div></div>
        <div className="card stat"><div className="k">Patients</div><div className="v">{mine.enrolled}{mine.patient_limit ? ` / ${mine.patient_limit}` : ""}</div><div className="n">{mine.patient_limit ? "active and paused, against your plan's limit" : "no limit on your plan"}</div></div>
        <div className={"card stat" + (mine.overdue_invoices ? " warn" : "")}><div className="k">Unpaid</div><div className="v">{rupees(mine.outstanding_paise)}</div><div className="n">{mine.overdue_invoices ? `${mine.overdue_invoices} overdue` : "nothing overdue"}</div></div>
      </div>}
      {owner && <div className="card" style={{ padding: 0, marginBottom: 16 }} role="region" aria-label="Clinic contracts" tabIndex={0}>
        <table>
          <thead><tr><th>Clinic</th><th>Fee / month</th><th>Cycle</th><th>Patients</th><th>Next period</th><th>Unpaid</th><th /></tr></thead>
          <tbody>{accounts.map((a) => (<Fragment key={a.clinic_id}>
            <tr>
              <td><b>{a.clinic_name}</b><div className="inline">{a.legal_name || "legal name not set"} · {stateName(a.state_code)}{a.gstin ? ` · ${a.gstin}` : ""}</div></td>
              <td>{a.monthly_fee_paise ? rupees(a.monthly_fee_paise) : <span className="inline">not set</span>}</td>
              <td>{a.cycle_months === 12 ? "yearly" : a.cycle_months === 1 ? "monthly" : `${a.cycle_months} months`}</td>
              <td>{a.enrolled}{a.patient_limit ? ` / ${a.patient_limit}` : ""}</td>
              <td>{a.next_period_start ?? <span className="inline">from first invoice</span>}</td>
              <td>{a.outstanding_paise ? rupees(a.outstanding_paise) : "–"}{a.overdue_invoices > 0 && <span className="pill warn" style={{ marginLeft: 6 }}>overdue</span>}</td>
              <td style={{ textAlign: "right" }}><div className="row-btns" style={{ justifyContent: "flex-end" }}>
                <button className="btn ghost sm" onClick={() => setEditing(editing === a.clinic_id ? "" : a.clinic_id)}>Edit</button>
                <button className="btn sm" onClick={() => issue(a)}>Issue invoice</button></div></td>
            </tr>
            {editing === a.clinic_id && <tr><td colSpan={7}><AccountForm session={session} a={a} onDone={done} /></td></tr>}
          </Fragment>))}</tbody>
        </table>
      </div>}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status" style={{ marginBottom: 12 }}>{msg.text}</div>}
      <div className="card" style={{ padding: 0 }} role="region" aria-label="Invoices" tabIndex={0}>
        <table>
          <thead><tr><th>Invoice</th>{owner && <th>Clinic</th>}<th>Period</th><th>Total</th><th>Still due</th><th>Status</th><th /></tr></thead>
          <tbody>{invoices.length === 0 && <tr><td colSpan={7} className="empty">No invoices yet.</td></tr>}
            {invoices.map((i) => (<Fragment key={i.id}>
              <tr>
                <td className="mono">{i.number}</td>{owner && <td>{i.clinic_name}</td>}
                <td>{i.period_start} to {i.period_end}</td><td>{rupees(i.total_paise)}</td>
                <td>{i.status === "void" ? "–" : rupees(i.balance_paise)}</td><td><Status i={i} /></td>
                <td style={{ textAlign: "right" }}><div className="row-btns" style={{ justifyContent: "flex-end" }}>
                  <Link className="btn ghost sm" to={`/billing/invoices/${i.id}`}>View / print</Link>
                  {owner && i.status === "issued" && <><button className="btn sm" onClick={() => setPaying(i.id)}>Record payment</button>
                    {i.balance_paise === i.total_paise && <button className="btn ghost sm" onClick={() => setVoiding(i.id)}>Void</button>}</>}
                  {owner && i.status === "paid" && <button className="btn ghost sm" onClick={() => unpay(i)}>Mark unpaid</button>}
                </div></td>
              </tr>
              {paying === i.id && <tr><td colSpan={7}><PaymentForm session={session} i={i} onDone={done} /></td></tr>}
              {voiding === i.id && <tr><td colSpan={7}><VoidForm session={session} i={i} onDone={done} /></td></tr>}
            </Fragment>))}</tbody>
        </table>
        {invTotal > invoices.length && <div className="row-btns" style={{ padding: "10px 16px", alignItems: "center" }}>
          <span className="sub">Showing {invoices.length} of {invTotal} invoices.</span>
          <button className="btn ghost sm" onClick={olderInvoices}>Show older</button></div>}
      </div>
      {session.role === "platform_billing" && <OwnerTrends session={session} />}
      <Report session={session} owner={owner} />
    </>
  );
}
