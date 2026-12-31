import { writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsLayout } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { askNow, pollUntilReady, slowTheTimer } from "./support/screen";

function seedManualEventsOnDeathFlag(dataDir: string): void {
  writeFileSync(
    join(dataDir, "worlds", "death_flag", "triggers.json"),
    JSON.stringify([
      {
        key: "dungeon_bell",
        room_id: "dungeon",
        repeat: false,
        narration: {
          name: "Dungeon Bell",
          narration_prompt: "A bronze bell tolls in the dungeon.",
        },
      },
      {
        key: "dungeon_gate",
        room_id: "dungeon",
        repeat: false,
        narration: {
          name: "Dungeon Gate",
          narration_prompt: "The heavy dungeon gate creaks.",
        },
      },
      {
        key: "estate_wind",
        room_id: "estate",
        repeat: true,
        narration: {
          name: "Estate Wind",
          narration_prompt: "A cold wind sweeps the estate.",
        },
      },
    ]),
  );
}

async function setGameEventsMode(page: Page, activeId: string, eventsMode: "manual" | "normal" | "instant"): Promise<void> {
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator(`#game-settings-open-${activeId}`)).toBeVisible();
  await page.locator(`#game-settings-open-${activeId}`).click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator(".game-settings-form form");
  await expect(form).toBeVisible();
  await form.locator('select[name="events"]').selectOption(eventsMode);
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#game-tab")).toHaveClass(/active/);
  await waitForScreen(page);
}

async function openWorldsTab(page: Page): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

// [docs/specs/browser_triggers.md] SCENARIO: 1
test("creating, editing, reordering, and deleting a Trigger from the Worlds tab updates the tree and preview", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:triggers"]').click();
  await expect(page.locator("#trigger-new-open-redmist_estate")).toBeVisible();

  await page.locator("#trigger-new-open-redmist_estate").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("form[data-trigger-form]");
  await expect(form).toBeVisible();

  await form.locator('input[name="name"]').fill("Merchant Warning");
  await expect(form.locator('input[name="key"]')).toHaveValue("merchant_warning");

  await form.locator('select[name="character_id"]').selectOption("gabriella");
  await form.locator('select[name="operator"]').selectOption("Eq");
  await form.locator('input[name="threshold"]').fill("2");
  await form.locator('select[name="room_id"]').selectOption("front_gates");
  await form.locator('input[name="repeat"]').check();
  await form.locator('textarea[name="narration_prompt"]').fill("A merchant warns you at the gates.");
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const treeLeaf = page.locator('.world-tree [data-worlds-sel="world:redmist_estate:trigger:merchant_warning"]');
  const previewRow = page.locator("#world-trigger-row-redmist_estate-merchant_warning");
  await expect(treeLeaf).toBeVisible();
  await expect(treeLeaf).toContainText("Merchant Warning");
  await expect(previewRow).toBeVisible();
  await expect(previewRow).toContainText("Merchant Warning");

  await page.locator("#trigger-row-edit-open-redmist_estate-merchant_warning").click();
  await expect(form).toBeVisible();
  await expect(form.locator('input[name="key"]')).toHaveJSProperty("readOnly", true);

  await form.locator('select[name="operator"]').selectOption("Lt");
  await form.locator('input[name="threshold"]').fill("0");
  await form.locator('button[type="submit"]').click();

  await expect(dialog).toBeVisible();
  const errorSlot = form.locator('[data-error-slot="trigger-form"]');
  await expect(errorSlot).toBeVisible();
  await expect(errorSlot).toContainText("fewer than 0 times");
  await expect(form.locator('select[name="operator"]')).toHaveValue("Lt");
  await expect(form.locator('input[name="threshold"]')).toHaveValue("0");

  await form.locator('select[name="operator"]').selectOption("Gte");
  await form.locator('input[name="threshold"]').fill("1");
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(previewRow).toContainText("at least 1 time");

  await previewRow.locator('button[aria-label="Move up"]').click();
  await expect(page.locator(".world-triggers-list > li").first()).toHaveAttribute(
    "id",
    "world-trigger-row-redmist_estate-merchant_warning",
  );
  await expect(previewRow.locator('button[aria-label="Move up"]')).toBeDisabled();

  await treeLeaf.click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Merchant Warning");
  await acceptDialogs(page, { once: true });
  await page.locator("#trigger-delete-redmist_estate-merchant_warning").click();
  await waitForScreen(page);

  await expect(treeLeaf).toHaveCount(0);
  await expect(page.locator(".world-pane-head h2")).toHaveText("Redmist Estate");
});

