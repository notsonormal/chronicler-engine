import type { Page } from "@playwright/test";
import { needsRealClicks } from "./support/chromium";
import type { Engine } from "./support/engine";
import { expect, gameOf, openDashboard, test, waitForScreen } from "./support/fixtures";
import { askNow, recordScreenLoads } from "./support/screen";

async function enableRoomChange(page: Page, engine: Engine): Promise<void> {
  const game = await page.evaluate(() => document.documentElement.dataset.game ?? "");
  const form = await page.evaluate(async (id) => {
    const response = await fetch(`/fragment/games/${id}/settings`);
    const doc = new DOMParser().parseFromString(await response.text(), "text/html");
    const element = doc.querySelector("form[data-game-id]");
    if (!(element instanceof HTMLFormElement)) throw new Error("the Game settings form did not open");
    const values: Record<string, string> = {};
    for (const field of Array.from(element.querySelectorAll("input, select, textarea"))) {
      if (
        !(field instanceof HTMLInputElement) &&
        !(field instanceof HTMLSelectElement) &&
        !(field instanceof HTMLTextAreaElement)
      ) {
        continue;
      }
      if (!field.name) continue;
      if (field instanceof HTMLInputElement && field.type === "checkbox") {
        if (field.checked) values[field.name] = field.value;
      } else {
        values[field.name] = field.value;
      }
    }
    values.allow_room_change = "true";
    return values;
  }, game);
  const answer = await page.request.post(`${engine.url}/games/${game}/settings`, { form });
  expect(answer.ok(), `enabling changing the Room failed: ${answer.status()} ${await answer.text()}`).toBe(true);
  await askNow(page);
  await expect(page.locator("#story-log .room-btn")).toBeVisible();
}

// [docs/specs/browser_room.md] SCENARIO: 1
test("the Room dialog previews each Room description and toggles new-Room fields", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await enableRoomChange(page, engine);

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
  await enableRoomChange(page, engine);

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

// [docs/specs/browser_room.md] SCENARIO: 5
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
  await enableRoomChange(tab2, engine);

  await tab2.locator("#story-log .room-btn").click();
  await expect(tab2.locator("#edit-dialog")).toBeVisible();
  await tab2.locator("#room-select").selectOption("estate");
  await tab2.locator('#edit-dialog button[type="submit"]').click();
  await expect(tab2.locator("#edit-dialog")).toBeHidden();
  await expect(tab2.locator("#story-log .location-header")).toHaveText("Blackwood Estate");

  await expect(page.locator("#story-log .location-header")).toHaveText("Estate Dungeon");
});

// Real clicks: opening Debug, the checkbox, Save, and switching tabs with the Room control.
// [docs/specs/browser_room.md] SCENARIO: 3
test("the Debug Game setting switches the last Message between plain Room name and Room button without a page reload", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  const plain = page.locator("#story-log .room-name");
  await expect(plain).toBeVisible();
  await expect(plain.locator(".room-name-label")).toHaveText("Estate Dungeon");
  await expect(plain.locator('svg use[href="#i-map-pin"]')).toHaveCount(1);
  await expect(page.locator("#story-log .room-btn")).toHaveCount(0);
  await expect(page.locator("#story-log")).not.toContainText("Change Room");
  const quiet = await plain.evaluate((element) => {
    const style = getComputedStyle(element);
    return { tag: element.tagName, cursor: style.cursor, role: element.getAttribute("role"), tabIndex: element.getAttribute("tabindex") };
  });
  expect(quiet.tag).toBe("SPAN");
  expect(quiet.cursor).not.toBe("pointer");
  expect(quiet.role).toBeNull();
  expect(quiet.tabIndex).toBeNull();

  await page.evaluate(() => {
    (window as unknown as { roomSettingReloadMarker?: string }).roomSettingReloadMarker = "kept";
  });
  const loads = recordScreenLoads(page);
  const dialog = page.locator("#edit-dialog");
  const debug = dialog.locator("details.game-settings-debug");
  const checkbox = debug.locator('input[name="allow_room_change"]');

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
  await page.locator('.game-item.active [id^="game-settings-open-"]').click();
  await expect(dialog).toBeVisible();
  await expect(page.locator("#edit-dialog-title")).toHaveText("Game settings");
  await expect(debug).toHaveCount(1);
  expect(await debug.evaluate((element: HTMLDetailsElement) => element.open)).toBe(false);
  await expect(debug.locator("summary")).toHaveText("Debug");
  await expect(checkbox).not.toBeChecked();
  await expect(debug.locator("label.checkbox-label")).toContainText("Allow changing the Room");

  await debug.locator("summary").click();
  expect(await debug.evaluate((element: HTMLDetailsElement) => element.open)).toBe(true);
  await checkbox.check();
  const revisionBefore = await page.evaluate(() => document.documentElement.dataset.revision ?? "");
  const saved = page.waitForResponse(
    (response) => response.request().method() === "POST" && response.url().endsWith("/settings"),
  );
  await dialog.locator('button[type="submit"]').click();
  expect((await saved).ok()).toBe(true);
  await expect(dialog).toBeHidden();

  await page.locator('[data-tab="game"]').click();
  const button = page.locator("#story-log .room-btn");
  await expect(button).toBeVisible();
  await expect(button.locator(".room-btn-label")).toHaveText("Estate Dungeon");
  await expect(button).toHaveAttribute("title", "Change Room: Estate Dungeon");
  await expect(page.locator("#story-log .room-name")).toHaveCount(0);
  await expect
    .poll(() => loads.some((load) => load.asked.includes("story-log") && load.written.includes("story-log")))
    .toBe(true);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision ?? "")).not.toBe(revisionBefore);
  expect(await page.evaluate(() => (window as unknown as { roomSettingReloadMarker?: string }).roomSettingReloadMarker)).toBe("kept");

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
  await page.locator('.game-item.active [id^="game-settings-open-"]').click();
  await expect(dialog).toBeVisible();
  expect(await debug.evaluate((element: HTMLDetailsElement) => element.open)).toBe(false);
  await expect(checkbox).toBeChecked();
  await debug.locator("summary").click();
  await checkbox.uncheck();
  const savedOff = page.waitForResponse(
    (response) => response.request().method() === "POST" && response.url().endsWith("/settings"),
  );
  await dialog.locator('button[type="submit"]').click();
  expect((await savedOff).ok()).toBe(true);
  await expect(dialog).toBeHidden();

  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#story-log .room-name .room-name-label")).toHaveText("Estate Dungeon");
  await expect(page.locator("#story-log .room-btn")).toHaveCount(0);
  await expect(page.locator("#story-log")).not.toContainText("Change Room");
  expect(await page.evaluate(() => (window as unknown as { roomSettingReloadMarker?: string }).roomSettingReloadMarker)).toBe("kept");
});

