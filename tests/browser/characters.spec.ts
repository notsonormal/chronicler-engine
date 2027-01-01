import type { Locator, Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import type { Engine } from "./support/engine";
import { openGroup, openWorldEditor, partLink, selectPart } from "./support/worlds";
import { slowTheTimer } from "./support/screen";

const TINY_PNG = Buffer.from([
  0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
  0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
  0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41, 0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
  0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xdd, 0x8d, 0xb0, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
  0x44, 0xae, 0x42, 0x60, 0x82,
]);

async function openCharacter(page: Page, engine: Engine, key: string): Promise<void> {
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", key);
}

const field = (page: Page, name: string): Locator => page.locator(`.frame-page [id="character-field-${name}"]`);
const headshot = (page: Page): Locator => page.locator('.frame-page [data-slot="headshot_image"]');
const saved = (page: Page): Locator => page.locator("#world-saved");

/** Leaves the field and waits until the screen shows what is stored. */
async function leave(page: Page, control: Locator): Promise<void> {
  const answered = page.waitForResponse((response) => response.request().method() === "POST");
  await control.blur();
  await answered;
  await waitForScreen(page);
}

// [docs/specs/browser_characters.md] SCENARIO: 1
test("each field of a Character is saved when the client leaves it and stays after a reload", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openCharacter(page, engine, "gabriella");

  await field(page, "description").fill("A guard of the gate.");
  await leave(page, field(page, "description"));
  await field(page, "secrets").fill("She has the second key.");
  await leave(page, field(page, "secrets"));
  await field(page, "mode").selectOption("keyed");
  await expect(saved(page)).toHaveAttribute("data-saved", "");

  await page.reload();
  await openWorldEditor(page, "redmist_estate");
  await selectPart(page, "character", "gabriella");
  await expect(field(page, "description")).toHaveValue("A guard of the gate.");
  await expect(field(page, "secrets")).toHaveValue("She has the second key.");
  await expect(field(page, "mode")).toHaveValue("keyed");
});

// [docs/specs/browser_characters.md] SCENARIO: 2
test("a new Character asks for a name and opens its page with the name kept", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await openGroup(page, "Characters");
  await page.locator("#character-new-open-redmist_estate").click();

  const dialog = page.locator("#edit-dialog");
  await dialog.locator('input[name="name"]').fill("Elara Vance");
  await dialog.locator('button[type="submit"]').click();

  await expect(dialog).toBeHidden();
  await expect(page.locator('[id^="world-part-character-elara_vance"]')).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".frame-part h2")).toHaveText("Elara Vance");
  await expect(field(page, "name")).toHaveValue("Elara Vance");
});

// [docs/specs/browser_characters.md] SCENARIO: 3
test("a Relationship is added, changed and removed on the page of a Character", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await openGroup(page, "Characters");
  await page.locator("#character-new-open-redmist_estate").click();
  await page.locator('#edit-dialog input[name="name"]').fill("Elara");
  await page.locator('#edit-dialog button[type="submit"]').click();
  await expect(page.locator(".frame-part h2")).toHaveText("Elara");

  const added = page.locator(".frame-rel-new");
  await added.locator('select[name="partner"]').selectOption("character:carla");
  await added.locator("textarea").fill("Wary ally.");
  await added.locator('button[type="submit"]').click();
  const text = page.locator(".frame-rel textarea");
  await expect(text).toHaveValue("Wary ally.");

  await text.fill("Trusted ally.");
  await leave(page, text);
  await expect(text).toHaveValue("Trusted ally.");

  await page.locator(".frame-rel button").click();
  await expect(page.locator(".frame-rel")).toHaveCount(0);
});

// [docs/specs/browser_characters.md] SCENARIO: 4
test("a picture is picked and removed on the page of a Character, and each is saved", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openCharacter(page, engine, "gabriella");
  const slot = headshot(page);

  await slot.locator("[data-slot-pick]").click();
  await slot.locator('[data-slot-choose][data-path="data/images/carla_headshot.png"]').click();
  await expect(saved(page)).toHaveAttribute("data-saved", "");
  await waitForScreen(page);
  await expect(slot.locator("[data-slot-input]")).toHaveValue("data/images/carla_headshot.png");

  await slot.locator("[data-slot-clear]").click();
  await waitForScreen(page);
  await expect(slot.locator("[data-slot-input]")).toHaveValue("");
  await expect(slot.locator("[data-slot-img]")).toBeHidden();
});

// [docs/specs/browser_characters.md] SCENARIO: 5
test("a deleted Character comes back with its picture after Undo", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openCharacter(page, engine, "gabriella");
  const picture = await headshot(page).locator("[data-slot-input]").inputValue();

  await page.locator("#character-delete-open-redmist_estate-gabriella").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toContainText("Delete Gabriella?");
  await expect(dialog.locator("ul.effects")).toBeVisible();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(partLink(page, "character", "gabriella")).toHaveCount(0);
  await expect(page.locator("#world-settings-redmist_estate")).toBeVisible();

  await page.locator("#world-undo").click();
  await expect(partLink(page, "character", "gabriella")).toHaveCount(1);
  await selectPart(page, "character", "gabriella");
  await expect(headshot(page).locator("[data-slot-input]")).toHaveValue(picture);
  await expect(headshot(page).locator("[data-slot-img]")).toHaveJSProperty("complete", true);
});

// [docs/specs/browser_characters.md] SCENARIO: 6
test("an uploaded picture is saved, and a file that is no image leaves the old picture", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openCharacter(page, engine, "gabriella");
  const slot = headshot(page);
  const input = slot.locator("[data-slot-input]");
  const before = await input.inputValue();
  const file = slot.locator("[data-slot-file]");

  await file.setInputFiles({ name: "note.png", mimeType: "image/png", buffer: Buffer.from("not an image") });
  const reason = page.locator('.frame-image [data-error-slot="character-headshot-image"]');
  await expect(reason).toContainText("PNG, JPEG or WebP");
  await waitForScreen(page);
  await expect(input).toHaveValue(before);
  await expect(reason).toContainText("PNG, JPEG or WebP");

  await file.setInputFiles({ name: "portrait.png", mimeType: "image/png", buffer: TINY_PNG });
  await expect(input).not.toHaveValue(before);
  await waitForScreen(page);
  await expect(reason).toBeHidden();
});
