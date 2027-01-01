import type { Locator, Page } from "@playwright/test";
import type { Engine } from "./support/engine";
import { expect, openDashboard, test } from "./support/fixtures";
import { openGroup, openWorldEditor } from "./support/worlds";
import { needsLayout } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { askNow, slowTheTimer } from "./support/screen";

async function openLines(page: Page, engine: Engine, objective?: string): Promise<void> {
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "the_pk_girl");
  await page.locator('.frame-screens a[href="#world/the_pk_girl/lines"]').click();
  await expect(page.locator(".story-lines")).toBeVisible();
  if (!objective) return;
  await box(page, objective).click();
  await expect(drawerName(page)).toBeVisible();
}

const box = (page: Page, objective: string): Locator => page.locator(`[id^="story-box-${objective}"] .story-box-name`);
const drawerName = (page: Page): Locator => page.locator('.lines-drawer input[name="name"]');
const onPage = (page: Page, name: string): Locator => page.locator(`.frame-page [name="${name}"]`);
const note = (page: Page) => page.locator(".frame-note");
const undo = (page: Page) => page.locator("#world-undo");

// [docs/specs/browser_story_lines.md] SCENARIO: 1
test("a person adds an Objective from the picture, fills it in on its page, and undoes a delete @chromium", async ({ page, launch }) => {
  await openLines(page, await launch(), "the_run");
  await page.locator(".story-box-new").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator('input[name="name"]').fill("Hide in the lab");
  await expect(dialog.locator('input[name="where"][value="after"]')).toBeChecked();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(drawerName(page)).toHaveValue("Hide in the lab");
  await expect(note(page)).toHaveAttribute("data-note", "“Hide in the lab” is added. “The rescue” now waits for it.");
  await expect(box(page, "hide_in_the_lab")).toContainText("needs its Direction and its End condition");

  await page.locator("#lines-open-page").click();
  await onPage(page, "direction").fill("They hide.");
  await onPage(page, "direction").blur();
  await expect(page.locator("#world-saved")).toHaveAttribute("data-saved", "");
  await onPage(page, "done_when").fill("The guards have passed.");
  await onPage(page, "done_when").blur();

  await acceptDialogs(page, { once: true });
  await page.locator(`[id^="world-objective-delete-the_pk_girl-hide_in_the_lab"]`).click();
  await expect(note(page)).toHaveAttribute("data-note", /“The rescue” now waits for “The run”/);
  await undo(page).click();
  await page.locator('.frame-screens a[href="#world/the_pk_girl/lines"]').click();
  await box(page, "hide_in_the_lab").click();
  await expect(page.locator(".lines-direction")).toHaveText("They hide.");
});

// [docs/specs/browser_story_lines.md] SCENARIO: 2
test("a screen load keeps a name that is not saved yet, and Undo drops it", needsLayout, async ({ page, launch }) => {
  await openLines(page, await launch(), "the_run");
  const name = drawerName(page);
  await name.fill("Run left");
  await askNow(page);
  await expect(name).toHaveValue("Run left");
  await name.blur();
  await expect(undo(page)).toBeEnabled();
  await name.fill("Run right");
  await undo(page).click();
  await expect(name).toHaveValue("Run left");
  await undo(page).click();
  await expect(name).toHaveValue("The run");
  await expect(undo(page)).toBeDisabled();
});

// [docs/specs/browser_story_lines.md] SCENARIO: 3
test("a refused name stays in its field with the reason", needsLayout, async ({ page, launch }) => {
  await openLines(page, await launch(), "the_run");
  const name = drawerName(page);
  const reason = page.locator('.lines-drawer [data-error-slot="objective-name"]');
  await name.fill("");
  await name.press("Enter");
  await expect(reason).toContainText("Objective name cannot be empty");
  await askNow(page);
  await expect(name).toHaveValue("");
  await name.fill("The long run");
  await name.press("Enter");
  await expect(box(page, "the_run")).toContainText("The long run");
  await expect(reason).toBeEmpty();
});

// [docs/specs/browser_story_lines.md] SCENARIO: 4
test("the drawer opens and closes from the keyboard", async ({ page, launch }) => {
  await openLines(page, await launch());
  await expect(page.locator(".lines-drawer")).toContainText("Starting Objectives");
  await box(page, "the_run").press("Enter");
  await expect(drawerName(page)).toBeFocused();
  await expect(drawerName(page)).toHaveValue("The run");
  await page.locator("#lines-close").press("Enter");
  await expect(page.locator(".lines-drawer")).toContainText("Starting Objectives");
  await expect(page.locator(".story-box.is-selected")).toHaveCount(0);
});

// [docs/specs/browser_story_lines.md] SCENARIO: 5
test("a save that does not reach the engine keeps the text", needsLayout, async ({ page, launch }) => {
  await openLines(page, await launch(), "the_run");
  await page.route("**/objectives/the_run", (route) => route.abort());
  const name = drawerName(page);
  await name.fill("Run left");
  await name.blur();
  await expect(page.locator("#failure-banner")).toContainText("The engine is unreachable");
  await expect(name).toHaveValue("Run left");
  await expect(page.locator("#world-saved")).not.toHaveAttribute("data-saved");
});

// [docs/specs/browser_story_lines.md] SCENARIO: 6
test("an edit of an Objective that another tab deleted says that it is gone", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openLines(page, engine, "the_run");
  const name = drawerName(page);
  await name.fill("Run left");
  await page.request.post(`${engine.url}/worlds/the_pk_girl/objectives/the_run/delete`);
  await name.blur();
  await expect(page.locator("#notice")).toContainText("no longer exists");
  await askNow(page);
  await expect(box(page, "the_run")).toHaveCount(0);
  await expect(name).toHaveCount(0);
  await expect(page.locator(".lines-drawer")).toContainText("Starting Objectives");
});

// [docs/specs/browser_story_lines.md] SCENARIO: 7
test("the selected Objective and the cursor stay through a load", needsLayout, async ({ page, launch }) => {
  await openLines(page, await launch(), "the_run");
  const name = drawerName(page);
  await name.evaluate((input: HTMLInputElement) => {
    input.focus();
    input.setSelectionRange(2, 2);
  });
  await askNow(page);
  await expect(name).toBeFocused();
  expect(await name.evaluate((input: HTMLInputElement) => input.selectionStart)).toBe(2);

  const needs = page.locator(".lines-drawer .frame-list-field", { hasText: "Needs" }).first();
  await needs.locator("select").selectOption("the_helicopter");
  await expect(needs.locator(".frame-chip")).toHaveText([/The small window/, /The helicopter/]);
  await needs.getByRole("button", { name: "Remove The helicopter" }).press("Enter");
  await expect(needs.locator(".frame-chip")).toHaveText([/The small window/]);
  await page.reload();
  await expect(drawerName(page)).toHaveValue("The run");
});

// [docs/specs/browser_story_lines.md] SCENARIO: 8
test("the list of the Edit screen lets the person choose which Objective a new one follows", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "the_pk_girl");
  await openGroup(page, "Objectives");
  await page.locator("#world-parts #objective-new-open-the_pk_girl").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator('input[name="name"]').fill("Hide in the lab");
  await dialog.locator('select[name="objective"]').selectOption("the_run");
  await expect(dialog.locator(".story-spots")).toContainText("After “The run”");
  await expect(dialog.locator('input[name="name"]')).toHaveValue("Hide in the lab");

  await dialog.locator('input[name="where"][value="after"]').check();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".frame-part h2")).toHaveText("Hide in the lab");
  await expect(page.locator(".frame-page")).toContainText("The run");
});

