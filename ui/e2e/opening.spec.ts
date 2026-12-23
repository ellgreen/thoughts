import { expect, test } from "@playwright/test";
import { person } from "./room";

test("the list and its header stay until the retro is ready", async ({ browser }) => {
  const page = await person(browser, "Opal");
  const title = `Opening ${Date.now()}`;
  const made = await page.request.post("/api/retros", { data: { title, columns: [{ title: "Went well" }, { title: "To improve" }], maxVotes: 3, tags: [] } });
  expect(made.ok()).toBe(true);
  const { id } = await made.json();
  await page.goto("/");

  let release = () => {};
  const held = new Promise<void>((r) => (release = r));
  await page.route(`**/api/retros/${id}`, async (route) => {
    await held;
    await route.continue();
  });
  const header = page.getByRole("button", { name: "New retro" });
  const before = await header.boundingBox();
  const asked = page.waitForRequest(`**/api/retros/${id}`);
  await page.getByRole("link", { name: title }).click();
  await asked;
  await page.waitForTimeout(200);
  expect(await header.boundingBox()).toEqual(before);

  release();
  await expect(page.getByRole("heading", { name: title })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Went well" })).toBeVisible();
  await page.context().close();
});
