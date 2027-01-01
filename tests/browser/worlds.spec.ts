import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { askNow, bumpRevision, holdScreenLoads, slowTheTimer } from "./support/screen";
import { openGroup, openWorldEditor, partLink, selectPart } from "./support/worlds";

async function openWorldsTab(page: Page): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

// [docs/specs/browser_worlds.md] SCENARIO: 1
test("Narrator Mode, Perspective and Tense each save on their own, stay after a reload, and Undo takes one back", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");

  const select = (name: string) => page.locator(`#world-settings-redmist_estate select[name="${name}"]`);
  const names = ["narrator_mode", "narrative_perspective", "narrative_tense"];
  const before: string[] = [];
  const chosen: string[] = [];
  for (const name of names) {
    const now = await select(name).inputValue();
    const values = await select(name)
      .locator("option")
      .evaluateAll((options) => options.map((option) => (option as HTMLOptionElement).value));
    before.push(now);
    chosen.push(values.find((value) => value !== now) ?? now);
  }

  for (const [at, name] of names.entries()) {
    expect(chosen[at]).not.toBe(before[at]);
    const sent = page.waitForResponse(
      (res) => res.request().method() === "POST" && new URL(res.url()).pathname === "/worlds/redmist_estate/settings",
    );
    await select(name).selectOption(chosen[at]);
    const posted = new URLSearchParams((await sent).request().postData() ?? "");
    expect([...posted.keys()]).toEqual([name]);
    await expect(page.locator("#world-saved")).toHaveAttribute("data-saved", "");
    await waitForScreen(page);
  }

  await page.reload();
  await waitForScreen(page);
  for (const [at, name] of names.entries()) await expect(select(name)).toHaveValue(chosen[at]);

  await page.locator("#world-undo").click();
  await expect(select("narrative_tense")).toHaveValue(before[2]);
  await expect(select("narrative_perspective")).toHaveValue(chosen[1]);
});

// [docs/specs/browser_worlds.md] SCENARIO: 2
test("the selected part and an open group survive a screen load, a tab change and a reload", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");

  const link = page.locator('.frame-links a[href*="/trigger/"]').first();
  const name = ((await link.textContent()) ?? "").trim();
  await link.click();
  await expect(page.locator(".frame-part h2")).toHaveText(name);
  await openGroup(page, "Objectives");
  const objectives = page.locator("details.frame-group", { has: page.locator('summary > span:text-is("Objectives")') });

  const stillThere = async () => {
    await expect(page.locator('.frame-list a[aria-current="true"] .frame-item-name')).toHaveText(name);
    await expect(page.locator(".frame-part h2")).toHaveText(name);
  };

  await bumpRevision(page, engine);
  await askNow(page);
  await stillThere();
  await expect(objectives).toHaveAttribute("open", "");

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#game-new-open")).toBeVisible();
  await page.locator('[data-tab="worlds"]').click();
  await stillThere();
  await expect(objectives).toHaveAttribute("open", "");

  await page.reload();
  await waitForScreen(page);
  await stillThere();

  // A part far down the list is scrolled into view when the page opens with it.
  await page.setViewportSize({ width: 1280, height: 400 });
  await selectPart(page, "character", "gabriella");
  await page.reload();
  await waitForScreen(page);
  await expect(partLink(page, "character", "gabriella")).toBeInViewport();

  // A save loads the screen again: the list keeps its scroll position and its folds.
  await openGroup(page, "Objectives");
  const list = page.locator("#world-list-body");
  await list.evaluate((el) => (el.scrollTop = 30));
  await bumpRevision(page, engine);
  await askNow(page);
  await waitForScreen(page);
  expect(await list.evaluate((el) => el.scrollTop)).toBe(30);
  await expect(objectives).toHaveAttribute("open", "");
});

