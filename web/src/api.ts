// Thin typed client for the JSON API. Every state-changing request carries
// the CSRF token; the session cookie is HttpOnly and never touched here.

export type Role = "admin" | "user";
export interface User {
  id: number; username: string; display_name: string; role: Role; must_change_password: boolean; daily_goal: number;
}
export interface AdminUser extends User { disabled: boolean; created_at: string }

/** The name to show for a user: the display name, or the username. */
export function shownName(u: Pick<User, "username" | "display_name">): string { return u.display_name || u.username; }

/** The class a learner picks for 千本ノック and reflex training. */
export type ClassLevel = "beginner" | "intermediate" | "advanced";
export const classLevels: ClassLevel[] = ["beginner", "intermediate", "advanced"];
export const classLabel: Record<ClassLevel, string> = { beginner: "初級", intermediate: "中級", advanced: "上級" };

export interface DrillItem {
  id: string; category: string; title: string; difficulty: number; core: boolean; estimated_seconds: number;
  prompt: string; related_docs: string[]; hints: string[]; hints_available: number; answer_available: boolean; attempts: number; started_at?: string;
}
export interface DrillView {
  session_id: string; status: string; level: ClassLevel | ""; position: number; total: number; completed: boolean;
  item?: DrillItem; results: string[]; today_solved: number; daily_goal: number;
}
export interface ReflexCount { total: number; mastered: number; learning: number; due: number }
export interface LevelSummary { level: ClassLevel; total: number; seen: number; due: number; avg_box: number; reflex: ReflexCount }
export interface ReflexCommand { command: string; level: ClassLevel; total: number; mastered: number; streak: number; best_ms: number; passed: number }
export interface ReflexOverview {
  level: ClassLevel; levels: Partial<Record<ClassLevel, ReflexCount>>; commands: ReflexCommand[]; streak_goal: number; today_solved: number; daily_goal: number;
}
export interface ReflexPrompt { variant: number; prompt: string; target_ms: number }
export interface ReflexCard { id: string; streak: number; mastered: boolean; prompts: ReflexPrompt[] }
export interface ReflexRound { level: ClassLevel; streak_goal: number; cards: ReflexCard[] }
export type ReflexVerdict = "correct" | "needs_sudo" | "wrong_args" | "wrong_shape" | "wrong_command" | "unreadable" | "revealed";
export interface ReflexResult {
  correct: boolean; verdict: ReflexVerdict; counted: boolean; fast: boolean; answer: string; explain: string;
  streak: number; mastered: boolean; best_ms: number; today_solved: number;
}
export interface VerifyResult { passed: boolean; output: string; truncated: boolean; timed_out: boolean }
export interface DrillVerify extends VerifyResult { state: DrillView }

export interface Hint { level: number; text: string }
export type ScenarioMode = "normal" | "guide";
export interface ScenarioSummary {
  id: string; category: string; title: string; difficulty: number; available: boolean; reason?: string; status: string; clear_count: number;
  guide_available: boolean;
}
export interface ScenarioGuideView {
  step: number; total: number; generation: number;
  current?: { title: string; instruction: string; command: string; meaning?: string };
  completed?: string;
}
export interface ScenarioView {
  session_id: string; status: string; id: string; title: string; category: string; difficulty: number;
  description: string; objectives: string[]; related_docs: string[]; hints: Hint[]; max_hint_level: number;
  verified: boolean; quiz?: { question: string; choices: string[] };
  mode: ScenarioMode; guide?: ScenarioGuideView;
}
export interface ScenarioGuideCommandFeedback {
  command: string;
  explanation: string;
  status: "running" | "passed" | "failed" | "other";
  exit_code?: number;
}
export interface ScenarioGuideResult {
  state: ScenarioView;
  accepted: boolean;
  output: string;
  message: string;
  command_feedback?: ScenarioGuideCommandFeedback;
}
export interface QuizResult { correct: boolean; correct_index: number; explanation: string }

export interface DictionaryEntry {
  id: string; command: string; category: string; summary: string;
  top_options: { flag: string; description: string }[]; examples: { label: string; code: string }[]; danger_note?: string;
}
export interface DailyStat { Date: string; DrillsSolvedCount: number; ScenariosClearedCount: number; ActiveStudySec: number }
export interface ActiveSession { id: string; mode: string; status: string; practice_lesson?: string }
export interface Dashboard {
  username: string; today_solved: number; daily_goal: number; streak_days: number; due_reviews: number; new_drills: number;
  drill_level: ClassLevel; levels: LevelSummary[];
  weak_categories: { category: string; avg_box: number; seen: number; total: number }[];
  heatmap: DailyStat[] | null; active_session?: ActiveSession; scenarios_enabled: boolean;
}

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) { super(message); }
}

