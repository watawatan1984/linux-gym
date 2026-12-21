/** Difficulty as five dots, read out as "難易度 3 / 5". */
export function Level({ value, max = 5 }: { value: number; max?: number }) {
  const v = Math.max(0, Math.min(max, value));
  return (
    <span className="level" role="img" aria-label={`難易度 ${v} / ${max}`}>
      {"●".repeat(v)}<span className="off">{"●".repeat(max - v)}</span>
    </span>
  );
}
