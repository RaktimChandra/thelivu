// Notices and agreements. The platform owner drafts each document from a shipped
// template, fills in the {{PLACEHOLDERS}}, and publishes it; publishing makes it the
// current version and retires the one before. Clinic staff read the published
// documents here; agreements they must accept appear on the Agreements screen.
import { useEffect, useMemo, useState } from "react";
import { can } from "../lib/roles";
import { api } from "../api/client";
import { confirmAction } from "../lib/confirm";
import { Markdown } from "../lib/markdown";
import type { LegalAcceptance, LegalDocument, LegalKind, LegalTemplate, Session } from "../api/types";
import { KIND_NAMES } from "../lib/legalKinds";

const KINDS = Object.keys(KIND_NAMES) as LegalKind[];
const LANG: Record<string, string> = { en: "English", ta: "Tamil", hi: "Hindi" };

function Status({ d }: { d: LegalDocument }) {
  if (d.status === "published") return <span className="pill ok">current</span>;
  if (d.status === "draft") return <span className="pill warn">draft</span>;
  return <span className="pill no">retired</span>;
}

export default function Legal({ session }: { session: Session }) {
  const owner = session.role === "platform_admin";
  const [docs, setDocs] = useState<LegalDocument[] | null>(null);
  const [templates, setTemplates] = useState<LegalTemplate[]>([]);
  const [acc, setAcc] = useState<LegalAcceptance[]>([]);
  const [sel, setSel] = useState<string | null>(null);
  const [doc, setDoc] = useState<LegalDocument | null>(null);
  const [ph, setPh] = useState<string[]>([]);
  const [edit, setEdit] = useState<{ version: string; title: string; body: string } | null>(null);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [tab, setTab] = useState<"documents" | "acceptances">("documents");
  const fail = (e: unknown) => setMsg({ ok: false, text: e instanceof Error ? e.message : String(e) });

  const load = async () => {
    try {
      setDocs(await api.legalDocuments(session));
      if (owner) setTemplates(await api.legalTemplates(session));
      if (can(session.role).audit) setAcc(await api.legalAcceptances(session));
    } catch (e) { fail(e); }
  };
  useEffect(() => { load(); }, [session]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!sel) { setDoc(null); return; }
    setEdit(null);
    api.legalDocument(session, sel).then((r) => { setDoc(r.document); setPh(r.placeholders); }).catch(fail);
  }, [sel, session]); // eslint-disable-line react-hooks/exhaustive-deps

  const missing = useMemo(() => (["clinic_agreement", "data_processing_agreement", "staff_terms", "patient_notice"] as LegalKind[])
    .filter((k) => docs !== null && !docs.some((d) => d.kind === k && d.status === "published")), [docs]);
  const byKind = useMemo(() => KINDS.map((k) => ({ k, rows: (docs ?? []).filter((d) => d.kind === k) })), [docs]);

  const newFromTemplate = async (t: LegalTemplate) => {
    const version = new Date().toISOString().slice(0, 7);
    let v = version, n = 1;
    while ((docs ?? []).some((d) => d.kind === t.kind && d.language === t.language && d.version === v)) v = `${version}.${n++}`;
    try {
      const id = await api.createLegal(session, { kind: t.kind, language: t.language, version: v, title: t.title, body: t.body });
      setMsg({ ok: true, text: `Draft created: ${t.title} (${LANG[t.language]}), version ${v}. Fill in the highlighted placeholders, then publish.` });
      await load();
      setSel(id);
    } catch (e) { fail(e); }
  };
  const save = async () => {
    if (!doc || !edit) return;
    try {
      await api.updateLegal(session, doc.id, edit);
      setMsg({ ok: true, text: "Draft saved." });
      const r = await api.legalDocument(session, doc.id);
      setDoc(r.document); setPh(r.placeholders); setEdit(null);
      load();
    } catch (e) { fail(e); }
  };
  const publish = async () => {
    if (!doc) return;
    const who = KIND_NAMES[doc.kind].who;
    if (!(await confirmAction(`Publish "${doc.title}" version ${doc.version}? It becomes the current version and cannot be edited afterwards. ${who}`, "Publish"))) return;
    try {
      await api.publishLegal(session, doc.id);
      setMsg({ ok: true, text: `Published. ${doc.kind === "patient_notice" ? "Patients will see it at their next sign-in." : "Staff will be asked to accept it at their next action."}` });
      const r = await api.legalDocument(session, doc.id);
      setDoc(r.document); setPh(r.placeholders);
      load();
    } catch (e) { fail(e); }
  };

  return (
    <>
      <div className="head"><div><h1>Notices &amp; agreements</h1>
        <div className="sub">{owner
          ? "Draft, fill in and publish the documents clinics, staff and patients agree to. Every version and every acceptance is kept."
          : "The current versions of the documents that apply to you and your clinic."}</div></div></div>
      {owner && (
        <div className="tabs" role="tablist" style={{ marginBottom: 12 }}>
          <button role="tab" aria-selected={tab === "documents"} className={`btn ${tab === "documents" ? "" : "ghost"} sm`} onClick={() => setTab("documents")}>Documents</button>{" "}
          <button role="tab" aria-selected={tab === "acceptances"} className={`btn ${tab === "acceptances" ? "" : "ghost"} sm`} onClick={() => setTab("acceptances")}>Acceptances ({acc.length})</button>
        </div>
      )}
      {msg && <div className={`msg ${msg.ok ? "ok" : "err"}`} role="status" style={{ marginBottom: 12 }}>{msg.text}</div>}
      {owner && tab === "documents" && missing.length > 0 && (
        <div className="msg err" style={{ marginBottom: 12 }}>
          Not published yet: {missing.map((k) => KIND_NAMES[k].name).join(", ")}. Publish these before real clinics and patients start; until then nobody is asked to accept them.
        </div>
      )}

      {tab === "acceptances" ? <Acceptances rows={acc} /> : (
        <div className="legal-grid">
          <div className="card doc-list" style={{ padding: 8 }}>
            {byKind.map(({ k, rows }) => (
              <div key={k}>
                <div className="k">{KIND_NAMES[k].name}</div>
                {rows.length === 0 && <div className="sub" style={{ padding: "2px 10px 6px" }}>{owner ? "None yet" : "Not published"}</div>}
                {rows.map((d) => (
                  <button key={d.id} className={sel === d.id ? "on" : ""} onClick={() => setSel(d.id)} aria-current={sel === d.id}>
                    {LANG[d.language]} · v{d.version} <Status d={d} />
                  </button>
                ))}
                {owner && templates.filter((t) => t.kind === k).map((t) => (
                  <button key={t.language} className="sub" onClick={() => newFromTemplate(t)}>+ New draft from template ({LANG[t.language]})</button>
                ))}
              </div>
            ))}
          </div>

          <div className="card">
            {!doc ? <p className="sub">{owner ? "Pick a document, or start a new draft from a template. Start with the clinic agreement, data processing agreement and staff terms: clinic staff cannot work until those are published and accepted." : "Pick a document to read it."}</p> : (
              <>
                <div style={{ display: "flex", justifyContent: "space-between", gap: 12, alignItems: "start", flexWrap: "wrap" }}>
                  <div><h2 style={{ margin: 0 }}>{doc.title}</h2>
                    <div className="sub">{KIND_NAMES[doc.kind].name} · {LANG[doc.language]} · version {doc.version} · <Status d={doc} />
                      {doc.published_at && ` · published ${new Date(doc.published_at).toLocaleDateString("en-IN")}`}</div>
                    <div className="sub" style={{ marginTop: 4 }}>{KIND_NAMES[doc.kind].who}</div></div>
                  {owner && doc.status === "draft" && !edit && (
                    <div style={{ display: "flex", gap: 8 }}>
                      <button className="btn ghost sm" onClick={() => setEdit({ version: doc.version, title: doc.title, body: doc.body ?? "" })}>Edit</button>
                      <button className="btn sm" onClick={publish} disabled={ph.length > 0} title={ph.length ? "Fill in every placeholder first" : ""}>Publish</button>
                    </div>
                  )}
                </div>
                {owner && doc.status === "draft" && doc.language !== "en" && (
                  <div className="msg err" style={{ margin: "12px 0" }}>
                    This is a machine-assisted {LANG[doc.language]} translation. Have a native speaker check it against the English version before you publish.
                  </div>
                )}
                {owner && doc.status === "draft" && ph.length > 0 && (
                  <div className="msg err" style={{ margin: "12px 0" }}>
                    Still to fill in before publishing: {ph.map((p) => <mark key={p} className="ph" style={{ marginRight: 4 }}>{p}</mark>)}
                    <div className="sub" style={{ marginTop: 6 }}>{"{{VERSION}}"} and {"{{DATE}}"} are filled in when you publish; {"{{CLINIC_NAME}}"} is filled with each patient's own clinic when the notice is shown.</div>
                  </div>
                )}
                {edit ? (
                  <div className="form" style={{ marginTop: 12 }}>
                    <label>Title<input value={edit.title} onChange={(e) => setEdit({ ...edit, title: e.target.value })} maxLength={200} /></label>
                    <label>Version<input value={edit.version} onChange={(e) => setEdit({ ...edit, version: e.target.value })} pattern="[A-Za-z0-9._\-]{1,32}" maxLength={32} /></label>
                    <label style={{ gridColumn: "1 / -1" }}>Text (Markdown)
                      <textarea className="doc-edit" value={edit.body} onChange={(e) => setEdit({ ...edit, body: e.target.value })} spellCheck />
                    </label>
                    <div style={{ display: "flex", gap: 8 }}>
                      <button className="btn" onClick={save}>Save draft</button>
                      <button className="btn ghost" onClick={() => setEdit(null)}>Cancel</button>
                    </div>
                  </div>
                ) : (
                  <div className="doc-box" style={{ marginTop: 12 }} tabIndex={0} role="region" aria-label={`${doc.title}, text`}><Markdown text={doc.body ?? ""} /></div>
                )}
              </>
            )}
          </div>
        </div>
      )}
    </>
  );
}