// [docs/specs/browser_worlds.md] SCENARIO: 3
test("a selection click during a screen load drops the stale answer", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);

  const initialAsk = page.evaluate(() => (window as unknown as { askNow(): Promise<void> }).askNow());
  await held.waitForHeld(1);

  await page.evaluate(() => {
    window.location.hash = "world/redmist_estate/edit/character/gabriella";
  });
  await held.release();
  await initialAsk;

  await expect(page.locator(".frame-part h2")).toHaveText("Gabriella");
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

  // It stays through another tab, and through another screen of this tab, until Cancel.
  await page.locator('[data-tab="settings"]').click();
  await page.locator('[data-tab="worlds"]').click();
  await expect(form.locator('input[name="name"]')).toHaveValue("The Quiet Harbour");
  await page.locator(".world-crumbs a", { hasText: "Worlds" }).click();
  await page.locator("#world-new-open").click();
  await expect(form.locator('textarea[name="opening"]')).toHaveValue("The bell on the quay rings once.");

  let posts = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && new URL(request.url()).pathname === "/quick-setup") posts += 1;
  });
  // A refusal shows above the button, and the focus goes to the field that it is about.
  await form.locator('input[name="room"]').fill("   ");
  await form.locator('button[type="submit"]').click();
  const refusal = form.locator('[data-error-for="room"]');
  await expect(refusal).toContainText("Room name cannot be empty");
  await expect(refusal).toBeInViewport();
  await expect(form.locator('input[name="room"]')).toBeFocused();
  await expect(form.locator('input[name="room"]')).toBeInViewport();
  await expect(form.locator('input[name="character"]')).toHaveValue("Mara");
  await form.locator('input[name="room"]').fill("Harbour Office");
  posts = 0;

  await form.locator('button[type="submit"]').dblclick();

  await expect(page).toHaveURL(/#world\/the_quiet_harbour[^/]*\/edit$/);
  await expect(page.locator("#world-field-name")).toHaveValue("The Quiet Harbour");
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
test("importing an invalid World file shows an inline error and leaves the list unchanged", needsRealClicks, async ({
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
  await expect(page.locator("#world-settings-the_pk_girl")).toBeVisible();

  await page.goBack();
  await expect(screen.locator("h2")).toHaveText("The PK Girl");
  await expect(page.locator("#world-edit-the_pk_girl")).toBeVisible();

  await page.reload();
  await waitForScreen(page);
  await expect(page.locator("#world-edit-the_pk_girl")).toBeVisible();

  await page.goBack();
  await expect(page.locator("#world-new-open")).toBeVisible();
});

// [docs/specs/browser_worlds.md] SCENARIO: 8
test("a refused save keeps what was typed and says why", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");

  const name = page.locator("#world-field-name");
  await name.fill("   ");
  await name.blur();

  const reason = page.locator('[data-error-slot="world-name"]');
  await expect(reason).toContainText("World name cannot be empty.");
  await bumpRevision(page, engine);
  await askNow(page);
  await waitForScreen(page);
  await expect(name).toHaveValue("   ");
  await expect(reason).toBeVisible();
});

// [docs/specs/browser_worlds.md] SCENARIO: 9
test("a part that another tab deleted gives a note and the World settings", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");

  const deleted = await page.request.post(`${engine.url}/worlds/redmist_estate/characters/gabriella/delete`, {
    form: { name: "Gabriella" },
  });
  expect(deleted.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator(".frame-note")).toHaveAttribute("data-note", "That part is no longer in this World.");
  await expect(page.locator("#world-settings-redmist_estate")).toBeVisible();
  await expect(page).toHaveURL(/#world\/redmist_estate\/edit$/);
});

// [docs/specs/browser_worlds.md] SCENARIO: 10
test("on a phone the list of parts opens from a button and closes when a part is chosen", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await page.setViewportSize({ width: 375, height: 812 });

  const button = page.locator("#world-list-button");
  const list = page.locator("#world-parts");
  await expect(list).toBeHidden();
  await button.click();
  await expect(button).toHaveAttribute("aria-expanded", "true");
  await expect(list).toBeVisible();

  await selectPart(page, "character", "gabriella");
  await expect(page.locator(".frame-part h2")).toHaveText("Gabriella");
  await expect(list).toBeHidden();
  await expect(button).toHaveAttribute("aria-expanded", "false");

  await button.click();
  await list.locator('a[aria-current="true"]').click();
  await expect(list).toBeHidden();
});

