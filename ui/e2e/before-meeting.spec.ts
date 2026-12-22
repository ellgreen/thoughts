import { AxeBuilder } from "@axe-core/playwright";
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

test("a check-in stays private, and three make an average", async ({ browser }) => {
  const people = [];
  for (const name of ["Priya", "Sam", "Jo"]) people.push(await signedIn(browser, name, "Europe/London"));
  const [priya, sam] = people;
  const team = await (await priya.request.post("/api/teams", { data: { name: `Mood ${Date.now()}` } })).json();
  const columns = [{ title: "Went well" }, { title: "Try next" }];

  for (const [title, picks] of [["Sprint 40", ["Low", "Okay", "Low"]], ["Sprint 41", ["Good", "Great", "Good"]]] as const) {
    const { id } = await (await priya.request.post("/api/retros", { data: { title, teamId: team.id, columns } })).json();
    for (const [i, page] of people.entries()) {
      await page.goto(`/retros/${id}`);
      await page.getByRole("button", { name: `${picks[i]}, ` }).click();
      await expect(page.getByText(`You checked in as ${picks[i].toLowerCase()}`)).toBeVisible();
    }
    await expect(sam.getByText(/on average/)).toHaveCount(0);
    await priya.getByRole("button", { name: /Reveal and group/ }).click();
    await priya.getByRole("button", { name: "Move to group" }).click();
    await expect(sam.getByText(title === "Sprint 40" ? "Mood 2.3 of 5" : "Mood 4.3 of 5")).toBeVisible();
    await expect(sam.getByRole("button", { name: "Change" })).toHaveCount(0);
  }

  await priya.goto(`/t/${team.slug}`);
  await priya.mouse.move(5, 5);
  await priya.getByRole("button", { name: "Sprint 40, 2.3 of 5" }).hover();
  await expect(priya.getByRole("tooltip")).toContainText("3 check-ins");
  await priya.keyboard.press("Tab");
  await priya.getByRole("button", { name: "Sprint 41, 4.3 of 5" }).focus();
  await expect(priya.getByRole("tooltip")).toContainText("4.3 of 5");
  const { violations } = await new AxeBuilder({ page: priya }).withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"]).analyze();
  expect(violations.map((v) => v.id)).toEqual([]);
  await priya.getByText("Show as a table").click();
  await expect(priya.getByRole("row", { name: /Sprint 41.*4\.3/ })).toBeVisible();
});