let csrfToken = "";
export function setCsrf(t: string) { csrfToken = t; }

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (method !== "GET") headers["X-CSRF-Token"] = csrfToken;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(path, { method, headers, credentials: "same-origin", body: body === undefined ? undefined : JSON.stringify(body) });
  if (res.status === 204) return undefined as T;
  let data: unknown = null;
  try { data = await res.json(); } catch { /* non-JSON error page */ }
  if (!res.ok) {
    const e = (data as { error?: { code?: string; message?: string } } | null)?.error;
    throw new ApiError(res.status, e?.code ?? "http_" + res.status, e?.message ?? res.statusText);
  }
  return data as T;
}

export const api = {
  me: () => request<{ user: User; csrf_token: string }>("GET", "/api/auth/me"),
  login: (username: string, password: string) => request<{ user: User; csrf_token: string }>("POST", "/api/auth/login", { username, password }),
  logout: () => request<void>("POST", "/api/auth/logout"),
  changePassword: (current_password: string, new_password: string) =>
    request<{ user: User; csrf_token: string }>("POST", "/api/account/password", { current_password, new_password }),
  updateProfile: (display_name: string) => request<{ user: User }>("PUT", "/api/account/profile", { display_name }),
  adminUsers: () => request<{ users: AdminUser[] }>("GET", "/api/admin/users"),
  adminCreateUser: (u: { username: string; display_name: string; password: string; role: Role }) =>
    request<{ user: User }>("POST", "/api/admin/users", u),
  dashboard: () => request<Dashboard>("GET", "/api/dashboard"),
  activeSession: () => request<{session: ActiveSession | null}>("GET", "/api/sessions/active"),
  endSession: (id: string) => request<void>("DELETE", `/api/sessions/${encodeURIComponent(id)}`),
  startDrillSet: (level?: ClassLevel) => request<DrillView>("POST", "/api/drills/sets", level && { level }),
  reflex: () => request<ReflexOverview>("GET", "/api/reflex"),
  reflexRound: (level: ClassLevel) => request<ReflexRound>("POST", "/api/reflex/rounds", { level }),
  reflexAnswer: (card: string, a: { variant: number; input: string; elapsed_ms: number }) =>
    request<ReflexResult>("POST", `/api/reflex/cards/${encodeURIComponent(card)}/attempts`, a),
  reflexReveal: (card: string, variant: number) => request<ReflexResult>("POST", `/api/reflex/cards/${encodeURIComponent(card)}/reveal`, { variant }),
  drillState: (id: string) => request<DrillView>("GET", `/api/drills/sessions/${encodeURIComponent(id)}`),
  drillVerify: (id: string) => request<DrillVerify>("POST", `/api/drills/sessions/${encodeURIComponent(id)}/verify`),
  drillHint: (id: string) => request<DrillView>("POST", `/api/drills/sessions/${encodeURIComponent(id)}/hint`),
  drillAnswer: (id: string, contentID: string) => request<{content_id: string; answer: string}>("POST", `/api/drills/sessions/${encodeURIComponent(id)}/answer`, {content_id: contentID}),
  drillSkip: (id: string) => request<DrillView>("POST", `/api/drills/sessions/${encodeURIComponent(id)}/skip`),
  drillReset: (id: string) => request<DrillView>("POST", `/api/drills/sessions/${encodeURIComponent(id)}/reset`),
  scenarios: () => request<{ scenarios: ScenarioSummary[]; enabled: boolean }>("GET", "/api/scenarios"),
  startScenario: (cid: string, mode: ScenarioMode) => request<ScenarioView>("POST", `/api/scenarios/${encodeURIComponent(cid)}/start`, { mode }),
  scenarioState: (id: string) => request<ScenarioView>("GET", `/api/scenarios/sessions/${encodeURIComponent(id)}`),
  scenarioHint: (id: string, level: number) => request<ScenarioView>("POST", `/api/scenarios/sessions/${encodeURIComponent(id)}/hint`, { level }),
  scenarioVerify: (id: string) => request<{ result: VerifyResult; state: ScenarioView }>("POST", `/api/scenarios/sessions/${encodeURIComponent(id)}/verify`),
  scenarioQuiz: (id: string, choice: number) => request<QuizResult>("POST", `/api/scenarios/sessions/${encodeURIComponent(id)}/quiz`, { choice }),
  scenarioReset: (id: string) => request<ScenarioView>("POST", `/api/scenarios/sessions/${encodeURIComponent(id)}/reset`),
  dictionary: (q = "", category = "") => request<{ entries: DictionaryEntry[] }>("GET", `/api/dictionary?${new URLSearchParams({ q, category })}`),
  startSandbox: () => request<{ session_id: string; status: string }>("POST", "/api/sandbox"),
  startPractice: (lessonId: string, replaceSessionId?: string) => request<{ session_id: string }>("POST", `/api/practice/${encodeURIComponent(lessonId)}/start`, {replace_session_id: replaceSessionId}),
};