// [docs/specs/browser_triggers.md] SCENARIO: 2
test("typing a Trigger name auto-fills the key until the author edits it", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:triggers"]').click();
  await page.locator("#trigger-new-open-redmist_estate").click();

  const dialog = page.locator("#edit-dialog");
  const nameInput = dialog.locator('input[name="name"]');
  const keyInput = dialog.locator('input[name="key"]');
  await expect(nameInput).toBeVisible();

  await nameInput.fill("Café Éclair!");
  await expect(keyInput).toHaveValue("cafe_eclair");

  await nameInput.fill("12345");
  await expect(keyInput).toHaveValue("");
  await nameInput.fill("99 Gatekeepers");
  await expect(keyInput).toHaveValue("gatekeepers");

  await nameInput.fill(`${"a".repeat(63)} bbbb`);
  await expect(keyInput).toHaveValue("a".repeat(63));

  await nameInput.fill(`${"a".repeat(65)} c`);
  await expect(keyInput).toHaveValue("a".repeat(64));

  await keyInput.fill("custom_trigger_key");
  await nameInput.fill("Changed Trigger Name");
  await expect(keyInput).toHaveValue("custom_trigger_key");
});

// [docs/specs/browser_triggers.md] SCENARIO: 3
test("manual ready-event buttons appear near input, disable while busy, fire back-to-back, follow room changes, and hide on Normal", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch(
    {
      narration: [
        { text: "You look around the dim dungeon.", hold: true },
        { text: "The bronze bell tolls across the stone." },
        { text: "The heavy dungeon gate creaks open." },
        { text: "You climb the stairs into the estate." },
        { text: "You descend back into the dungeon." },
        { text: "You return up to the estate." },
      ],
      quantifier: [
        { text: '{"characters_present":["alec"],"movement":{"destination":null}}' },
        { text: '{"characters_present":["alec"],"movement":{"destination":null}}' },
        { text: '{"characters_present":["alec"],"movement":{"destination":null}}' },
        { text: '{"characters_present":["alec"],"movement":{"destination":"estate"}}' },
        { text: '{"characters_present":["alec"],"movement":{"destination":"dungeon"}}' },
        { text: '{"characters_present":["alec"],"movement":{"destination":"estate"}}' },
      ],
    },
    { prepareData: seedManualEventsOnDeathFlag },
  );
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const activeId = await gameOf(page);

  // Switch to Manual events in Game settings and check buttons appear immediately on Game tab.
  await setGameEventsMode(page, activeId, "manual");
  const bellBtn = page.locator('#ready-events .ready-event-btn[data-trigger="dungeon_bell"]');
  const gateBtn = page.locator('#ready-events .ready-event-btn[data-trigger="dungeon_gate"]');
  await expect(bellBtn).toBeVisible();
  await expect(bellBtn).toContainText("Dungeon Bell");
  await expect(gateBtn).toBeVisible();
  await expect(gateBtn).toContainText("Dungeon Gate");
  await expect(page.locator("#ready-events .ready-event-btn")).toHaveCount(2);

  // Check placement near input and zero overflow at 1280, 768, and 375 px.
  for (const width of [1280, 768, 375]) {
    await page.setViewportSize({ width, height: 800 });
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(width);
    const geometry = await page.evaluate(() => {
      const bar = document.getElementById("ready-events")!.getBoundingClientRect();
      const input = document.getElementById("command-input")!.getBoundingClientRect();
      const btn = document.querySelector("#ready-events .ready-event-btn")!.getBoundingClientRect();
      return {
        barInsideActionArea: !!document.querySelector("#action-area #ready-events"),
        aboveInput: bar.bottom <= input.bottom,
        btnVisibleHeight: btn.height,
        overflow: document.documentElement.scrollWidth > window.innerWidth,
      };
    });
    expect(geometry.barInsideActionArea).toBe(true);
    expect(geometry.aboveInput).toBe(true);
    expect(geometry.btnVisibleHeight).toBeGreaterThanOrEqual(24);
    expect(geometry.overflow).toBe(false);
  }
  await page.setViewportSize({ width: 1280, height: 800 });

  // While a Job is busy, ready-event buttons are disabled; when idle, enabled again.
  await sendAction(page, "look around");
  await expect.poll(async () => {
    await askNow(page);
    return bellBtn.isDisabled();
  }).toBe(true);
  await expect(gateBtn).toBeDisabled();

  await engine.release("narration");
  await pollUntilReady(page);
  await expect(bellBtn).toBeEnabled();
  await expect(gateBtn).toBeEnabled();

  // Press first ready-event button: fires event Narration with no Input, leaving second button.
  const entriesBeforeEvent1 = await page.locator("#story-log .log-entry[data-id]").count();
  await bellBtn.click();
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBeforeEvent1 + 1);
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toContainText("The bronze bell tolls across the stone.");
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toHaveClass(/narration/);
  await expect(bellBtn).toHaveCount(0);
  await expect(gateBtn).toBeVisible();

  // Press second ready-event button back-to-back: fires second event Narration, leaving no buttons.
  const entriesBeforeEvent2 = await page.locator("#story-log .log-entry[data-id]").count();
  await gateBtn.click();
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBeforeEvent2 + 1);
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toContainText("The heavy dungeon gate creaks open.");
  await expect(page.locator("#ready-events .ready-event-btn")).toHaveCount(0);

  // Move to estate: Estate Wind button appears. Move back to dungeon: it disappears. Move to estate again: returns.
  const estateBtn = page.locator('#ready-events .ready-event-btn[data-trigger="estate_wind"]');
  await sendAction(page, "go up to the estate");
  await pollUntilReady(page);
  await expect(estateBtn).toBeVisible();
  await expect(estateBtn).toContainText("Estate Wind");

  await sendAction(page, "go down to the dungeon");
  await pollUntilReady(page);
  await expect(estateBtn).toHaveCount(0);

  await sendAction(page, "go back to the estate");
  await pollUntilReady(page);
  await expect(estateBtn).toBeVisible();

  // Switching Events to Normal hides the ready-event buttons immediately.
  await setGameEventsMode(page, activeId, "normal");
  await expect(page.locator("#ready-events .ready-event-btn")).toHaveCount(0);
});

