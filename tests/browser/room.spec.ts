import { expect, gameOf, openDashboard, test, waitForScreen } from "./support/fixtures";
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

// [docs/specs/browser_room.md] SCENARIO: 3
test("changing Room in one tab acts on that tab's Game only", async ({ page, context, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const g1 = await gameOf(page);

  const res = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: "Room Tab Two",
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(res.ok()).toBe(true);
  const g2 = res.headers()["x-game"] ?? "";
  expect(g2).not.toBe(g1);

  const tab2 = await context.newPage();
  await tab2.goto(engine.url + `/?game=${g2}`);
  await waitForScreen(tab2);
  expect(await gameOf(tab2)).toBe(g2);

  await tab2.locator("#story-log .room-btn").click();
  await expect(tab2.locator("#edit-dialog")).toBeVisible();
  await tab2.locator("#room-select").selectOption("estate");
  await tab2.locator('#edit-dialog button[type="submit"]').click();
  await expect(tab2.locator("#edit-dialog")).toBeHidden();
  await expect(tab2.locator("#story-log .location-header")).toHaveText("Blackwood Estate");

  await expect(page.locator("#story-log .location-header")).toHaveText("Estate Dungeon");
});
