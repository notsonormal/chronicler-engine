import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { needsRealClicks } from "./support/chromium";

// [docs/specs/browser_room.md] SCENARIO: 1
test("the Room dialog previews each Room description and toggles new-Room fields", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  const btn = page.locator("#story-log .room-btn");
  await expect(btn).toBeVisible();
  await btn.click();

  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  const select = page.locator("#room-select");
  const description = page.locator("#room-select-description");
  const newFields = page.locator("#room-new-fields");
  const nameInput = page.locator("#room-new-name");

  const firstDesc = "The dungeon of the Blackwood Estate in the Royal Capital. It is cool and dim, and it has a heavy door.";
  const secondDesc = "The Blackwood Estate in the Royal Capital.";
  await expect(description).toHaveText(firstDesc);
  await expect(newFields).toBeHidden();

  await select.selectOption("estate");
  await expect(description).toHaveText(secondDesc);
  await expect(newFields).toBeHidden();

  await select.selectOption("__new__");
  await expect(description).toBeHidden();
  await expect(newFields).toBeVisible();
  await expect(nameInput).toHaveAttribute("required", "");
  await expect(nameInput).toBeFocused();

  await select.selectOption("dungeon");
  await expect(newFields).toBeHidden();
  await expect(nameInput).not.toHaveAttribute("required");
  await expect(description).toBeVisible();
  await expect(description).toHaveText(firstDesc);
});

// Real clicks: Room on a story entry, and Save of its dialog.
// [docs/specs/browser_room.md] SCENARIO: 2
test("creating an added Room from the last Message works while the Rewrite panel is open and persists across reload", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await page.locator("#story-log .rewrite-btn").click();
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  const btn = page.locator("#story-log .room-btn");
  await expect(btn).toBeVisible();
  await expect(btn.locator(".room-btn-label")).toHaveText("Estate Dungeon");
  await btn.click();

  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  await page.locator("#room-select").selectOption("__new__");
  await page.locator("#room-new-name").fill("Downtown Café");
  await page.locator("#room-new-description").fill("Warm espresso.");
  await dialog.locator('button[type="submit"]').click();

  await expect(dialog).toBeHidden();
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#story-log .location-header")).toHaveText("Downtown Café");
  await expect(page.locator("#story-log .room-btn .room-btn-label")).toHaveText("Downtown Café");

  await page.reload();
  await waitForScreen(page);
  await expect(page.locator("#rewrite-panel")).toBeHidden();
  await expect(page.locator("#story-log .location-header")).toHaveText("Downtown Café");
  await expect(page.locator("#story-log .room-btn .room-btn-label")).toHaveText("Downtown Café");
});
