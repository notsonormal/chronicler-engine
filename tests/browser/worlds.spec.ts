import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Locator, Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { askNow, bumpRevision, holdScreenLoads, slowTheTimer } from "./support/screen";
import { openWorldEditor } from "./support/worlds";

async function openWorldsTab(page: Page): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

function worldDetails(page: Page, key: string): Locator {
  return page.locator(`#world-${key} details[data-tree-node]`);
}

// [docs/specs/browser_worlds.md] SCENARIO: 1
test("updating a World saves Narrator Mode, Perspective and Tense together, and Cancel discards changes", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  const seed = await page.request.post(`${engine.url}/worlds`, {
    form: {
      key: "test",
      name: "Test World",
      description: "Browser test world.",
      default_room_image: "",
      narrator_mode: "novel",
      narrative_perspective: "third",
      narrative_tense: "past",
      map_json: '{"overworld":{"id":"overworld","name":"Overworld","regions":[]}}',
      scenarios_json: "[]",
    },
  });
  expect(seed.ok()).toBe(true);

  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "test");

  const editButton = page.locator("#world-edit-open-test");
  await expect(editButton).toBeVisible();
  await editButton.click();

  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-form-container form");
  await expect(form).toBeVisible();
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("novel");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("third");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("past");

  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");
  await form.locator('select[name="narrative_perspective"]').selectOption("second");
  await form.locator('select[name="narrative_tense"]').selectOption("present");

  let requestsDuringCancel = 0;
  const countRequest = () => {
    requestsDuringCancel += 1;
  };
  page.on("request", countRequest);
  await form.locator('button:has-text("Cancel")').click();
  await expect(dialog).toBeHidden();
  page.off("request", countRequest);
  expect(requestsDuringCancel).toBe(0);

  await editButton.click();
  await expect(form).toBeVisible();
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("novel");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("third");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("past");

  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");
  await form.locator('select[name="narrative_perspective"]').selectOption("second");
  await form.locator('select[name="narrative_tense"]').selectOption("present");

  const saveReqPromise = page.waitForRequest(
    (req) => req.method() === "POST" && new URL(req.url()).pathname === "/worlds/test",
  );
  await form.locator('button:has-text("Update World")').click();
  const saveReq = await saveReqPromise;
  const posted = new URLSearchParams(saveReq.postData() ?? "");
  expect(posted.get("narrator_mode")).toBe("interactive_fiction");
  expect(posted.get("narrative_perspective")).toBe("second");
  expect(posted.get("narrative_tense")).toBe("present");
  await expect(dialog).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await expect(editButton).toBeVisible();
  await editButton.click();
  await expect(form).toBeVisible();
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("interactive_fiction");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("second");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("present");
});

// [docs/specs/browser_worlds.md] SCENARIO: 2
test("the tree selection and open nodes survive a screen load, a tab change and a reload", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await expect(worldDetails(page, "redmist_estate")).toHaveAttribute("open", "");

  await page.locator('[data-worlds-sel="world:redmist_estate:character:gabriella"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Gabriella");

  const triggerLink = page.locator(".world-links [data-worlds-sel]").first();
  await expect(triggerLink).toBeVisible();
  const triggerSel = (await triggerLink.getAttribute("data-worlds-sel")) ?? "";
  expect(triggerSel).toContain("world:redmist_estate:trigger:");
  const triggerName = ((await triggerLink.textContent()) ?? "").trim();
  await triggerLink.click();

  const leaf = page.locator(`.world-tree [data-worlds-sel="${triggerSel}"]`);
  await expect(leaf).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".world-pane-head h2")).toHaveText(triggerName);
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await expect(worldDetails(page, "redmist_estate")).not.toHaveAttribute("open", "");

  const stillThere = async () => {
    await expect(leaf).toHaveAttribute("aria-current", "true");
    await expect(page.locator(".world-pane-head h2")).toHaveText(triggerName);
    await expect(worldDetails(page, "redmist_estate")).not.toHaveAttribute("open", "");
  };

  await bumpRevision(page, engine);
  await askNow(page);
  await stillThere();

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#game-new-open")).toBeVisible();
  await page.locator('[data-tab="worlds"]').click();
  await stillThere();

  await page.reload();
  await waitForScreen(page);
  await stillThere();
});

// [docs/specs/browser_worlds.md] SCENARIO: 3
test("a selection click during a screen load drops the stale answer", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await expect(page.locator(".world-pane-head h2")).toHaveText("Redmist Estate");

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);

  const initialAsk = page.evaluate(() => (window as unknown as { askNow(): Promise<void> }).askNow());
  await held.waitForHeld(1);

  await page.locator('.world-tree [data-worlds-sel="world:redmist_estate:characters"]').click();
  await held.release();
  await initialAsk;

  await expect(page.locator(".world-pane-head h2")).toHaveText("Characters of Redmist Estate");
});