// In Lightpanda the reload does not keep the group closed, so this runs in Chromium.
// [docs/specs/browser_worlds.md] SCENARIO: 21
test("a group that the person closed in the list stays closed over a reload", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");
  const group = page.locator(".frame-group", { has: page.locator('a[aria-current="true"]') });
  const characters = page.locator(".frame-group", { has: page.locator("summary", { hasText: "Characters" }) });
  await expect(group).toHaveAttribute("open", "");

  await characters.locator("summary").click();
  await expect(characters).not.toHaveAttribute("open", "");
  await page.reload();

  await expect(page.locator(".frame-part h2")).toHaveText("Gabriella");
  await expect(characters).not.toHaveAttribute("open", "");
});

/** Holds every POST back for a moment, as a slow connection does. */
async function slowSaves(page: Page): Promise<void> {
  await page.route("**/worlds/redmist_estate/**", async (route) => {
    if (route.request().method() === "POST") await new Promise((resolve) => setTimeout(resolve, 500));
    await route.continue();
  });
}

const setting = (page: Page, name: string) => page.locator(`#world-settings-redmist_estate [name="${name}"]`);

// [docs/specs/browser_worlds.md] SCENARIO: 11
test("two fields are saved when the person leaves the page before they are sent", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await slowSaves(page);

  const leave = {
    part: async () => selectPart(page, "character", "gabriella"),
    back: async () => page.goBack(),
    tab: async () => page.locator('[data-tab="settings"]').click(),
  };
  for (const [way, go] of Object.entries(leave)) {
    await setting(page, "description").fill(`Description before ${way}`);
    await setting(page, "writing_style").fill(`Style before ${way}`);
    await setting(page, "writing_style").blur();
    await go();
    await page.waitForResponse((res) => res.request().method() === "POST" && (res.request().postData() ?? "").includes("writing_style"));
    await openWorldEditor(page, "redmist_estate");
    await expect(setting(page, "description")).toHaveValue(`Description before ${way}`);
    await expect(setting(page, "writing_style")).toHaveValue(`Style before ${way}`);
  }
});

// [docs/specs/browser_worlds.md] SCENARIO: 12
test("Undo waits for the saves before it", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  const style = await setting(page, "writing_style").inputValue();
  await setting(page, "description").fill("First");
  await setting(page, "description").blur();
  await expect(page.locator("#world-undo")).toBeEnabled();
  await waitForScreen(page);
  await slowSaves(page);

  await setting(page, "description").fill("Second");
  await setting(page, "writing_style").fill("Taken back");
  await setting(page, "writing_style").blur();
  await page.locator("#world-undo").click();

  await expect(setting(page, "writing_style")).toHaveValue(style);
  await expect(setting(page, "description")).toHaveValue("Second");
});

// [docs/specs/browser_worlds.md] SCENARIO: 13
test("three quick edits of a list are all saved", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");
  await slowSaves(page);

  const add = page.locator('.frame-page input[name="add_key"]');
  for (const word of ["lantern", "cellar", "ledger"]) {
    await add.fill(word);
    await add.press("Enter");
  }
  for (const word of ["lantern", "cellar", "ledger"]) {
    await expect(page.locator(".frame-chip", { hasText: word })).toBeVisible({ timeout: 10_000 });
  }
});

// [docs/specs/browser_worlds.md] SCENARIO: 14
test("a save that does not arrive after the person moved on gives its text back", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await page.route("**/worlds/redmist_estate/settings", async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 500));
    await route.abort();
  });

  await setting(page, "writing_style").fill("Never lost");
  await setting(page, "writing_style").blur();
  await selectPart(page, "character", "gabriella");

  const notice = page.locator("#notice");
  await expect(notice).toContainText("Writing style of “World settings”");
  await expect(notice).toContainText("so this was not saved");
  await notice.getByRole("link", { name: "Open it, with your text" }).click();

  await expect(setting(page, "writing_style")).toHaveValue("Never lost");
  await expect(page.locator('[data-error-slot="world-writing-style"]')).toContainText("so this was not saved");
  await expect(notice).toBeHidden();

  await page.unroute("**/worlds/redmist_estate/settings");
  await setting(page, "writing_style").focus();
  await setting(page, "writing_style").fill("Never lost!");
  await setting(page, "writing_style").blur();
  await expect(page.locator("#world-saved")).toHaveAttribute("data-saved", "");
});

