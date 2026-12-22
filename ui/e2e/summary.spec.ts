import { AxeBuilder } from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

test.skip(({ isMobile }) => isMobile, "a desktop flow");

async function noViolations(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"]).analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`)).toEqual([]);
}

async function moveTo(page: Page, stage: string) {
  await page.keyboard.press("]");
  await page.getByRole("button", { name: `Move to ${stage.toLowerCase()}` }).click();
  await expect(page.locator("[aria-current=step]")).toHaveText(stage);
}

for (const colorScheme of ["light", "dark"] as const) {
  test(`wrapping up, sharing and turning the link off in ${colorScheme}`, async ({ browser }) => {
    const context = await browser.newContext({ colorScheme });
    const page = await context.newPage();
    await page.request.post("/api/auth/name", { data: { name: "Priya" } });
    const { id } = await (
      await page.request.post("/api/retros", { data: { title: "Sprint 41", columns: [{ title: "Went well", description: "" }, { title: "Puzzled us", description: "" }] } })
    ).json();
    await page.goto(`/retros/${id}`);
    for (const [column, text] of [["Went well", "Private words about pairing"], ["Puzzled us", "Private words about CI"]]) {
      await page.getByRole("textbox", { name: `Add a thought to ${column}` }).fill(text);
      await page.keyboard.press("Enter");
      await expect(page.getByTestId("note-content").filter({ hasText: text })).toBeVisible();
    }
    await page.keyboard.press("Escape");
    await moveTo(page, "Group");
    await moveTo(page, "Vote");
    await page.getByRole("button", { name: /^Vote for Private words about pairing/ }).click();
    await page.getByRole("button", { name: /^Vote for Private words about pairing/ }).click();
    await moveTo(page, "Discuss");
    await page.getByRole("textbox", { name: "Add an action" }).fill("Pair on every risky change");
    await page.keyboard.press("Enter");
    await expect(page.getByText("Pair on every risky change")).toBeVisible();

    await page.getByRole("link", { name: "Wrap up" }).click();
    await expect(page.getByRole("heading", { level: 1, name: "Sprint 41" })).toBeVisible();
    await expect(page.getByText("Private words about pairing")).toBeVisible();
    await expect(page.getByText("2 votes")).toBeVisible();
    await noViolations(page);

    await page.getByRole("button", { name: "Share" }).click();
    await page.getByRole("button", { name: "Make a link" }).click();
    const link = await page.getByRole("textbox", { name: "Link to the summary" }).inputValue();
    await page.waitForTimeout(200);
    await noViolations(page);

    const outside = await (await browser.newContext({ colorScheme })).newPage();
    await outside.goto(link);
    await expect(outside.getByRole("heading", { level: 1, name: "Sprint 41" })).toBeVisible();
    await expect(outside.getByText("Pair on every risky change")).toBeVisible();
    await expect(outside.getByText("One group that got votes has no name")).toBeVisible();
    await expect(outside.getByText("Private words")).toHaveCount(0);
    await noViolations(outside);

    await page.getByRole("button", { name: "Turn the link off" }).click();
    await expect(page.getByRole("button", { name: "Make a link" })).toBeVisible();
    await outside.reload();
    await expect(outside.getByRole("heading", { name: "This link isn't on" })).toBeVisible();
    await noViolations(outside);
  });
}
