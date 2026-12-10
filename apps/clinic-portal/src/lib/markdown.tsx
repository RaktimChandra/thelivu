// Minimal Markdown for legal documents: headings, paragraphs, lists (with [ ] boxes),
// tables, **bold** and *italic*. Rendered as React elements, never as raw HTML, so
// document text cannot inject markup or script.
import { Fragment, type ReactNode } from "react";

function inline(text: string): ReactNode[] {
  const out: ReactNode[] = [];
  const re = /(\*\*[^*]+\*\*|\*[^*]+\*|\{\{[A-Z_]+\}\})/g;
  let last = 0;
  let m: RegExpExecArray | null;
  while ((m = re.exec(text))) {
    if (m.index > last) out.push(text.slice(last, m.index));
    const t = m[0];
    if (t.startsWith("**")) out.push(<b key={m.index}>{inline(t.slice(2, -2))}</b>);
    else if (t.startsWith("{{")) out.push(<mark key={m.index} className="ph">{t}</mark>);
    else out.push(<i key={m.index}>{t.slice(1, -1)}</i>);
    last = m.index + t.length;
  }
  if (last < text.length) out.push(text.slice(last));
  return out;
}

export function Markdown({ text }: { text: string }) {
  const lines = text.replace(/\r/g, "").split("\n");
  const blocks: ReactNode[] = [];
  let i = 0;
  while (i < lines.length) {
    const l = lines[i];
    if (!l.trim()) { i++; continue; }
    const h = /^(#{1,3}) (.*)$/.exec(l);
    if (h) {
      const level = h[1].length;
      const Tag = (level === 1 ? "h2" : level === 2 ? "h3" : "h4") as "h2";
      blocks.push(<Tag key={i}>{inline(h[2])}</Tag>);
      i++;
      continue;
    }
    if (l.startsWith("|")) {
      const rows: string[][] = [];
      while (i < lines.length && lines[i].startsWith("|")) {
        const cells = lines[i].trim().replace(/^\||\|$/g, "").split("|").map((c) => c.trim());
        if (!cells.every((c) => /^:?-{2,}:?$/.test(c))) rows.push(cells);
        i++;
      }
      blocks.push(
        <table key={i} className="tbl md-table"><tbody>{rows.map((r, ri) => (
          <tr key={ri}>{r.map((c, ci) => (ri === 0 ? <th key={ci}>{inline(c)}</th> : <td key={ci}>{inline(c)}</td>))}</tr>
        ))}</tbody></table>,
      );
      continue;
    }
    if (/^(\s*[-*] |\s*\d+\.\d*\s)/.test(l)) {
      const ordered = /^\s*\d/.test(l);
      const items: string[] = [];
      while (i < lines.length && /^(\s*[-*] |\s*\d+\.\d*\s)/.test(lines[i])) {
        items.push(lines[i].replace(/^\s*([-*]|\d+\.\d*)\s+/, ""));
        i++;
      }
      const li = items.map((it, k) => {
        const box = /^\[( |x)\] /.exec(it);
        return <li key={k}>{box ? <><span aria-hidden="true">{box[1] === "x" ? "☑" : "☐"} </span>{inline(it.slice(4))}</> : inline(it)}</li>;
      });
      blocks.push(ordered ? <ol key={i}>{li}</ol> : <ul key={i}>{li}</ul>);
      continue;
    }
    const para: string[] = [];
    while (i < lines.length && lines[i].trim() && !/^(#|\||\s*[-*] |\s*\d+\.\d*\s)/.test(lines[i])) {
      para.push(lines[i]);
      i++;
    }
    blocks.push(<p key={i}>{para.map((x, k) => <Fragment key={k}>{k > 0 && " "}{inline(x)}</Fragment>)}</p>);
  }
  return <div className="md">{blocks}</div>;
}