// [docs/specs/browser_worlds.md] SCENARIO: 15
test("a refused Default Room Image keeps its reason and can be chosen again", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");

  const file = page.locator("#world-settings-redmist_estate [data-slot-file]");
  await file.setInputFiles({ name: "note.png", mimeType: "image/png", buffer: Buffer.from("not an image") });
  const reason = page.locator('#world-settings-redmist_estate .frame-image [data-error-slot]');
  await expect(reason).toContainText("PNG, JPEG or WebP");
  await bumpRevision(page, engine);
  await askNow(page);
  await waitForScreen(page);
  await expect(reason).toContainText("PNG, JPEG or WebP");
  await expect(file).toHaveValue("");
});

// [docs/specs/browser_worlds.md] SCENARIO: 16
test("Cancel drops what was typed in the Quick setup", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-new-open").click();
  await page.locator('#world-quick-setup input[name="name"]').fill("Dropped");
  await page.locator("#world-quick-setup a", { hasText: "Cancel" }).click();
  await page.locator("#world-new-open").click();

  await expect(page.locator('#world-quick-setup input[name="name"]')).toHaveValue("");
});

// [docs/specs/browser_worlds.md] SCENARIO: 17
test("a delete says what was deleted, and the keyboard stays on a control", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  const head = page.locator(".frame-note");
  const onBody = () => page.evaluate(() => document.activeElement === document.body);

  await selectPart(page, "character", "gabriella");
  await page.locator("#character-delete-open-redmist_estate-gabriella").click();
  await page.locator('#edit-dialog button[type="submit"]').click();
  await expect(head).toHaveAttribute("data-note", /^“.*” is deleted\./);
  await waitForScreen(page);
  await expect.poll(onBody).toBe(false);

  await page.locator("#world-undo").focus();
  await page.keyboard.press("Enter");
  await expect(partLink(page, "character", "gabriella")).toHaveCount(1);
  await expect(page.locator("#world-undo")).toBeDisabled();
  await expect.poll(onBody).toBe(false);

  await page.locator("#world-redo").focus();
  await page.keyboard.press("Enter");
  await expect(page.locator("#world-redo")).toBeDisabled();
  await expect.poll(onBody).toBe(false);
});

