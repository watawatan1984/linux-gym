import { useState } from "react";
import type { DictionaryEntry } from "../api";

function Example({ label, code }: { label: string; code: string }) {
  const [copied, setCopied] = useState(false);
  const copy = () => {
    void navigator.clipboard?.writeText(code).then(() => { setCopied(true); window.setTimeout(() => setCopied(false), 1500); }, () => undefined);
  };
  return (
    <div className="example">
      <div className="label">{label}</div>
      <pre><code>{code}</code></pre>
      <button type="button" className="small" onClick={copy} aria-label={`${label} の例をコピー`}>{copied ? "コピー済み" : "コピー"}</button>
    </div>
  );
}

export function DictionaryCard({ entry, compact }: { entry: DictionaryEntry; compact?: boolean }) {
  return (
    <article className={compact ? "dict compact" : "dict"} id={entry.id}>
      <h2><code>{entry.command}</code> <span className="tag">{entry.category}</span></h2>
      <p>{entry.summary}</p>
      <ul className="opts">
        {entry.top_options.map((o) => <li key={o.flag}><code>{o.flag}</code><span>{o.description}</span></li>)}
      </ul>
      {entry.examples.map((x) => <Example key={x.code} label={x.label} code={x.code} />)}
      {entry.danger_note && <p className="danger">注意: {entry.danger_note}</p>}
    </article>
  );
}
