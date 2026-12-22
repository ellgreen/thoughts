import { AxeBuilder } from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

test.skip(({ isMobile }) => isMobile, "a desktop flow");

// playwright.config.ts allows this host. Nothing listens there, so a post
// fails without leaving the machine.
const webhook = "https://localhost:1/services/very-secret";

async function passesAxe(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"]).analyze();
  expect(violations.map((v) => v.id)).toEqual([]);
}

async function nextStage(page: Page, stage: string) {
  await page.getByRole("button", { name: /^(Reveal and group|Open voting|Start discussing)/ }).click();
  await page.getByRole("button", { name: `Move to ${stage.toLowerCase()}` }).click();
  await expect(page.locator("[aria-current=step]")).toHaveText(stage);
}

test("a team connects a webhook and its retro offers to post actions", async ({ page }) => {
  await page.goto("/login");
  await page.request.post("/api/auth/name", { data: { name: "Priya" } });
  const team = await (await page.request.post("/api/teams", { data: { name: `Chat ${Date.now()}` } })).json();

  await page.goto(`/t/${team.slug}`);
  const address = page.getByLabel("Webhook address");
  await address.fill("https://example.com/services/x");
  await page.getByRole("button", { name: "Connect" }).click();
  await expect(page.getByRole("alert")).toContainText("isn't a Slack or Teams webhook");

  await passesAxe(page);

  await address.fill(webhook);
  await page.getByRole("button", { name: "Connect" }).click();
  await expect(page.getByRole("heading", { name: "Connected to Slack" })).toBeVisible();
  await expect(page.getByText("very-secret")).toHaveCount(0);
  await passesAxe(page);
  await page.getByRole("button", { name: "Send a test" }).click();
  await expect(page.getByRole("alert")).toContainText("Couldn't get an answer from Slack");

  const retro = await (
    await page.request.post("/api/retros", { data: { title: "Sprint 41", teamId: team.id, columns: [{ title: "Went well", description: "" }, { title: "Try next", description: "" }] } })
  ).json();
  await page.goto(`/retros/${retro.id}`);
  for (const stage of ["Group", "Vote", "Discuss"]) await nextStage(page, stage);
  const postIt = page.getByRole("button", { name: "Post to Slack" });
  await expect(postIt).toHaveCount(0);
  await page.getByRole("textbox", { name: "Add an action" }).fill("Fix the flaky test");
  await page.keyboard.press("Enter");
  await postIt.click();
  await expect(page.getByText("Couldn't get an answer from Slack")).toBeVisible();
  await expect(postIt).toBeEnabled();

  await page.goto(`/t/${team.slug}`);
  await page.getByRole("button", { name: "Disconnect" }).click();
  await expect(address).toBeVisible();
});