// [docs/specs/browser_triggers.md] SCENARIO: 4
test("stale ready-event button press shows a refusal notice and updates the buttons", async ({ page, launch }) => {
  const engine = await launch(
    {
      narration: [{ text: "You wait in the dungeon." }, { text: "A bronze bell tolls at last." }],
      quantifier: [
        { text: '{"characters_present":["alec"],"movement":{"destination":null}}' },
        { text: '{"characters_present":["alec"],"movement":{"destination":null}}' },
      ],
    },
    { prepareData: seedManualEventsOnDeathFlag },
  );
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const activeId = await gameOf(page);
  await setGameEventsMode(page, activeId, "manual");

  const bellBtn = page.locator('#ready-events .ready-event-btn[data-trigger="dungeon_bell"]');
  await expect(bellBtn).toBeVisible();
  const initialVals = await bellBtn.getAttribute("hx-vals");

  // Advance the story via direct API call without refreshing the page so the rendered button is stale.
  const res = await page.request.post(`${engine.url}/action`, {
    headers: { "X-Chronicler-Game": activeId },
    form: { command: "wait" },
  });
  expect(res.ok()).toBe(true);
  await expect.poll(async () => (await page.request.get(`${engine.url}/debug/is_busy?game=${activeId}`)).text()).toBe("false");

  await bellBtn.click();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice")).toContainText("The last Message changed, so the event was not started.");
  await pollUntilReady(page);
  await expect(bellBtn).toBeVisible();
  const refreshedVals = await bellBtn.getAttribute("hx-vals");
  expect(refreshedVals).not.toBe(initialVals);
  expect(JSON.parse(refreshedVals!).message).toBeGreaterThan(JSON.parse(initialVals!).message);

  // Clicking the refreshed button now fires the event Narration.
  await bellBtn.click();
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toContainText("A bronze bell tolls at last.");
  await expect(bellBtn).toHaveCount(0);
});
