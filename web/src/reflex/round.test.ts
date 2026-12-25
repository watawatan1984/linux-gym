import { describe, expect, it } from "vitest";
import type { ReflexCard, ReflexResult } from "../api";
import { advance, hasJapanese, maxShows, newRound, promptOf } from "./round";

const card = (id: string, streak = 0): ReflexCard => ({ id, streak, mastered: streak >= 3, prompts: [{ variant: 1, prompt: `${id} b`, target_ms: 3000 }, { variant: 0, prompt: `${id} a`, target_ms: 3000 }] });
const res = (o: Partial<ReflexResult> = {}): ReflexResult => ({ correct: true, verdict: "correct", counted: true, fast: true, answer: "x", explain: "", streak: 1, mastered: false, best_ms: 0, today_solved: 1, ...o });
const ids = (r: ReturnType<typeof newRound>) => r.queue.map((t) => t.card.id).join("");

describe("reflex round", () => {
  it("brings a card back after three others until it is a reflex", () => {
    let r = newRound([..."abcdefgh"].map((x) => card(x)));
    r = advance(r, res(), 2000, false);
    expect(ids(r)).toBe("bcdaefgh");
    expect(r.queue[3]).toMatchObject({ streak: 1, shows: 1, bestMs: 2000 });
    r = { ...r, queue: [r.queue[3]!, ...r.queue.slice(0, 3)] };
    r = advance(r, res({ streak: 3, mastered: true }), 1500, false);
    expect(ids(r)).toBe("bcd");
    expect(r.done[0]).toMatchObject({ mastered: true, bestMs: 1500, misses: 0 });
  });
  it("asks another wording each time", () => {
    const r = newRound([card("a")]);
    expect(promptOf(r.queue[0]!).variant).toBe(1);
    expect(promptOf(advance(r, res(), 1, false).queue[0]!).variant).toBe(0);
  });
  it("keeps a missed card in the round and does not take its time as a best", () => {
    const r = advance(newRound([card("a"), card("b")]), res({ counted: false, streak: 0 }), 900, true);
    expect(ids(r)).toBe("ba");
    expect(r.queue[1]).toMatchObject({ misses: 1, bestMs: 0, streak: 0 });
  });
  it("lets go of a card after the limit, so a round always ends", () => {
    let r = newRound([card("a"), card("b")]);
    for (let i = 0; i < 2 * maxShows; i++) {
      expect(r.queue.length).toBeGreaterThan(0);
      r = advance(r, res({ fast: false, streak: 0 }), 9000, false);
    }
    expect(r.queue).toHaveLength(0);
    expect(r.done).toHaveLength(2);
  });
  it("finishes a due reflex with one right answer", () => {
    const r = advance(newRound([card("a", 3)]), res({ streak: 3, mastered: true }), 1000, false);
    expect(r.queue).toHaveLength(0);
    expect(r.done[0]!.wasMastered).toBe(true);
  });
  it("tells an input method from smart quotes", () => {
    expect(hasJapanese("ｌｓ ‘a’ — “b”")).toBe(false);
    expect(hasJapanese("ls あ")).toBe(true);
    expect(hasJapanese("終了")).toBe(true);
  });
});
