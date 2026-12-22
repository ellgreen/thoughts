import { expect, type Browser, type Page } from "@playwright/test";

export type Board = { retro: { columns: { id: string }[] }; groups: { id: string; notes: { id: string; content?: string }[] }[] };

type Look = { colorScheme?: "light" | "dark"; viewport?: { width: number; height: number } };

export async function person(browser: Browser, name: string, look: Look = {}) {
  const context = await browser.newContext({ viewport: look.viewport ?? { width: 1360, height: 1020 }, deviceScaleFactor: 2, colorScheme: look.colorScheme ?? "light" });
  const page = await context.newPage();
  expect((await page.request.post("/api/auth/name", { data: { name } })).ok()).toBe(true);
  await page.goto("/");
  return page;
}

// send runs board commands as this person over the retro's socket and
// returns the board after the last one.
export async function send(page: Page, retroId: string, commands: [string, unknown][]): Promise<Board> {
  return page.evaluate(
    async ({ id, list }) => {
      const ws = new WebSocket(`ws://${location.host}/api/retros/${id}/socket`);
      let board: unknown;
      const waiting = new Map<string, (f: { type: string; message?: string }) => void>();
      ws.onmessage = (e) => {
        const f = JSON.parse(e.data);
        if (f.type === "board") board = f.board;
        if (f.ref) waiting.get(f.ref)?.(f);
      };
      await new Promise((r) => (ws.onopen = r));
      await new Promise((r) => setTimeout(r, 100));
      let ref = 0;
      for (const [name, args] of list) {
        const f = await new Promise<{ type: string; message?: string }>((r) => {
          const key = String(++ref);
          waiting.set(key, r);
          ws.send(JSON.stringify({ ref: key, name, args }));
        });
        if (f.type === "error") throw new Error(`${name}: ${f.message}`);
      }
      await new Promise((r) => setTimeout(r, 100));
      ws.close();
      return board;
    },
    { id: retroId, list: commands },
  ) as Promise<Board>;
}

export function groupOf(board: Board, text: string) {
  const group = board.groups.find((g) => g.notes.some((n) => n.content?.startsWith(text)));
  if (!group) throw new Error(`no group for ${text}`);
  return group.id;
}