// [docs/specs/browser_room.md] SCENARIO: 4
test("the Game settings dialog keeps a focused control and the opened Debug section clear of Save and Cancel", needsRealClicks, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  const dialog = page.locator("#edit-dialog");
  const debug = dialog.locator("details.game-settings-debug");
  const summary = debug.locator("summary");
  const checkbox = debug.locator('input[name="allow_room_change"]');
  const clear = async (where: string, control: "summary" | "checkbox") => {
    const look = await page.evaluate((which) => {
      const dialog = document.getElementById("edit-dialog")!;
      const actions = dialog.querySelector(".form-actions")!;
      const target =
        which === "summary"
          ? dialog.querySelector("details.game-settings-debug summary")!
          : document.getElementById("game-settings-allow-room-change")!;
      const d = dialog.getBoundingClientRect();
      const a = actions.getBoundingClientRect();
      const c = target.getBoundingClientRect();
      return {
        top: c.top,
        bottom: c.bottom,
        dialogTop: d.top,
        dialogBottom: d.bottom,
        actionsTop: a.top,
      };
    }, control);
    expect(look.top, `${control} top at ${where}`).toBeGreaterThanOrEqual(look.dialogTop - 0.5);
    expect(look.bottom, `${control} bottom at ${where}`).toBeLessThanOrEqual(look.actionsTop + 0.5);
    expect(look.bottom, `${control} bottom in dialog at ${where}`).toBeLessThanOrEqual(look.dialogBottom + 0.5);
  };

  for (const viewport of [{ width: 1280, height: 800 }, { width: 375, height: 812 }]) {
    await page.setViewportSize(viewport);
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(viewport.width);
    if (!(await page.locator("#games-tab").isVisible())) {
      await page.locator('[data-tab="games"]').click();
      await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
    }
    await page.locator('.game-item.active [id^="game-settings-open-"]').click();
    await expect(dialog).toBeVisible();
    await page.locator("#game-settings-name").focus();

    for (let i = 0; i < 20; i += 1) {
      await page.keyboard.press("Tab");
      if (await page.evaluate(() => !!document.activeElement?.closest("details.game-settings-debug"))) break;
    }
    await expect(summary).toBeFocused();
    await clear(`Tab to Debug at ${viewport.width}x${viewport.height}`, "summary");

    const spot = (await summary.boundingBox())!;
    await page.mouse.click(spot.x + spot.width / 2, spot.y + spot.height / 2);
    await expect(debug).toHaveAttribute("open", "");
    await clear(`Debug clicked at ${viewport.width}x${viewport.height}`, "checkbox");

    await summary.focus();
    await page.keyboard.press("Tab");
    await expect(checkbox).toBeFocused();
    await clear(`Tab to checkbox at ${viewport.width}x${viewport.height}`, "checkbox");

    await dialog.locator("[data-close-dialog]").click();
    await expect(dialog).toBeHidden();
  }
});
