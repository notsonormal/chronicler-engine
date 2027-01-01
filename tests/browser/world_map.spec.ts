import type { Page } from "@playwright/test";
import type { Engine } from "./support/engine";
import { expect, openDashboard, test } from "./support/fixtures";
import { openWorldEditor } from "./support/worlds";
import { acceptDialogs } from "./support/dialogs";

async function openMap(page: Page, engine: Engine, world: string): Promise<void> {
  await openDashboard(page, engine);
  await openWorldEditor(page, world);
  await page.locator(`.frame-screens a[href="#world/${world}/map"]`).click();
  await expect(page.locator(".map-draw[data-drawn]").first()).toBeVisible();
}

const boxes = (page: Page) => page.locator(".map-draw .map-room");
const box = (page: Page, name: string) => page.locator(".map-draw a.room-map-label", { hasText: name });
const drawerName = (page: Page) => page.locator('.map-drawer input[name="name"]');

// [docs/specs/browser_map.md] SCENARIO: 1
test("a person adds a Room beside another one on the Map, renames it, and deletes it @chromium", async ({ page, launch }) => {
  await openMap(page, await launch(), "redmist_estate");
  const count = await boxes(page).count();
  await box(page, "Front Gates").press("Enter");
  await expect(drawerName(page)).toHaveValue("Front Gates");
  await expect(box(page, "Front Gates")).toBeFocused();

  // A starting scenario starts here, so the delete is refused, and the notice names the Room.
  await acceptDialogs(page, { once: true });
  await page.locator('.map-drawer [id^="world-room-delete"]').click();
  await expect(page.getByText("Delete of “Front Gates”")).toBeVisible();

  await page.getByRole("button", { name: "Add a Room south of Front Gates" }).click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator('input[name="name"]').fill("Gate House");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(drawerName(page)).toHaveValue("Gate House");
  await expect(boxes(page)).toHaveCount(count + 1);

  await drawerName(page).fill("Lodge");
  await drawerName(page).blur();
  await expect(box(page, "Lodge")).toBeVisible();

  await acceptDialogs(page, { once: true });
  await page.locator('.map-drawer [id^="world-room-delete"]').click();
  await expect(boxes(page)).toHaveCount(count);
});

// [docs/specs/browser_map.md] SCENARIO: 2
test("the Map shows what the player sees at a moment @chromium", async ({ page, launch }) => {
  await openMap(page, await launch(), "the_pk_girl");
  const count = await boxes(page).count();
  const show = page.locator(".map-bar select").first();
  await show.selectOption({ index: 1 });
  await expect(page.locator(".map-legend")).toContainText("the player knows");
  expect(await boxes(page).count()).toBeLessThan(count);
  await show.selectOption({ label: "Every Room" });
  await expect(boxes(page)).toHaveCount(count);

  // On a phone, a picture of a few Rooms fits the screen: the margins of the + signs count.
  await page.setViewportSize({ width: 375, height: 812 });
  await show.selectOption({ label: "At “The small window”" });
  await expect(page.locator(".map-legend")).toContainText("the player knows");
  await expect.poll(() => page.locator("#world-map-picture").evaluate((el) => el.scrollWidth - el.clientWidth)).toBe(0);
});
