import { expect, test, type Browser } from "@playwright/test";

test.skip(({ isMobile }) => isMobile, "a two-person run is a desktop flow");

async function signedIn(browser: Browser, name: string, timezoneId: string) {
  const page = await (await browser.newContext({ timezoneId, locale: "en-GB" })).newPage();
  expect((await page.request.post("/api/auth/name", { data: { name } })).ok()).toBe(true);
  return page;
}

test("people write before the meeting, each seeing its time in their own zone", async ({ browser }) => {
  const priya = await signedIn(browser, "Priya", "Europe/London");
  const title = `Sprint ${Date.now()}`;
  await priya.goto("/");
  await priya.getByRole("button", { name: "New retro" }).click();
  await priya.getByLabel("What's this retro for?").fill(title);
  await priya.getByText("Start time, team, tags and visibility").click();
  await priya.getByLabel(/^Starts/).fill("2035-07-12T10:00");
  await priya.getByRole("button", { name: "Make the retro" }).click();
  await expect(priya.getByText("Starts Thu 12 Jul, 10:00")).toBeVisible();
  await expect(priya.getByText("No thoughts yet.")).toBeVisible();

  const sam = await signedIn(browser, "Sam", "America/New_York");
  await sam.goto(new URL(priya.url()).pathname);
  await expect(sam.getByText(/^Starts Thu 12 Jul, 0?5:00/)).toBeVisible();
  await sam.getByRole("textbox", { name: /^Add a thought to/ }).first().fill("Written early");
  await sam.keyboard.press("Enter");
  await expect(priya.getByText("1 thought waiting.")).toBeVisible();
  await expect(priya.getByText("Written early")).toHaveCount(0);

  await sam.goto("/");
  await expect(sam.getByRole("listitem").filter({ hasText: title })).toContainText(/Starts Thu 12 Jul, 0?5:00 · 1 thought waiting/);

  await priya.getByRole("button", { name: "Retro menu" }).click();
  await priya.getByRole("menuitem", { name: "Settings" }).click();
  await expect(priya.getByLabel(/^Starts/)).toHaveValue("2035-07-12T10:00");
  await priya.getByLabel(/^Starts/).fill("");
  await priya.getByRole("button", { name: "Save", exact: true }).click();
  await expect(priya.getByText(/^Starts /)).toHaveCount(0);
});
