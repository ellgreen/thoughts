import { execFileSync } from "node:child_process";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test, type Page } from "@playwright/test";
import { groupOf, person, send } from "./room";

// Records docs/screenshots/clip.gif for the README. Needs ffmpeg:
// THOUGHTS_CLIP=1 pnpm exec playwright test clip --project=desktop
test.skip(!process.env.THOUGHTS_CLIP, "set THOUGHTS_CLIP=1 to record the README clip");
test.skip(({ isMobile }) => isMobile);

const SIZE = { width: 1040, height: 720 };
const FPS = 15;

async function record(page: Page, dir: string) {
  const cdp = await page.context().newCDPSession(page);
  const frames: { at: number; data: string }[] = [];
  cdp.on("Page.screencastFrame", (f) => {
    frames.push({ at: f.metadata.timestamp!, data: f.data });
    void cdp.send("Page.screencastFrameAck", { sessionId: f.sessionId });
  });
  await cdp.send("Page.startScreencast", { format: "png", maxWidth: SIZE.width * 2, maxHeight: SIZE.height * 2 });
  return async (out: string) => {
    await cdp.send("Page.stopScreencast");
    const end = Date.now() / 1000;
    const list: string[] = [];
    for (const [i, f] of frames.entries()) {
      await writeFile(join(dir, `${i}.png`), f.data, "base64");
      list.push(`file ${i}.png`, `duration ${((frames[i + 1]?.at ?? end) - f.at).toFixed(3)}`);
    }
    // ffmpeg ignores the last duration unless the file is named again.
    list.push(`file ${frames.length - 1}.png`);
    await writeFile(join(dir, "list.txt"), list.join("\n"));
    const filter = `fps=${FPS},scale=1300:-1:flags=lanczos,split[a][b];[a]palettegen=max_colors=128:stats_mode=full[p];[b][p]paletteuse=dither=none:diff_mode=rectangle`;
    execFileSync("ffmpeg", ["-y", "-loglevel", "error", "-f", "concat", "-i", join(dir, "list.txt"), "-vf", filter, out]);
  };
}

// Screencasts don't include the mouse.
async function drawPointer(page: Page) {
  await page.evaluate(() => {
    const el = document.createElement("div");
    el.innerHTML = `<svg width="22" height="22" viewBox="0 0 22 22"><path d="M3 2l5.5 16 2.4-6.6L17.5 9z" fill="#213159" stroke="#fff" stroke-width="1.6" stroke-linejoin="round"/></svg>`;
    el.style.cssText = "position:fixed;left:0;top:0;z-index:99;pointer-events:none;transform:translate(560px,560px)";
    document.body.append(el);
    const follow = (e: MouseEvent) => (el.style.transform = `translate(${e.clientX - 3}px,${e.clientY - 2}px)`);
    window.addEventListener("mousemove", follow, true);
    window.addEventListener("dragover", follow, true);
  });
  await page.mouse.move(560, 560);
}

async function point(page: Page, name: string | RegExp) {
  const box = (await page.getByRole("button", { name }).first().boundingBox())!;
  const at = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  await page.mouse.move(at.x, at.y, { steps: 10 });
  return at;
}

async function press(page: Page, name: string | RegExp) {
  const at = await point(page, name);
  await page.waitForTimeout(150);
  await page.mouse.click(at.x, at.y);
}

test("README clip", async ({ browser }) => {
  test.setTimeout(120_000);
  const priya = await person(browser, "Priya", { viewport: SIZE });
  const res = await priya.request.post("/api/retros", {
    data: { title: "Sprint 41", unlisted: true, columns: [{ title: "Went well", description: "What should we keep doing?" }, { title: "Puzzled us", description: "What didn't make sense?" }, { title: "Try next", description: "One thing to change" }] },
  });
  const { id } = await res.json();
  const url = `/retros/${id}`;
  const [well, puzzled, next] = (await send(priya, id, [])).retro.columns.map((c) => c.id);
  const [sam, jo] = [await person(browser, "Sam"), await person(browser, "Jo")];
  for (const p of [sam, jo, priya]) await p.goto(url);
  const add = (columnId: string, content: string): [string, unknown] => ["note.add", { columnId, content }];
  await send(sam, id, [add(puzzled, "Checkout failed nine times")]);
  await expect(priya.getByRole("button", { name: /^3 here/ })).toBeVisible();
  await priya.evaluate(() => document.fonts.ready);
  await drawPointer(priya);
  await priya.waitForTimeout(600);

  const dir = await mkdtemp(join(tmpdir(), "thoughts-clip-"));
  const save = await record(priya, dir);
  await priya.waitForTimeout(400);

  await priya.keyboard.press("n");
  await Promise.all([
    priya.keyboard.type("Pairing meant nobody got stuck", { delay: 45 }).then(() => priya.keyboard.press("Enter")),
    (async () => {
      await priya.waitForTimeout(300);
      await send(jo, id, [add(next, "Quarantine flaky tests")]);
      await priya.waitForTimeout(250);
      await send(sam, id, [add(puzzled, "Two days lost to re-running CI")]);
      await priya.waitForTimeout(250);
      await send(jo, id, [add(well, "Pair on every risky change"), ["ready.set", { ready: true }]]);
    })(),
  ]);
  await priya.keyboard.press("Escape");
  await send(sam, id, [add(well, "Shipped on a Friday, nothing broke"), ["ready.set", { ready: true }]]);
  await press(priya, /^I'm done/);
  await priya.waitForTimeout(450);

  await press(priya, /^Reveal and group/);
  await priya.waitForTimeout(350);
  await press(priya, "Move to group");
  await priya.waitForTimeout(1300);

  let board = await send(sam, id, []);
  const noteId = (text: string) => board.groups.flatMap((g) => g.notes).find((n) => n.content?.startsWith(text))!.id;
  const move = (text: string, onto: string): [string, unknown] => ["note.move", { id: noteId(text), groupId: groupOf(board, onto) }];
  board = await send(sam, id, [move("Two days", "Checkout")]);
  await priya.waitForTimeout(450);
  board = await send(jo, id, [move("Quarantine", "Checkout")]);
  await priya.waitForTimeout(450);
  board = await send(jo, id, [move("Pair on", "Pairing")]);
  await priya.waitForTimeout(350);
  await send(sam, id, [["group.name", { id: groupOf(board, "Checkout"), title: "Flaky CI" }], ["group.name", { id: groupOf(board, "Pairing"), title: "Pairing" }]]);
  await priya.waitForTimeout(700);

  await press(priya, /^Open voting/);
  await priya.waitForTimeout(300);
  await press(priya, "Move to vote");
  await priya.waitForTimeout(900);
  const vote = (text: string): [string, unknown] => ["vote.cast", { groupId: groupOf(board, text), delta: 1 }];
  await press(priya, "Vote for Flaky CI");
  await priya.waitForTimeout(200);
  await press(priya, "Vote for Flaky CI");
  await send(sam, id, [vote("Checkout"), vote("Checkout"), vote("Pairing"), ["ready.set", { ready: true }]]);
  await press(priya, "Vote for Pairing");
  await send(jo, id, [vote("Checkout"), vote("Checkout"), vote("Shipped"), ["ready.set", { ready: true }]]);
  await expect(priya.getByText("2 left")).toBeVisible();
  await priya.waitForTimeout(300);

  await press(priya, /^Start discussing/);
  await priya.waitForTimeout(300);
  await press(priya, "Move to discuss");
  await priya.waitForTimeout(2200);

  await save("../docs/screenshots/clip.gif");
  await rm(dir, { recursive: true });
});
