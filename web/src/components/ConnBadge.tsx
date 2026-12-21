import type { ConnState } from "./TerminalPane";

const text: Record<ConnState, string> = { connected: "● 接続中", closed: "● 切断", connecting: "● 接続待ち", reconnecting: "● 再接続中" };

/** Terminal connection state, announced politely when it changes. */
export function ConnBadge({ state }: { state: ConnState }) {
  return <span className={`conn ${state}`} role="status">{text[state]}</span>;
}
