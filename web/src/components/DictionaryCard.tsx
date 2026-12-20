import type { DictionaryEntry } from "../api";

export function DictionaryCard({ entry, compact }: { entry: DictionaryEntry; compact?: boolean }) {
  const copy = (t: string) => { void navigator.clipboard?.writeText(t); };
  return (
    <article className={compact ? "dict compact" : "dict"} id={entry.id}>
      <h3><code>{entry.command}</code> <span className="tag">{entry.category}</span></h3>
      <p>{entry.summary}</p>
      <ul className="opts">
        {entry.top_options.map((o) => <li key={o.flag}><code>{o.flag}</code> — {o.description}</li>)}
      </ul>
      {entry.examples.map((x) => (
        <div className="example" key={x.code}>
          <div className="muted">{x.label}</div>
          <pre><code>{x.code}</code></pre>
          <button type="button" className="small" onClick={() => copy(x.code)}>コピー</button>
        </div>
      ))}
      {entry.danger_note && <p className="danger">⚠ {entry.danger_note}</p>}
    </article>
  );
}
