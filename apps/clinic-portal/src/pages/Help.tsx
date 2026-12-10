// Help inside the portal (GAP G-093): the one-page quick guide, what changed in
// each release (G-178), and who to ask. The texts are copies of the documents in
// docs/guides and docs/release-notes; a test keeps them identical.
import { useEffect, useState } from "react";
import { Markdown } from "../lib/markdown";
import type { Session } from "../api/types";

const FILES = import.meta.glob("../help/*.md", { query: "?raw", import: "default" }) as Record<string, () => Promise<string>>;
const TABS = [["guide", "Quick guide", "../help/clinician-guide.md"], ["new", "What's new", "../help/whats-new.md"]] as const;

export default function Help({ session }: { session: Session }) {
  const [tab, setTab] = useState<"guide" | "new" | "contact">("guide");
  const [text, setText] = useState("");
  useEffect(() => {
    const f = TABS.find(([k]) => k === tab);
    if (f) FILES[f[2]]?.().then(setText).catch(() => setText(""));
  }, [tab]);
  const admin = session.role !== "clinician";
  return (
    <>
      <div className="head"><div><h1>Help</h1><div className="sub">How to use the portal, what changed recently, and who to ask.</div></div>
        <div className="tabs" role="tablist" aria-label="Help">
          {TABS.map(([k, label]) => <button key={k} role="tab" aria-selected={tab === k} className={tab === k ? "on" : ""} onClick={() => setTab(k)}>{label}</button>)}
          <button role="tab" aria-selected={tab === "contact"} className={tab === "contact" ? "on" : ""} onClick={() => setTab("contact")}>Who to ask</button>
        </div></div>
      <div className="card help" role="tabpanel">
        {tab === "contact" ? <>
          <h2>Who to ask</h2>
          <ol style={{ lineHeight: 1.7 }}>
            <li><b>A patient is unwell or at risk:</b> follow your clinic's safety procedure straight away. Thelivu does not contact patients.</li>
            <li><b>How to do something in the portal or the app:</b> {admin ? "the Quick guide tab; then the Thelivu support team." : "your clinic administrator; then the Quick guide tab."}</li>
            <li><b>Cannot sign in:</b> "Forgot your password?" on the sign-in page, or ask your clinic administrator to send a password link.</li>
            <li><b>Something looks wrong (figures, a missing patient, an error):</b> {admin ? "write to the Thelivu support team at the address in your clinic agreement" : "tell your clinic administrator"}, with the time and the patient's Thelivu ID. Never send a patient's name by email or chat.</li>
            <li><b>Privacy or data requests</b> (access, correction, erasure, a complaint): your clinic's grievance officer, named in the patient notice under Agreements.</li>
          </ol>
          <p className="sub">Your sign-in: {session.name} ({session.role.replace("_", " ")}).</p>
        </> : text ? <Markdown text={text} /> : <div className="empty">Loading…</div>}
      </div>
    </>
  );
}
