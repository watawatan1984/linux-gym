// The one Node API the unit tests use (vitest runs them under Node).
declare module "node:fs" {
  export function readFileSync(path: string, encoding: "utf8"): string;
}
