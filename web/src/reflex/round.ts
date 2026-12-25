import type { ReflexCard, ReflexPrompt, ReflexResult, ReflexVerdict } from "../api";

/** A card is shown at most this often in one round. */
export const maxShows = 6;
/** How many other cards come before a card is asked again. */
export const spacing = 3;

export interface Turn { card: ReflexCard; shows: number; misses: number; bestMs: number; streak: number; mastered: boolean; wasMastered: boolean }

export interface Round { queue: Turn[]; done: Turn[] }

export function newRound(cards: ReflexCard[]): Round {
  return {
    queue: cards.map((card) => ({ card, shows: 0, misses: 0, bestMs: 0, streak: card.streak, mastered: card.mastered, wasMastered: card.mastered })),
    done: [],
  };
}

/** The wording to ask for this turn: a different one each time. */
export function promptOf(t: Turn): ReflexPrompt { return t.card.prompts[t.shows % t.card.prompts.length]!; }

/**
 * Moves on after the first card of the queue was answered. A card leaves the
 * round when it is a reflex or was shown often enough; otherwise it comes
 * back after a few other cards. `missed` is set when the learner got it
 * wrong or looked at the answer before `last`.
 */
export function advance(r: Round, last: ReflexResult, elapsedMs: number, missed: boolean): Round {
  const [head, ...rest] = r.queue;
  if (!head) return r;
  const best = last.counted ? (head.bestMs ? Math.min(head.bestMs, elapsedMs) : elapsedMs) : head.bestMs;
  const t: Turn = { ...head, shows: head.shows + 1, misses: head.misses + (missed ? 1 : 0), bestMs: best, streak: last.streak, mastered: last.mastered };
  if ((t.mastered && !missed) || t.shows >= maxShows) return { queue: rest, done: [...r.done, t] };
  return { queue: [...rest.slice(0, spacing), t, ...rest.slice(spacing)], done: r.done };
}

export const seconds = (ms: number) => `${(ms / 1000).toFixed(1)} 秒`;

export const verdictText: Record<Exclude<ReflexVerdict, "correct">, string> = {
  needs_sudo: "sudo が必要です。管理者の権限が要る操作です。",
  wrong_args: "コマンドは合っています。オプションか対象が違います。",
  wrong_shape: "コマンドのつなぎ方（| や > や &&）が違います。",
  wrong_command: "別のコマンドです。",
  unreadable: "読み取れません。引用符が閉じているか確かめてください。",
  revealed: "答えを見ながら打って、手に覚えさせます。",
};

/**
 * True when the text has Japanese letters: the input method is on. Smart
 * quotes and full-width signs are left to the server, which reads them.
 */
export function hasJapanese(s: string): boolean { return /[\u3040-\u30ff\u3400-\u9fff\uff66-\uff9f]/.test(s); }
