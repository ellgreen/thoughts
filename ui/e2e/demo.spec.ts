import { spawn, type ChildProcess } from "node:child_process";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { AxeBuilder } from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

const port = Number(process.env.THOUGHTS_E2E_DEMO_PORT ?? 3101);
const url = `http://localhost:${port}`;
let server: ChildProcess;
let data: string;

const violations = async (page: Page) =>
  (await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"]).analyze()).violations.map((v) => v.id);

test.skip(({ isMobile }) => isMobile);

test.beforeAll(async () => {
  data = await mkdtemp(join(tmpdir(), "thoughts-demo-"));
  server = spawn("../build/thoughts", { env: { ...process.env, THOUGHTS_ADDRESS: `localhost:${port}`, THOUGHTS_DATA_PATH: data, THOUGHTS_DEMO: "true" } });
  await expect.poll(() => fetch(`${url}/api/health`).then((r) => r.ok, () => false)).toBe(true);
});

test.afterAll(async () => {
  server.kill();
  await rm(data, { recursive: true, force: true });
});

test("one press starts a retro whose teammates reveal, group and vote", async ({ page }) => {
  test.setTimeout(90_000);
  await page.goto(url);
  expect(await violations(page)).toEqual([]);
  await page.getByRole("button", { name: "Start the demo" }).click();
  const started = Date.now();
  await expect(page.getByRole("heading", { level: 1, name: "Sprint 41" })).toBeVisible();
  await expect(page.getByRole("complementary", { name: "About this demo" })).toContainText("simulated teammates");
  await expect(page.getByRole("button", { name: /^4 here/ })).toBeVisible();
  await expect(page.getByRole("img", { name: /hidden until grouping/ })).toHaveCount(8, { timeout: 25_000 });
  await expect(page.locator("[aria-current=step]")).toHaveText("Group", { timeout: 30_000 });
  expect(Date.now() - started).toBeLessThan(32_000);
  await expect(page.getByRole("button", { name: "Flaky CI" })).toBeVisible({ timeout: 20_000 });
  expect(await violations(page)).toEqual([]);

  await page.goto(url);
  await expect(page.getByRole("heading", { level: 1, name: "Sprint 41" })).toBeVisible();
  await page.getByRole("button", { name: /^Open voting/ }).click();
  await page.getByRole("button", { name: "Move to vote" }).click();
  await expect(page.getByText("3 of 4 done")).toBeVisible({ timeout: 25_000 });
});