// [docs/specs/browser_worlds.md] SCENARIO: 18
test("Back skips the entries of a World that is gone, and Forward is not trapped", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator("#world-new-open").click();
  const form = page.locator("#world-quick-setup");
  for (const [name, value] of [["name", "Gone"], ["room", "Hall"], ["character", "Mara"], ["persona", "Ilan"]]) {
    await form.locator(`input[name="${name}"]`).fill(value);
  }
  await page.locator(".world-crumbs a", { hasText: "Worlds" }).click();
  await page.locator("ul.world-rows a", { hasText: "Redmist Estate" }).click();
  await expect(page).toHaveURL(/#world\/redmist_estate$/);
  await page.locator(".world-crumbs a", { hasText: "Worlds" }).click();
  await page.locator("#world-new-open").click();
  await form.locator('button[type="submit"]').click();
  await expect(page).toHaveURL(/#world\/gone[^/]*\/edit$/);
  await page.locator("#world-done").click();
  await acceptDialogs(page, { once: true });
  await page.locator('[id^="world-delete-"]').click();
  await expect(page).toHaveURL(/#worlds$/);

  // The entries of the deleted World and the list beside them show the list.
  await page.goBack();
  await expect(page).toHaveURL(/#world\/redmist_estate$/);
  await page.goForward();
  await expect(page).toHaveURL(/#worlds$/);
});

// [docs/specs/browser_worlds.md] SCENARIO: 19
test("an older version is read, restored, and the restore undone", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  const description = setting(page, "description");
  for (const text of ["First change", "Second change"]) {
    await description.fill(text);
    await description.blur();
    await expect(page.locator("#world-saved")).toHaveAttribute("data-saved", "");
    await waitForScreen(page);
  }

  await page.locator("#world-versions").click();
  await page.locator("#edit-dialog .world-versions a").last().click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator(".world-version")).toContainText("This is not the current World.");
  // The time reads in the time zone of the person, not in the UTC of the server.
  const time = page.locator(".world-version time");
  const local = await time.evaluate((el) => {
    const at = new Date(el.getAttribute("datetime")!);
    const two = (n: number) => String(n).padStart(2, "0");
    return `${at.getFullYear()}-${two(at.getMonth() + 1)}-${two(at.getDate())} ${two(at.getHours())}:${two(at.getMinutes())}`;
  });
  await expect(time).toHaveText(local);
  await expect(page.locator(".world-column")).not.toContainText("First change");
  await page.locator("#world-spoilers").click();
  await expect(page.locator("#world-spoilers")).toHaveText("Hide spoilers");

  await acceptDialogs(page, { once: true });
  await page.locator("#world-version-restore").click();
  await expect(description).not.toHaveValue("Second change");
  await expect(description).not.toHaveValue("First change");
  await expect(page.locator(".frame-note")).toHaveAttribute("data-note", "Version 1 is restored.");

  await page.locator("#world-undo").click();
  await expect(description).toHaveValue("Second change");
});

// [docs/specs/browser_worlds.md] SCENARIO: 20
test("the System preset of a World follows what its Narrator Mode allows", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "the_pk_girl");

  const select = (name: string) => page.locator(`#world-settings-the_pk_girl select[name="${name}"]`);
  const preset = select("system_preset");
  const offered = () =>
    preset.locator("option").evaluateAll((options) => options.map((option) => (option as HTMLOptionElement).value));
  await expect(preset).toHaveValue("system_if_plain");
  expect(await offered()).toEqual(["", "system_if_default", "system_if_plain"]);

  await select("narrator_mode").selectOption("novel");
  await expect(page.locator(".frame-note")).toHaveAttribute(
    "data-note",
    "System preset is now Mode default, because the chosen preset does not allow this Narrator Mode.",
  );
  await expect(preset).toHaveValue("");
  expect(await offered()).toEqual(["", "system_default"]);

  await preset.selectOption("system_default");
  await expect(page.locator("#world-saved")).toHaveAttribute("data-saved", /.*/);
  await page.reload();
  await waitForScreen(page);
  await expect(preset).toHaveValue("system_default");
});

/** Holds the answer to every POST of the World back, so that the person can go on meanwhile. */
async function lateSaves(page: Page): Promise<void> {
  await page.route("**/worlds/redmist_estate/**", async (route) => {
    if (route.request().method() === "POST") await new Promise((resolve) => setTimeout(resolve, 1500));
    await route.continue();
  });
}

const savedPost = (page: Page, text: string) =>
  page.waitForResponse((res) => res.request().method() === "POST" && (res.request().postData() ?? "").includes(text));

// [docs/specs/browser_worlds.md] SCENARIO: 22
test("a text typed back to the old one while its save runs is the one that stays", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");
  await lateSaves(page);
  const name = page.locator('.frame-page input[name="name"]');

  await name.fill("Second");
  await name.press("Tab");
  await name.focus();
  await name.fill("Gabriella");
  const last = savedPost(page, "Gabriella");
  await name.press("Tab");
  await last;
  await waitForScreen(page);

  await expect(name).toHaveValue("Gabriella");
  await page.reload();
  await expect(name).toHaveValue("Gabriella");
});

