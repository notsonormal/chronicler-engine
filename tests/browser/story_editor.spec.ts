import type { Locator, Page } from "@playwright/test";
import type { Engine } from "./support/engine";
import { expect, openDashboard, test } from "./support/fixtures";
import { askNow, slowTheTimer } from "./support/screen";

async function openStory(page: Page, engine: Engine, objective?: string): Promise<void> {
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await page.locator('[data-tab="worlds"]').click();
  await page.locator('[data-worlds-sel="world:the_pk_girl"]').click();
  await page.locator('[data-worlds-sel="world:the_pk_girl:story"]').first().click();
  await expect(page.locator(".story-editor")).toBeVisible();
  if (!objective) return;
  await inList(page, objective).click();
  await expect(field(page, "name", objective)).toBeVisible();
}

function inList(page: Page, objective: string): Locator {
  return page.locator(`.story-list [data-worlds-sel^="world:the_pk_girl:objective:${objective}"]`);
}

function field(page: Page, form: string, objective: string): Locator {
  return page.locator(`[id^="story-${form}-${objective}"]`).locator("input[type=text], textarea");
}

const note = (page: Page) => page.locator(".story-note");
const undo = (page: Page) => page.locator("[data-story-undo]");

// [docs/specs/browser_story_editor.md] SCENARIO: 1
test("a person adds an Objective from the picture, fills it in, and undoes a delete @chromium", async ({ page, launch }) => {
  await openStory(page, await launch(), "the_run");
  await page.locator(".story-box-new").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator('input[name="name"]').fill("Hide in the lab");
  await expect(dialog.locator('input[name="where"][value="after"]')).toBeChecked();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(field(page, "name", "hide_in_the_lab")).toHaveValue("Hide in the lab");
  await expect(note(page)).toHaveAttribute("data-note", "“Hide in the lab” is added. “The rescue” now waits for it.");
  await expect(inList(page, "hide_in_the_lab")).toContainText("needs its text and its ending");
  await expect(page.locator('[id^="story-box-hide_in_the_lab"]')).toContainText("needs its text and its ending");

  await field(page, "direction", "hide_in_the_lab").fill("They hide.");
  await field(page, "direction", "hide_in_the_lab").blur();
  await expect(page.locator("#story-saved")).toHaveAttribute("data-saved", "");
  await field(page, "done", "hide_in_the_lab").fill("The guards have passed.");
  await field(page, "done", "hide_in_the_lab").blur();
  await expect(inList(page, "hide_in_the_lab")).not.toContainText("needs its");

  await page.locator("#story-delete").click();
  await expect(inList(page, "hide_in_the_lab")).toHaveCount(0);
  await expect(note(page)).toHaveAttribute("data-note", /“The rescue” now waits for “The run”/);
  await expect(undo(page)).toBeFocused();
  await undo(page).click();
  await inList(page, "hide_in_the_lab").click();
  await expect(field(page, "direction", "hide_in_the_lab")).toHaveValue("They hide.");
});

// [docs/specs/browser_story_editor.md] SCENARIO: 2
test("a screen load keeps text that is not saved yet, and Undo drops it", async ({ page, launch }) => {
  await openStory(page, await launch(), "the_run");
  const text = field(page, "direction", "the_run");
  const first = await text.inputValue();
  await text.fill("They run left.");
  await askNow(page);
  await expect(text).toHaveValue("They run left.");
  await text.blur();
  await expect(undo(page)).toBeEnabled();
  await text.fill("They run right.");
  await undo(page).click();
  await expect(text).toHaveValue("They run left.");
  await undo(page).click();
  await expect(text).toHaveValue(first);
  await expect(undo(page)).toBeDisabled();
});

// [docs/specs/browser_story_editor.md] SCENARIO: 3
test("a refused name stays in its field with the reason", async ({ page, launch }) => {
  await openStory(page, await launch(), "the_run");
  const name = field(page, "name", "the_run");
  const reason = page.locator("#story-name-the_run [data-error-slot]");
  await name.fill("");
  await name.press("Enter");
  await expect(reason).toContainText("Objective name cannot be empty");
  await askNow(page);
  await expect(name).toHaveValue("");
  await name.fill("The long run");
  await name.press("Enter");
  await expect(inList(page, "the_run")).toContainText("The long run");
  await expect(reason).toBeEmpty();
});

