import { AxeBuilder } from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

test.skip(({ isMobile }) => isMobile, "discussion is a desktop flow");

async function retroAt(page: Page, teamId: string, title: string, note: string, stages: string[], action?: string) {
  const columns = [{ title: "Went well", description: "" }, { title: "Puzzled us", description: "" }];
  const { id } = await (await page.request.post("/api/retros", { data: { title, teamId, tags: [], unlisted: false, columns } })).json();
  const commands: [string, unknown][] = stages.map((stage) => ["stage.set", { stage }]);
  if (action) commands.push(["action.add", { what: action, who: "", dueOn: "" }]);
  await page.evaluate(
    async ({ retro, content, rest }) => {
      const ws = new WebSocket(`ws://${location.host}/api/retros/${retro}/socket`);
      const acks = new Map<string, () => void>();
      const columnId = await new Promise<string>((resolve) => {
        ws.onmessage = (e) => {
          const f = JSON.parse(e.data);
          if (f.type === "board") resolve(f.board.retro.columns[1].id);
          if (f.type === "ack") acks.get(f.ref)?.();
        };
      });
      for (const [i, [name, args]] of [["note.add", { columnId, content }] as [string, unknown], ...rest].entries()) {
        await new Promise<void>((resolve) => {
          acks.set(String(i), resolve);
          ws.send(JSON.stringify({ ref: String(i), name, args }));
        });
      }
      ws.close();
    },
    { retro: id, content: note, rest: commands },
  );
  return id as string;
}

for (const colorScheme of ["light", "dark"] as const) {
  test(`a theme that came up before says so while discussing, in ${colorScheme}`, async ({ browser }) => {
    const page = await (await browser.newContext({ colorScheme })).newPage();
    await page.request.post("/api/auth/name", { data: { name: "Priya" } });
    await page.goto("/");
    const team = await (await page.request.post("/api/teams", { data: { name: `Payments ${colorScheme} ${Date.now()}` } })).json();
    const all = ["group", "vote", "discuss"];
    await retroAt(page, team.id, "Sprint 39", "CI is flaky", all, "Quarantine the flaky CI tests");
    await retroAt(page, team.id, "Sprint 40", "Flaky CI again", all);
    const id = await retroAt(page, team.id, "Sprint 41", "Flaky CI", ["group", "vote"]);

    await page.goto(`/retros/${id}`);
    await expect(page.getByText("Flaky CI")).toBeVisible();
    await expect(page.getByRole("button", { name: /^Third time since/ })).toHaveCount(0);

    await page.getByRole("button", { name: /Start discussing/ }).click();
    await page.getByRole("button", { name: "Move to discuss" }).click();
    await page.getByRole("button", { name: /^Third time since/ }).click();
    const popover = page.getByRole("dialog", { name: "This came up before" });
    await expect(popover.getByRole("link")).toHaveText(["Sprint 40", "Sprint 39"]);
    await expect(popover.getByText("Quarantine the flaky CI tests (still open)")).toBeVisible();
    await expect(page.locator("[data-entering]")).toHaveCount(0);
    await page.waitForTimeout(900);
    const { violations } = await new AxeBuilder({ page }).include("[role=dialog]").withTags(["wcag2a", "wcag2aa"]).analyze();
    expect(violations.map((v) => v.id)).toEqual([]);
    if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/came-up-${colorScheme}.png` });

    await popover.getByRole("link", { name: "Sprint 39" }).click();
    await expect(page.getByRole("heading", { level: 1, name: "Sprint 39" })).toBeVisible();
    await expect(page.getByRole("button", { name: /time since/ })).toHaveCount(0);
  });
}