// [docs/specs/browser_worlds.md] SCENARIO: 23
test("the browser's Back saves the field that the person is still in", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");
  const description = page.locator('.frame-page [name="description"]');

  await description.fill("Typed, then Back");
  const saved = savedPost(page, "Typed");
  await page.goBack();
  expect((await saved).ok()).toBe(true);

  await selectPart(page, "character", "gabriella");
  await expect(description).toHaveValue("Typed, then Back");
});

// [docs/specs/browser_worlds.md] SCENARIO: 24
test("what is typed while Undo runs is kept", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await setting(page, "writing_style").fill("To take back");
  await setting(page, "writing_style").blur();
  await expect(page.locator("#world-undo")).toBeEnabled();
  await waitForScreen(page);
  await lateSaves(page);

  const undone = page.waitForResponse((res) => res.url().endsWith("/undo"));
  await page.locator("#world-undo").click();
  await setting(page, "description").fill("Typed during Undo");
  await undone;
  await expect(setting(page, "writing_style")).not.toHaveValue("To take back");
  await waitForScreen(page);

  await expect(setting(page, "description")).toHaveValue("Typed during Undo");
});

// [docs/specs/browser_worlds.md] SCENARIO: 25
test("a save that gets no answer is given up, and the next save goes", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await page.locator("#save-queue").evaluate((queue) => queue.setAttribute("data-patience", "1000"));
  await page.route("**/worlds/redmist_estate/settings", async () => {}, { times: 1 });

  await setting(page, "description").fill("No answer");
  await setting(page, "description").blur();
  await setting(page, "writing_style").fill("The next one");
  await setting(page, "writing_style").blur();

  await expect(page.locator('[data-error-slot="world-description"]')).toContainText("it is not known whether this was saved");
  await expect(setting(page, "description")).toHaveValue("No answer");
  await page.reload();
  await expect(setting(page, "writing_style")).toHaveValue("The next one");
});

// [docs/specs/browser_worlds.md] SCENARIO: 26
test("a part that is deleted while the person types gives the text to copy", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");
  await page.locator('.frame-page [name="description"]').fill("Too good to lose");

  const deleted = await page.request.post(`${engine.url}/worlds/redmist_estate/characters/gabriella/delete`, {
    form: { name: "Gabriella" },
  });
  expect(deleted.ok()).toBe(true);
  await askNow(page);

  const notice = page.locator("#notice");
  await expect(notice).toContainText("Description of “Gabriella”");
  await expect(notice.getByRole("textbox", { name: "Your text" })).toHaveValue("Too good to lose");
  await expect(notice.getByRole("link")).toHaveCount(0);
});

// [docs/specs/browser_worlds.md] SCENARIO: 27
test("a failed upload after the person moved on names the image only", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await page.route("**/worlds/redmist_estate/**", async (route) => {
    if (route.request().method() !== "POST") return route.continue();
    await new Promise((resolve) => setTimeout(resolve, 500));
    await route.abort();
  });

  await page
    .locator("#world-settings-redmist_estate [data-slot-file]")
    .setInputFiles({ name: "room.png", mimeType: "image/png", buffer: Buffer.from("png") });
  await selectPart(page, "character", "gabriella");

  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    "Default Room Image of “World settings”: The engine is unreachable, so this was not saved.",
  );
});

// A control that the stylesheets miss is drawn in the colours of the browser, white on this dark
// page, and a link in the browser's blue or violet.
const LINK_BLUES = ["rgb(0, 0, 238)", "rgb(85, 26, 139)", "rgb(158, 158, 255)", "rgb(208, 173, 240)"];

async function browserDrawnControls(page: Page): Promise<string[]> {
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
  return page.evaluate((blues) => {
    document.querySelectorAll<HTMLDetailsElement>(".world-screen details").forEach((d) => (d.open = true));
    const controls = "input:not([type=file]):not([type=checkbox]):not([type=radio]), select, textarea, button";
    return Array.from(document.querySelectorAll(controls + ", a[href]"))
      .filter((el) => el.checkVisibility())
      .filter((el) =>
        el.matches("a")
          ? blues.includes(getComputedStyle(el).color)
          : ["rgb(255, 255, 255)", "rgb(239, 239, 239)"].includes(getComputedStyle(el).backgroundColor),
      )
      .map((el) => location.hash + " " + el.outerHTML.slice(0, 120));
  }, LINK_BLUES);
}

