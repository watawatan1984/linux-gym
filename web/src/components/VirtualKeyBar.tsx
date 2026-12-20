import { VirtualKeys } from "../terminal/protocol";

// One-tap keys that browsers/OSes tend to steal (Ctrl+W, ESC on tablets...).
export function VirtualKeyBar({ onKey }: { onKey: (seq: string) => void }) {
  return (
    <div className="keybar" role="toolbar" aria-label="補助キー">
      {VirtualKeys.map((k) => (
        <button key={k.label} type="button" onMouseDown={(e) => e.preventDefault()} onClick={() => onKey(k.seq)}>
          {k.label}
        </button>
      ))}
    </div>
  );
}