function Acceptances({ rows }: { rows: LegalAcceptance[] }) {
  if (!rows.length) return <div className="card"><p className="sub">No acceptances yet. They appear here as clinics, staff and patients accept published documents.</p></div>;
  return (
    <div className="card" style={{ padding: 0 }}>
      <table>
        <thead><tr><th>When</th><th>Document</th><th>Party</th><th>Clinic</th><th>Accepted by</th><th>Choices</th></tr></thead>
        <tbody>{rows.map((a, i) => (
          <tr key={i}>
            <td className="sub">{new Date(a.accepted_at).toLocaleString("en-IN")}</td>
            <td>{KIND_NAMES[a.kind]?.name ?? a.kind}<div className="sub">v{a.version} · {LANG[a.language] ?? a.language}</div></td>
            <td style={{ textTransform: "capitalize" }}>{a.party}{a.party_name ? <div className="sub">{a.party_name}</div> : null}</td>
            <td>{a.clinic_name ?? "—"}</td>
            <td>{a.accepted_by_name ?? "—"}</td>
            <td className="sub">{Object.keys(a.choices ?? {}).length ? Object.entries(a.choices).map(([k, v]) => `${k.replace("_", " ")}: ${v ? "yes" : "no"}`).join(", ") : "—"}</td>
          </tr>
        ))}</tbody>
      </table>
    </div>
  );
}