// [docs/specs/browser_worlds.md] SCENARIO: 33
test("every control of the World editor has the look of the dashboard", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldEditor(page, "the_pk_girl");

  // One part of each kind: the first of each in the list of parts.
  const parts = await page.locator('a[id^="world-part-"]').evaluateAll((links) => {
    const first = new Map(links.reverse().map((a) => [a.id.split("-")[2], a.getAttribute("href")!.slice(1)]));
    return Array.from(first.values());
  });
  expect(parts.length).toBeGreaterThan(4);
  const screens = ["edit", "map", "lines", "check", "try"].map((name) => "world/the_pk_girl/" + name);
  const found: string[] = [];
  for (const address of [...screens, ...parts]) {
    await page.evaluate((hash) => (window.location.hash = hash), address);
    await expect(page.locator(".world-screen")).toHaveAttribute("data-world-address", address);
    found.push(...(await browserDrawnControls(page)));
  }
  // A Narration brings the links of what happened.
  await page.evaluate(() => (window.location.hash = "world/the_pk_girl/try"));
  await page.locator("#try-next").click();
  await expect(page.locator(".try-results li")).toHaveCount(1);
  found.push(...(await browserDrawnControls(page)));
  await page.evaluate(() => (window.location.hash = "worlds"));
  await expect(page.locator("#world-new-open")).toBeVisible();
  await page.locator("#world-new-open").click();
  await expect(page.locator('#world-quick-setup input[name="name"]')).toBeVisible();
  found.push(...(await browserDrawnControls(page)));
  expect(found).toEqual([]);
});

// [docs/specs/browser_worlds.md] SCENARIO: 34
test("the finding of a hidden Room leads to the list that shows it", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldEditor(page, "the_pk_girl");
  await page.evaluate(() => (window.location.hash = "world/the_pk_girl/check"));
  await page.locator("#world-check-hidden summary").click();
  await page.locator("#world-check-hidden a").first().click();
  await expect(page.locator("#room-field-add-shown-by")).toBeFocused();
  await expect(page.locator("#room-field-add-shown-by")).toBeInViewport();
});

const posts = (key: string) => `**/worlds/${key}/settings`;
const undo = async (page: Page) => {
  const answered = page.waitForEvent("requestfinished", (req) => req.url().endsWith("/undo"));
  await page.locator("#world-undo").click();
  await answered;
  await waitForScreen(page);
};
const changeStyle = async (page: Page, text: string) => {
  const saved = savedPost(page, "writing_style");
  await page.locator('textarea[name="writing_style"]').fill(text);
  await page.locator('textarea[name="writing_style"]').blur();
  await saved;
  await expect(page.locator("#world-undo")).toBeEnabled();
};
const failDescription = async (page: Page, key: string, text: string) => {
  await page.route(posts(key), (route) => route.abort());
  await page.locator('textarea[name="description"]').fill(text);
  await page.locator('textarea[name="description"]').blur();
  await expect(page.locator('[data-error-slot="world-description"]')).toBeVisible();
  await page.unroute(posts(key));
};

// [docs/specs/browser_worlds.md] SCENARIO: 28
test("Undo leaves what is typed elsewhere and what was not saved", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator("#world-new-open").click();
  const quick = page.locator('#world-quick-setup input[name="name"]');
  await quick.fill("Half a World");
  await openWorldEditor(page, "death_flag");
  await failDescription(page, "death_flag", "Not saved there");

  await openWorldEditor(page, "redmist_estate");
  await changeStyle(page, "To take back");
  await undo(page);

  await openWorldEditor(page, "death_flag");
  await expect(page.locator('textarea[name="description"]')).toHaveValue("Not saved there");
  await page.evaluate(() => (window.location.hash = "quick-setup"));
  await expect(quick).toHaveValue("Half a World");

  await openWorldEditor(page, "redmist_estate");
  await changeStyle(page, "To take back again");
  await failDescription(page, "redmist_estate", "Not saved here");
  await page.route("**/undo", (route) => route.abort());
  await page.locator("#world-undo").click();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator('textarea[name="description"]')).toHaveValue("Not saved here");
  await page.unroute("**/undo");
  await undo(page);
  await expect(page.locator('textarea[name="writing_style"]')).not.toHaveValue("To take back again");
  await expect(page.locator('textarea[name="description"]')).toHaveValue("Not saved here");
});