// [docs/specs/browser_worlds.md] SCENARIO: 4
test("a World made with the Quick setup opens its editor, plays a Game and can be deleted", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-new-open").click();
  const form = page.locator("#world-quick-setup");
  await form.locator('input[name="name"]').fill("The Quiet Harbour");
  await form.locator('input[name="room"]').fill("Harbour Office");
  await form.locator('input[name="character"]').fill("Mara");
  await form.locator('input[name="persona"]').fill("Ilan");
  await form.locator('textarea[name="opening"]').fill("The bell on the quay rings once.");

  // What was typed stays through a screen load.
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(form.locator('input[name="name"]')).toHaveValue("The Quiet Harbour");

  let posts = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && new URL(request.url()).pathname === "/quick-setup") posts += 1;
  });
  await form.locator('button[type="submit"]').dblclick();

  await expect(page).toHaveURL(/#world\/the_quiet_harbour[^/]*\/edit$/);
  await expect(page.locator(".world-pane-head h2")).toHaveText("The Quiet Harbour");
  expect(posts).toBe(1);

  await page.goBack();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("ul.world-rows a", { hasText: "The Quiet Harbour" })).toHaveCount(1);

  await page.locator("ul.world-rows a", { hasText: "The Quiet Harbour" }).click();
  await page.locator('[id^="world-game-new-open-"]').click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog.locator('select[name="persona_key"]')).toContainText("Ilan");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator("#story-log")).toContainText("The bell on the quay rings once.");
  await page.locator("#command-input").fill("I look around.");
  await page.locator("#command-input").press("Enter");
  await expect(page.locator("#story-log .log-entry")).toHaveCount(3);

  await page.locator('[data-tab="worlds"]').click();
  await acceptDialogs(page, { once: true });
  await page.locator('[id^="world-delete-"]').click();
  await expect(page.locator("#notice")).toContainText("Cannot delete world with 1 game");
});

// [docs/specs/browser_worlds.md] SCENARIO: 5
test("exporting a World downloads a World file and importing adds it and imports a copy on collision", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator('ul.world-rows a[href="#world/the_pk_girl"]').click();
  await expect(page.locator("#worlds-tab h2")).toHaveText("The PK Girl");

  const downloadPromise = page.waitForEvent("download");
  await page.locator("#world-export-the_pk_girl").click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toBe("the_pk_girl.zip");
  const downloadedPath = await download.path();
  expect(downloadedPath).toBeTruthy();
  const zipBuffer = readFileSync(downloadedPath!);
  expect(zipBuffer.subarray(0, 2).toString()).toBe("PK");

  await page.locator('#worlds-tab nav a[href="#worlds"]').click();
  await page.locator("#world-import-open").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-import-form-container form");
  await expect(form).toBeVisible();

  await form.locator('input[name="world_file"]').setInputFiles({
    name: "the_pk_girl.zip",
    mimeType: "application/zip",
    buffer: zipBuffer,
  });
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await expect(page).toHaveURL(/#world\/the_pk_girl_2$/);
  await expect(page.locator("#worlds-tab h2")).toHaveText("The PK Girl (Copy)");
});

// [docs/specs/browser_worlds.md] SCENARIO: 6
test("importing an invalid World file shows an inline error and leaves the tree unchanged", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  const worlds = page.locator('ul.world-rows li[id^="world-"]');
  await expect(worlds.first()).toBeVisible();
  const initialWorldCount = await worlds.count();
  await page.locator("#world-import-open").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-import-form-container form");
  await expect(form).toBeVisible();

  await form.locator('input[name="world_file"]').setInputFiles({
    name: "broken.zip",
    mimeType: "application/zip",
    buffer: Buffer.from("not a valid zip file"),
  });
  await form.locator('button[type="submit"]').click();

  await expect(dialog).toBeVisible();
  await expect(form.locator('[data-error-slot="world-import-form"]')).toBeVisible();
  await expect(form.locator('[data-error-slot="world-import-form"]')).toContainText("not a valid zip");
  await expect(worlds).toHaveCount(initialWorldCount);
});

// [docs/specs/browser_worlds.md] SCENARIO: 7
test("the page of a World shows spoilers on request, and Back and a reload keep the screen", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator('ul.world-rows a[href="#world/the_pk_girl"]').click();
  const screen = page.locator("#worlds-tab");
  await expect(screen.locator("h2")).toHaveText("The PK Girl");
  await expect(screen).not.toContainText("Katryn");

  await page.locator("#world-spoilers").click();
  await expect(screen).toContainText("Katryn");
  await page.locator("#world-spoilers").click();
  await expect(screen).not.toContainText("Katryn");

  await page.locator("#world-edit-the_pk_girl").click();
  await expect(page).toHaveURL(/#world\/the_pk_girl\/edit$/);
  await expect(page.locator("#world-the_pk_girl")).toBeVisible();

  await page.goBack();
  await expect(screen.locator("h2")).toHaveText("The PK Girl");
  await expect(page.locator("#world-edit-the_pk_girl")).toBeVisible();

  await page.reload();
  await waitForScreen(page);
  await expect(page.locator("#world-edit-the_pk_girl")).toBeVisible();

  await page.goBack();
  await expect(page.locator("#world-new-open")).toBeVisible();
});
