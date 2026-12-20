import { ApiError } from "./api";

const codes: Record<string, string> = {
  capacity: "同時に起動できる環境の上限に達しています。少し待ってから再試行してください。",
  sandbox_failed: "学習環境でエラーが発生しました。リセットするか、時間をおいて再試行してください。",
  feature_disabled: "この機能はこのサーバーでは無効になっています。",
  invalid_state: "現在の状態ではこの操作はできません。画面を再読み込みしてください。",
  rate_limited: "操作が多すぎます。しばらく待ってから再試行してください。",
};

export function errorText(e: unknown): string {
  if (e instanceof ApiError) return codes[e.code] ?? e.message;
  return e instanceof Error ? e.message : String(e);
}