// [docs/specs/browser_worlds.md] SCENARIO: 29
test("Undo that takes away what holds an unsaved text gives the text to copy", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  const added = await page.request.post(`${engine.url}/worlds/redmist_estate/lore`, { form: { name: "Passing" } });
  expect(await added.text()).toBe("");
  expect(added.status()).toBe(200);
  await askNow(page);
  await page.getByRole("link", { name: "Passing" }).click();
  const name = page.locator('.frame-part input[name="name"], .frame-fields input[name="name"]').first();
  await expect(name).toHaveValue("Passing");
  await page.route("**/worlds/redmist_estate/lore/passing*", (route) => route.abort());
  await name.fill("My unsaved name");
  await name.blur();
  await expect(page.locator(".frame-page .inline-error-slot:visible")).toBeVisible();
  await undo(page);
  await expect(page.getByRole("textbox", { name: "Your text" })).toHaveValue("My unsaved name");
});

// [docs/specs/browser_worlds.md] SCENARIO: 30
test("Undo waits its turn on every screen of the World", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await changeStyle(page, "One");
  await changeStyle(page, "Two");
  for (const screen of ["check", "try"]) {
    await page.evaluate((s) => (window.location.hash = "world/redmist_estate/" + s), screen);
    await expect(page.locator(`.world-${screen}`)).toBeVisible();
    await waitForScreen(page);
    const sent = page.waitForRequest((req) => req.url().endsWith("/undo"));
    await page.locator("#world-undo").click();
    expect((await sent).headers()["hx-trigger"]).toBe("save-queue");
    await waitForScreen(page);
  }
});

// [docs/specs/browser_worlds.md] SCENARIO: 31
test("an item of an Inventory is changed by what it reads", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  const url = `${engine.url}/worlds/redmist_estate/characters/gabriella`;
  for (const item of ["rope", "lamp", "key"]) await page.request.post(url, { form: { add_item: item } });
  await askNow(page);
  await page.evaluate(() => (window.location.hash = "world/redmist_estate/edit/character/gabriella"));
  const item = (text: string) => page.locator(`input[name="item_text"][value="${text}"]`);
  await expect(item("rope")).toBeVisible();
  await waitForScreen(page);
  await lateSaves(page);

  await page.getByRole("button", { name: "Remove rope" }).dblclick();
  await expect(item("rope")).toHaveCount(0);
  await waitForScreen(page);
  await expect(item("lamp")).toHaveCount(1);

  const field = page.locator('input[name="item_text"]').last();
  await field.fill("iron key");
  await field.press("Enter");
  const last = savedPost(page, "brass");
  await field.fill("brass key");
  await field.press("Enter");
  await last;
  await waitForScreen(page);
  await expect(item("brass key")).toHaveCount(1);
  await expect(item("iron key")).toHaveCount(0);
  await expect(item("key")).toHaveCount(0);
});

// [docs/specs/browser_worlds.md] SCENARIO: 32
test("what is not a whole number is not saved", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await page.locator('a[href*="/edit/trigger/"]').first().click();
  const field = page.locator(".frame-number input").first();
  await expect(field).toBeVisible();
  await field.fill("7");
  await field.press("Tab");
  await waitForScreen(page);
  let posts = 0;
  page.on("request", (req) => (posts += req.method() === "POST" && req.url().includes("/triggers/") ? 1 : 0));
  await field.fill("");
  await field.pressSequentially("1e");
  await field.press("Tab");
  await expect(page.getByText("This is not a whole number, so it was not saved.")).toBeVisible();
  expect(posts).toBe(0);
});
