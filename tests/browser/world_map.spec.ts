import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import type { Engine } from "./support/engine";
import { expect, openDashboard, test } from "./support/fixtures";
import { openWorldEditor } from "./support/worlds";
import { acceptDialogs } from "./support/dialogs";
import { needsLayout } from "./support/chromium";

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
  // The refusal ends here, and does not show again under the buttons of the dialog.
  await expect(page.locator("#notice")).toBeHidden();
  await expect(page.locator("#edit-dialog-status")).toBeEmpty();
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
test("the Map shows what the player sees at a moment", needsLayout, async ({ page, launch }) => {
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

/** A Region of 150 Rooms, 30 wide and 5 high, beside the shipped ones. */
function addLargeRegion(dir: string): void {
  const path = join(dir, "worlds/redmist_estate/map.json");
  const map = JSON.parse(readFileSync(path, "utf8"));
  const columns = 30;
  const rooms = Array.from({ length: 150 }, (_, i) => ({
    id: `big${i}`,
    name: `Hall ${i + 1}`,
    description: "A hall.",
    exits: {
      ...(i % columns > 0 ? { west: `big${i - 1}` } : {}),
      ...(i % columns < columns - 1 ? { east: `big${i + 1}` } : {}),
      ...(i >= columns ? { north: `big${i - columns}` } : {}),
      ...(i < 150 - columns ? { south: `big${i + columns}` } : {}),
    },
    items: [],
  }));
  map.overworld.regions.push({ id: "big", name: "Barracks", travel_room: "big0", rooms });
  writeFileSync(path, JSON.stringify(map));
}

// [docs/specs/browser_map.md] SCENARIO: 3
test("a large Map scrolls with the mouse and the keyboard, and shows the Room that is chosen", needsLayout, async ({ page, launch }) => {
  await openMap(page, await launch({}, { prepareData: addLargeRegion }), "redmist_estate");
  const picture = page.locator("#world-map-picture");
  const scrolled = () => picture.evaluate((el) => [el.scrollLeft, el.scrollTop]);

  await picture.hover();
  await page.mouse.wheel(0, 300);
  await expect.poll(async () => (await scrolled())[1]).toBeGreaterThan(0);
  await picture.focus();
  await page.keyboard.press("ArrowRight");
  await expect.poll(async () => (await scrolled())[0]).toBeGreaterThan(0);

  await page.locator(".map-bar select", { hasText: "Find a Room" }).selectOption({ label: "Hall 150 (Barracks)" });
  await expect(drawerName(page)).toHaveValue("Hall 150");
  await expect(box(page, "Hall 150")).toBeInViewport();
});

// [docs/specs/browser_map.md] SCENARIO: 4
test("the notice of a refused delete ends when the delete works", async ({ page, launch }) => {
  await openMap(page, await launch(), "redmist_estate");
  const count = await boxes(page).count();
  await box(page, "Front Gates").press("Enter");
  await page.getByRole("button", { name: "Add a Room south of Front Gates" }).click();
  await page.locator('#edit-dialog input[name="name"]').fill("Gate House");
  await page.locator('#edit-dialog button[type="submit"]').click();
  await expect(drawerName(page)).toHaveValue("Gate House");
  let refuse = true;
  await page.route("**/worlds/redmist_estate/rooms/*/delete", async (route) => {
    if (!refuse) return route.fallback();
    refuse = false;
    await route.fulfill({ status: 400, body: "This Room is in use." });
  });
  const remove = page.locator('.map-drawer [id^="world-room-delete"]');
  await acceptDialogs(page, { once: true });
  await remove.click();
  await expect(page.locator("#notice")).toContainText("This Room is in use.");
  await acceptDialogs(page, { once: true });
  await remove.click();
  await expect(boxes(page)).toHaveCount(count);
  await expect(page.locator("#notice")).toBeHidden();
});