// [docs/specs/browser_story_editor.md] SCENARIO: 4
test("the find box narrows the list and survives a selection", async ({ page, launch }) => {
  await openStory(page, await launch());
  const shown = page.locator(".story-list [data-find]:visible");
  const all = await shown.count();
  await page.locator("#story-find").fill("dinner");
  await expect(inList(page, "home_for_dinner")).toBeVisible();
  await expect(inList(page, "the_chase")).toBeHidden();
  const found = await shown.count();
  expect(found).toBeLessThan(all);
  await inList(page, "home_for_dinner").click();
  await expect(field(page, "name", "home_for_dinner")).toBeVisible();
  await expect(shown).toHaveCount(found);
  await page.locator("#story-find").fill("hatchway");
  await expect(inList(page, "the_run")).toBeVisible();
  await expect(inList(page, "the_run")).toHaveAttribute("data-match", /hatchway/);
});

// [docs/specs/browser_story_editor.md] SCENARIO: 5
test("a save that does not reach the engine keeps the text", async ({ page, launch }) => {
  await openStory(page, await launch(), "the_run");
  await page.route("**/objectives/the_run", (route) => route.abort());
  const text = field(page, "direction", "the_run");
  await text.fill("They run left.");
  await text.blur();
  await expect(page.locator("#failure-banner")).toContainText("The engine is unreachable");
  await expect(text).toHaveValue("They run left.");
  await expect(page.locator("#story-saved")).not.toHaveAttribute("data-saved");
});

// [docs/specs/browser_story_editor.md] SCENARIO: 6
test("an edit of an Objective that another tab deleted says that it is gone", async ({ page, launch }) => {
  const engine = await launch();
  await openStory(page, engine, "the_run");
  const text = field(page, "direction", "the_run");
  await text.fill("They run left.");
  await page.request.post(`${engine.url}/worlds/the_pk_girl/objectives/the_run/delete`);
  await text.blur();
  await expect(page.locator("#notice")).toContainText("no longer exists");
  await askNow(page);
  await expect(inList(page, "the_run")).toHaveCount(0);
  await expect(text).toHaveCount(0);
  await expect(page.locator(".story-pane")).toContainText("Where a Game starts");
});

// [docs/specs/browser_story_editor.md] SCENARIO: 7
test("the selected Objective and the cursor stay through a load", async ({ page, launch }) => {
  await openStory(page, await launch(), "the_run");
  const text = field(page, "direction", "the_run");
  await text.evaluate((area: HTMLTextAreaElement) => {
    area.focus();
    area.setSelectionRange(5, 5);
  });
  await askNow(page);
  await expect(text).toBeFocused();
  expect(await text.evaluate((area: HTMLTextAreaElement) => area.selectionStart)).toBe(5);
  const form = page.locator("#story-direction-the_run");
  const before = await text.inputValue();
  await text.fill("x");
  await expect(form).toHaveAttribute("data-editing", "");
  await text.fill(before);
  await expect(form).not.toHaveAttribute("data-editing");
  const pick = page.locator("#story-add-needs-the_run select");
  await pick.selectOption("the_helicopter");
  await askNow(page);
  await expect(pick).toHaveValue("the_helicopter");
  await expect(undo(page)).toBeDisabled();
  await page.locator("#story-add-needs-the_run button").press("Enter");
  await expect(page.locator("#story-needs-the_run .story-item")).toHaveText([/The helicopter/, /The small window/]);
  await expect(pick).toHaveValue("");
  await page.locator('#story-needs-the_run button[value="the_helicopter"]').press("Enter");
  await expect(page.locator("#story-needs-the_run .story-item")).toHaveText([/The small window/]);
  await page.reload();
  await expect(field(page, "name", "the_run")).toHaveValue("The run");
});
