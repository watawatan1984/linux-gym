import { Fragment, type ReactNode } from "react";

// A deliberately tiny Markdown subset renderer for prompts written by us:
// paragraphs, indented code blocks, `inline code` and **bold**. It builds
// React elements only (no innerHTML), so content can never inject markup.

export function renderInline(text: string, keyPrefix = ""): ReactNode[] {
  const out: ReactNode[] = [];
  const re = /(`[^`]+`|\*\*[^*]+\*\*)/g;
  let last = 0;
  let m: RegExpExecArray | null;
  let i = 0;
  while ((m = re.exec(text)) !== null) {
    if (m.index > last) out.push(text.slice(last, m.index));
    const tok = m[0];
    if (tok.startsWith("`")) out.push(<code key={`${keyPrefix}c${i++}`}>{tok.slice(1, -1)}</code>);
    else out.push(<strong key={`${keyPrefix}b${i++}`}>{tok.slice(2, -2)}</strong>);
    last = m.index + tok.length;
  }
  if (last < text.length) out.push(text.slice(last));
  return out;
}

export function Markdown({ text }: { text: string }) {
  const blocks = text.replace(/\r\n/g, "\n").trim().split(/\n{2,}/);
  return (
    <div className="md">
      {blocks.map((b, bi) => {
        const lines = b.split("\n");
        if (lines.every((l) => l.startsWith("    ") || l.trim() === "")) {
          return <pre key={bi}><code>{lines.map((l) => l.slice(4)).join("\n")}</code></pre>;
        }
        return (
          <p key={bi}>
            {lines.map((l, li) => (
              <Fragment key={li}>{li > 0 && <br />}{renderInline(l, `${bi}-${li}-`)}</Fragment>
            ))}
          </p>
        );
      })}
    </div>
  );
}
