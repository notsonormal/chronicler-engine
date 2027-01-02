import type { Locator, Page } from "@playwright/test";
import { needsFileInputReset, needsLayout, needsRealClicks } from "./support/chromium";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { slowTheTimer } from "./support/screen";

const TINY_PNG = Buffer.from([
  0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
  0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
  0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41, 0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
  0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xdd, 0x8d, 0xb0, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
  0x44, 0xae, 0x42, 0x60, 0x82,
]);

async function openWorldsTab(page: Page): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

async function expandRedmistAndSelectGabriella(page: Page): Promise<void> {
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('.world-tree [data-worlds-sel="world:redmist_estate:character:gabriella"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Gabriella");
}

function headshotSlot(page: Page): Locator {
  return page.locator('#edit-dialog [data-slot="headshot_image"]');
}

// [docs/specs/browser_characters.md] SCENARIO: 1
test("tabbed Character editor switches ARIA tabs cleanly across all four sections", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await page.setViewportSize({ width: 1280, height: 500 });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await expandRedmistAndSelectGabriella(page);

  await page.locator("#character-edit-open-redmist_estate-gabriella").click();
  const dialog = page.locator("#edit-dialog");
  const cardBtn = dialog.locator("#char-tab-btn-card");
  const relBtn = dialog.locator("#char-tab-btn-rel");
  const portraitBtn = dialog.locator("#char-tab-btn-portrait");
  const triggersBtn = dialog.locator("#char-tab-btn-triggers");
  await expect(cardBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#char-tab-card")).toBeVisible();
  await expect(dialog.locator("#char-tab-rel")).toBeHidden();
  await expect(dialog.locator("#char-tab-portrait")).toBeHidden();
  await expect(dialog.locator("#char-tab-triggers")).toBeHidden();

  await relBtn.click();
  await expect(relBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#char-tab-rel")).toBeVisible();
  await expect(dialog.locator("#char-tab-card")).toBeHidden();

  await portraitBtn.click();
  await expect(portraitBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#char-tab-portrait")).toBeVisible();

  await triggersBtn.click();
  await expect(triggersBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#char-tab-triggers")).toBeVisible();
  await expect(dialog.locator("#char-tab-triggers [data-worlds-sel]")).toHaveCount(0);

  await triggersBtn.press("ArrowRight");
  await expect(cardBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#char-tab-card")).toBeVisible();
  await cardBtn.press("ArrowLeft");
  await expect(triggersBtn).toHaveAttribute("aria-selected", "true");
  await triggersBtn.press("ArrowRight");
  await expect(cardBtn).toHaveAttribute("aria-selected", "true");

  await dialog.evaluate((el) => {
    el.scrollTop = 48;
  });
  await expect(dialog.locator("#character-name")).toBeInViewport();
  let saveRequests = 0;
  const countSave = (req: { method(): string; url(): string }) => {
    if (req.method() === "POST" && new URL(req.url()).pathname.includes("/characters")) {
      saveRequests += 1;
    }
  };
  page.on("request", countSave);
  await dialog.locator('button[data-close-dialog]').click();
  await expect(dialog).toBeHidden();
  page.off("request", countSave);
  expect(saveRequests).toBe(0);

  await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();
  await page.locator("#character-new-open-redmist_estate").click();
  await expect(dialog.locator("#character-name")).toBeVisible();
  const scrollTop = await dialog.evaluate((el) => el.scrollTop);
  expect(scrollTop).toBe(0);

  await dialog.locator("#character-key").fill("valid_key");
  await dialog.locator("#character-name").fill("");
  await dialog.locator("#char-tab-btn-portrait").click();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog.locator('[data-error-slot="character-form"]')).toBeVisible();
  await expect(dialog.locator('[data-error-slot="character-form"]')).toContainText("Name cannot be empty");
});

// [docs/specs/browser_characters.md] SCENARIO: 2
test("key auto-fills from Name on create until manually edited and stays read-only on edit", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();
  await page.locator("#character-new-open-redmist_estate").click();

  const dialog = page.locator("#edit-dialog");
  const nameInput = dialog.locator("#character-name");
  const keyInput = dialog.locator("#character-key");
  await nameInput.fill("Elara Vance!");
  await expect(keyInput).toHaveValue("elara_vance");

  await keyInput.fill("custom_elara");
  await expect(keyInput).toHaveAttribute("data-touched", "1");
  await nameInput.fill("Changed Name");
  await expect(keyInput).toHaveValue("custom_elara");

  await dialog.locator("button[data-close-dialog]").click();
  await expect(dialog).toBeHidden();

  await page.locator('.world-tree [data-worlds-sel="world:redmist_estate:character:gabriella"]').click();
  await page.locator("#character-edit-open-redmist_estate-gabriella").click();
  await expect(keyInput).toHaveJSProperty("readOnly", true);
  await nameInput.fill("Gabriella Renamed");
  await expect(keyInput).toHaveValue("gabriella");
});

// [docs/specs/browser_characters.md] SCENARIO: 3
test("relationship rows can be added and removed and only remaining row is posted", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();
  await page.locator("#character-new-open-redmist_estate").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#character-name").fill("Elara");
  await dialog.locator("#char-tab-btn-rel").click();

  const rows = dialog.locator("[data-rel-rows] [data-rel-row]");
  await expect(rows).toHaveCount(0);
  await dialog.locator("[data-rel-add]").click();
  await expect(rows).toHaveCount(1);
  await rows.nth(0).locator("[data-rel-with]").selectOption("carla");
  await rows.nth(0).locator("[data-rel-text]").fill("Kept relationship text.");

  await dialog.locator("[data-rel-add]").click();
  await expect(rows).toHaveCount(2);
  await rows.nth(1).locator("[data-rel-remove]").click();
  await expect(rows).toHaveCount(1);

  const reqPromise = page.waitForRequest(
    (req) => req.method() === "POST" && new URL(req.url()).pathname === "/worlds/redmist_estate/characters",
  );
  await dialog.locator('button[type="submit"]').click();
  const req = await reqPromise;
  const rawBody = req.postData() ?? "";
  const match = rawBody.match(/name="relationships_json"\r\n\r\n([\s\S]*?)\r\n--/);
  expect(match).not.toBeNull();
  const parsed = JSON.parse(match![1]) as Array<{ with: string; static: string }>;
  expect(parsed).toEqual([{ with: "carla", static: "Kept relationship text." }]);
  await expect(dialog).toBeHidden();
});

// [docs/specs/browser_characters.md] SCENARIO: 4
test("portrait slot picks an existing seed image, shows preview and path, and Remove clears it", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();
  await page.locator("#character-new-open-redmist_estate").click();

  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#char-tab-btn-portrait").click();
  const slot = headshotSlot(page);
  const grid = slot.locator("[data-slot-grid]");
  await expect(grid).toBeHidden();

  await slot.locator("[data-slot-pick]").click();
  await expect(grid).toBeVisible();
  const firstOption = grid.locator("[data-slot-choose]").first();
  const chosenPath = (await firstOption.getAttribute("data-path")) ?? "";
  expect(chosenPath).not.toBe("");
  await firstOption.click();

  await expect(slot.locator("[data-slot-input]")).toHaveValue(chosenPath);
  await expect(slot.locator("[data-slot-path]")).toHaveText(chosenPath);
  await expect(slot.locator("[data-slot-img]")).toBeVisible();
  await expect(slot.locator("[data-slot-clear]")).toHaveAttribute("aria-disabled", "false");

  await slot.locator("[data-slot-clear]").click();
  await expect(slot.locator("[data-slot-input]")).toHaveValue("");
  await expect(slot.locator("[data-slot-img]")).toBeHidden();
  await expect(slot.locator("[data-slot-clear]")).toHaveAttribute("aria-disabled", "true");
});

// Real clicks: Delete of a Character, and the confirm of the delete dialog.
// [docs/specs/browser_characters.md] SCENARIO: 5
test("creating, editing, and deleting a Character from the Worlds tab updates the tree and preview", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();

  await page.locator("#character-new-open-redmist_estate").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#character-name").fill("Elara Vance");
  await dialog.locator("#character-description").fill("Quiet archivist.");
  await dialog.locator("#character-secrets").fill("Holds the spare key.");

  await dialog.locator("#char-tab-btn-rel").click();
  await dialog.locator("[data-rel-add]").click();
  await dialog.locator("[data-rel-rows] [data-rel-with]").selectOption("gabriella");
  await dialog.locator("[data-rel-rows] [data-rel-text]").fill("Wary ally.");
  await dialog.locator("#character-inventory").fill("silver ring\nlantern");

  await dialog.locator("#char-tab-btn-portrait").click();
  const slot = headshotSlot(page);
  await slot.locator("[data-slot-pick]").click();
  const pickOption = slot.locator('[data-slot-choose][data-path="data/images/gabriella_headshot.png"]');
  await pickOption.click();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const leaf = page.locator('.world-tree [data-worlds-sel="world:redmist_estate:character:elara_vance"]');
  await expect(leaf).toBeVisible();
  await expect(page.locator(".world-cardlist")).toContainText("Elara Vance");
  await leaf.click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Elara Vance");
  await expect(page.locator('.world-fig-head img[src="/data/images/gabriella_headshot.png"]')).toBeVisible();

  await page.locator("#character-edit-open-redmist_estate-elara_vance").click();
  await dialog.locator("#character-description").fill("Updated archivist description.");
  await dialog.locator("#character-secrets").fill("Updated secret note.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("Updated archivist description.");
  await expect(page.locator(".world-pane")).toContainText("Updated secret note.");

  await page.locator("#character-delete-open-redmist_estate-elara_vance").click();
  await expect(dialog).toContainText("Delete Elara Vance?");
  await expect(dialog.locator("ul.effects")).toBeVisible();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await waitForScreen(page);

  await expect(leaf).toHaveCount(0);
  await expect(page.locator(".world-pane-head h2")).toHaveText("Redmist Estate");
});

// [docs/specs/browser_characters.md] SCENARIO: 6
test("a file chosen in a portrait slot previews and picking a seed image or Remove discards it", needsFileInputReset, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:characters"]').click();
  await page.locator("#character-new-open-redmist_estate").click();

  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#char-tab-btn-portrait").click();
  const slot = headshotSlot(page);
  const fileInput = slot.locator("[data-slot-file]");

  await fileInput.setInputFiles({
    name: "portrait.png",
    mimeType: "image/png",
    buffer: TINY_PNG,
  });
  await expect(slot.locator("[data-slot-img]")).toBeVisible();
  await expect(slot.locator("[data-slot-path]")).toHaveText("portrait.png");
  await expect(slot.locator("[data-slot-clear]")).toHaveAttribute("aria-disabled", "false");
  expect(await fileInput.evaluate((el: HTMLInputElement) => el.files?.length ?? 0)).toBe(1);

  await slot.locator("[data-slot-pick]").click();
  const pickOption = slot.locator("[data-slot-choose]").first();
  const pickedPath = (await pickOption.getAttribute("data-path")) ?? "";
  await pickOption.click();
  expect(await fileInput.evaluate((el: HTMLInputElement) => el.files?.length ?? 0)).toBe(0);
  await expect(slot.locator("[data-slot-input]")).toHaveValue(pickedPath);

  await fileInput.setInputFiles({
    name: "portrait2.png",
    mimeType: "image/png",
    buffer: TINY_PNG,
  });
  await expect(slot.locator("[data-slot-path]")).toHaveText("portrait2.png");
  await slot.locator("[data-slot-clear]").click();
  expect(await fileInput.evaluate((el: HTMLInputElement) => el.files?.length ?? 0)).toBe(0);
  await expect(slot.locator("[data-slot-input]")).toHaveValue("");
  await expect(slot.locator("[data-slot-img]")).toBeHidden();
  await expect(slot.locator("[data-slot-clear]")).toHaveAttribute("aria-disabled", "true");
});

