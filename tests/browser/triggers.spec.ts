import { writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsLayout } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { openGroup, openWorldEditor, partLink, selectPart } from "./support/worlds";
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

// [docs/specs/browser_triggers.md] SCENARIO: 1
test("making an Event, giving it conditions, moving it and deleting it", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await openGroup(page, "Events and Nudges");

  await page.locator("#world-event-new-open-redmist_estate").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator('input[name="name"]').fill("Merchant Warning");
  await dialog.locator('textarea[name="text"]').fill("A merchant warns you at the gates.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const sheet = page.locator(".frame-sheet");
  await expect(sheet.locator("h2")).toHaveText("Merchant Warning");
  await expect(sheet).toContainText("Comes: At once");
  const link = page.locator('[id^="world-part-trigger-"]', { hasText: "Merchant Warning" });
  await expect(link).toHaveCount(1);

  await sheet.locator("summary", { hasText: "Place condition" }).click();
  const place = sheet.getByLabel("Place", { exact: true });
  await expect(place).toBeVisible();
  await expect(sheet).toContainText("Comes: At once");
  await place.selectOption("front_gates");
  await expect(sheet).toContainText("In Front Gates.");

  await sheet.locator("summary", { hasText: "Meeting condition" }).click();
  await sheet.getByLabel("The player has met").selectOption("gabriella");
  await expect(sheet).toContainText("when the player has met Gabriella before.");

  const before = await page.locator('[id^="world-part-trigger-"]').allInnerTexts();
  await sheet.getByRole("button", { name: "Move up" }).click();
  await expect.poll(() => page.locator('[id^="world-part-trigger-"]').allInnerTexts()).not.toEqual(before);

  await acceptDialogs(page, { once: true });
  await sheet.getByRole("button", { name: "Delete" }).click();
  await waitForScreen(page);
  await expect(link).toHaveCount(0);
  await expect(page.locator("#world-settings-redmist_estate")).toBeVisible();
});

// [docs/specs/browser_triggers.md] SCENARIO: 2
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

  await setGameEventsMode(page, activeId, "manual");
  const bellBtn = page.locator('#ready-events .ready-event-btn[data-trigger="dungeon_bell"]');
  const gateBtn = page.locator('#ready-events .ready-event-btn[data-trigger="dungeon_gate"]');
  await expect(bellBtn).toBeVisible();
  await expect(bellBtn).toContainText("Dungeon Bell");
  await expect(gateBtn).toBeVisible();
  await expect(gateBtn).toContainText("Dungeon Gate");
  await expect(page.locator("#ready-events .ready-event-btn")).toHaveCount(2);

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

  const entriesBeforeEvent1 = await page.locator("#story-log .log-entry[data-id]").count();
  await bellBtn.click();
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBeforeEvent1 + 1);
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toContainText("The bronze bell tolls across the stone.");
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toHaveClass(/narration/);
  await expect(bellBtn).toHaveCount(0);
  await expect(gateBtn).toBeVisible();

  const entriesBeforeEvent2 = await page.locator("#story-log .log-entry[data-id]").count();
  await gateBtn.click();
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBeforeEvent2 + 1);
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toContainText("The heavy dungeon gate creaks open.");
  await expect(page.locator("#ready-events .ready-event-btn")).toHaveCount(0);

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

  await setGameEventsMode(page, activeId, "normal");
  await expect(page.locator("#ready-events .ready-event-btn")).toHaveCount(0);
});

// [docs/specs/browser_triggers.md] SCENARIO: 3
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

  await bellBtn.click();
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]").last()).toContainText("A bronze bell tolls at last.");
  await expect(bellBtn).toHaveCount(0);
});

// [docs/specs/browser_triggers.md] SCENARIO: 4
test("an Event that the person ticks to end its Objective is still ticked after a reload", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await openWorldEditor(page, "the_pk_girl");
  const address = "world/the_pk_girl/edit/trigger/helicopter_leaves";
  await page.evaluate((to) => {
    window.location.hash = to;
  }, address);
  const ends = page.getByRole("checkbox", { name: /^Ends the Objective/ });
  await expect(ends).not.toBeChecked();
  const saved = page.waitForResponse((r) => r.request().method() === "POST" && r.url().endsWith("/events/helicopter_leaves"));
  await ends.check();
  expect((await saved).ok()).toBe(true);
  await expect(page.locator(".frame-note")).toHaveAttribute("data-note", /now ends when this Event happens/);
  await page.reload();
  await expect(ends).toBeChecked();
});