// [docs/specs/browser_characters.md] SCENARIO: 7
test("Character speech colour can be set via picker, cleared via None, and fits 1280 and 375 px viewports", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await expandRedmistAndSelectGabriella(page);

  await page.locator("#character-edit-open-redmist_estate-gabriella").click();
  const dialog = page.locator("#edit-dialog");
  const picker = dialog.locator("#character-colour-picker");
  const hexInput = dialog.locator("#character-colour");
  const noneBtn = dialog.locator("[data-colour-none]");

  await expect(hexInput).toHaveValue("");
  await expect(picker).toHaveValue("#888888");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "true");
  await expect(picker).toHaveClass(/is-unset/);

  const swatchMetrics = await picker.evaluate((el) => ({
    paddingTop: getComputedStyle(el).paddingTop,
    height: el.getBoundingClientRect().height,
  }));
  expect(swatchMetrics.paddingTop).toBe("2px");
  expect(swatchMetrics.height).toBeGreaterThan(20);

  for (const vp of [
    { width: 1280, height: 800 },
    { width: 375, height: 812 },
  ]) {
    await page.setViewportSize(vp);
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(vp.width);
    const overflow = await dialog.evaluate((el) => ({
      doc: document.documentElement.scrollWidth > document.documentElement.clientWidth,
      dlg: el.scrollWidth > el.clientWidth,
    }));
    expect(overflow.doc, `document overflow at ${vp.width}`).toBe(false);
    expect(overflow.dlg, `dialog overflow at ${vp.width}`).toBe(false);
  }
  await page.setViewportSize({ width: 1280, height: 800 });

  await picker.fill("#7fd9ff");
  await expect(hexInput).toHaveValue("#7fd9ff");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "false");
  await expect(picker).not.toHaveClass(/is-unset/);

  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("#7fd9ff");

  await page.locator("#character-edit-open-redmist_estate-gabriella").click();
  await expect(hexInput).toHaveValue("#7fd9ff");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "false");

  await noneBtn.click();
  await expect(hexInput).toHaveValue("");
  await expect(picker).toHaveValue("#888888");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "true");
  await expect(picker).toHaveClass(/is-unset/);

  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("Palette (default).");

  await page.locator("#character-edit-open-redmist_estate-gabriella").click();
  await expect(hexInput).toHaveValue("");
});
