import type { Page } from "@playwright/test";
import type { Engine } from "./support/engine";
import { expect, openDashboard, sendAction, test } from "./support/fixtures";
import {
  askNow,
  bumpRevision,
  holdRoutes,
  pollUntilContainText,
  pollUntilReady,
  slowTheTimer,
  waitUntilEngineIdle,
} from "./support/screen";
import { needsRealClicks } from "./support/chromium";

const HOLD_MS = 60_000;

const DEFAULT_GAME_FIELDS: Record<string, string> = {
  world_key: "death_flag",
  persona_key: "leon_blackwood",
  narrator_mode: "novel",
  narrative_perspective: "second",
  narrative_tense: "past",
  system_preset_id: "system_default",
  quantifier_preset_id: "quantifier_default",
  impersonate_preset_id: "impersonate_default",
  options_preset_id: "options_default",
};

async function openAutoplayMenu(page: Page): Promise<void> {
  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#menu-action-autoplay")).toBeVisible();
  await page.locator("#menu-action-autoplay").click();
  await expect(page.locator("#autoplay-form")).toBeVisible();
  await expect(page.locator("#autoplay-btn")).toBeVisible();
}

async function openGamesTab(page: Page): Promise<void> {
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
}

async function storyControlsAllDisabled(page: Page, disabled: boolean): Promise<boolean> {
  return page.evaluate((wantDisabled) => {
    return [".edit-btn", ".delete-btn", '.swipe-btn[aria-label="Retry"]'].every((selector) => {
      const controls = Array.from(document.querySelectorAll<HTMLButtonElement>(`#story-log ${selector}`));
      return controls.length > 0 && controls.every((control) => control.disabled === wantDisabled);
    });
  }, disabled);
}

async function openActiveGameSettings(page: Page): Promise<void> {
  await page.locator('#games-tab .game-item.active [id^="game-settings-open-"]').click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-body .game-settings-form")).toBeVisible();
}

async function installTextCheckPreview(page: Page): Promise<void> {
  await page.route("**/action/check", async (route) => {
    const params = new URLSearchParams(route.request().postData() ?? "");
    const original = params.get("command") ?? "";
    const corrected = original.replace("casle", "castle");
    const html = `<div class="text-check-preview" role="group" aria-label="Text check suggestions" data-shell-form>
  <div class="preview-header"><svg class="icon preview-icon" aria-hidden="true"><use href="#i-spell-check"/></svg><span>Text check suggestions</span></div>
  <p class="preview-note">Suggestions only — nothing changes unless you choose “Send with edits”.</p>
  <div class="preview-original"><label>Original</label><span>${original}</span></div>
  <div class="preview-corrected"><label>Suggested text (edit freely)</label><textarea name="command" class="preview-edit-textarea" id="corrected-textarea">${corrected}</textarea></div>
  <div class="preview-issues"><span class="issue-tag spell">Spelling suggestion</span></div>
  <div class="form-actions">
    <form method="post" hx-post="/action" hx-swap="none" hx-on::before-request="onPreviewBeforeRequest()" hx-on::after-request="onPreviewSendAfterRequest(event)">
      <input type="hidden" name="command" value="${original}" />
      <button type="submit" class="btn-primary btn-original">Send Original</button>
    </form>
    <form method="post" hx-post="/action" hx-swap="none" hx-include="#corrected-textarea" hx-on::before-request="onPreviewBeforeRequest()" hx-on::after-request="onPreviewSendAfterRequest(event)">
      <button type="submit" class="btn-cyan">Send with edits</button>
    </form>
    <button type="button" class="btn-cyan preview-cancel" onclick="closeActionPreview()">Cancel</button>
  </div>
</div>`;
    await route.fulfill({ status: 200, contentType: "text/html", body: html });
  });
}

async function createSecondGame(page: Page, engine: Engine, displayName: string): Promise<void> {
  const res = await page.request.post(`${engine.url}/games`, {
    form: { ...DEFAULT_GAME_FIELDS, display_name: displayName },
  });
  expect(res.ok(), `POST /games failed: ${res.status()} ${await res.text()}`).toBe(true);
}

// Real clicks: the Autoplay Start and Stop, and the Settings button of a Game.
// [docs/specs/browser_autoplay.md] SCENARIO: 1
test("an Autoplay run starts with the default budget, locks story and Game controls, marks the Games list, and ends on Stop", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: [{ text: "The corridor waits." }, { text: "Held impersonate.", delay_ms: HOLD_MS }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await openGamesTab(page);
  await expect(page.locator("#games-tab .run-badge")).toHaveCount(0);
  await page.locator('[data-tab="game"]').click();

  await sendAction(page, "look");
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(3);
  await expect.poll(() => storyControlsAllDisabled(page, false)).toBe(true);

  await openAutoplayMenu(page);
  await expect(page.locator("#autoplay-cycles")).toHaveValue("10");
  await page.locator("#autoplay-btn").click();

  await pollUntilContainText(
    page,
    page.locator("#status-display"),
    "Autoplay: cycle 1/10 Writing an Impersonate Input…",
  );
  await expect.poll(() => storyControlsAllDisabled(page, true)).toBe(true);

  await openGamesTab(page);
  await expect(page.locator("#games-tab .game-item.active .run-badge")).toBeVisible();
  await openActiveGameSettings(page);
  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeDisabled();
  await expect(page.locator("#game-settings-held")).toBeVisible();
  await expect(page.locator("#game-settings-held")).toHaveText(
    "A generation or an Autoplay run holds this Game. Stop it to save.",
  );

  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#stop-btn")).toBeVisible();
  await page.locator("#stop-btn").click();

  await pollUntilReady(page);
  await expect(page.locator("#command-input")).toBeVisible();
  await expect(page.locator("#command-input")).toBeEnabled();
  await expect(page.locator("#submit-btn")).toBeVisible();
  await expect(page.locator("#submit-btn")).toBeEnabled();
  await expect.poll(() => storyControlsAllDisabled(page, false)).toBe(true);

  await openGamesTab(page);
  await expect(page.locator("#games-tab .run-badge")).toHaveCount(0);
  await openActiveGameSettings(page);
  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeEnabled();
  await expect(page.locator("#game-settings-held")).toBeHidden();
});

// [docs/specs/browser_autoplay.md] SCENARIO: 2
test("the status display shows the progress of the run and the action area offers only Stop", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  let mode: "step" | "between" | "real" = "step";
  await page.route("**/screen?*", async (route) => {
    const response = await route.fetch();
    let body = await response.text();
    if (mode !== "real") {
      const label =
        mode === "step" ? "Autoplay: cycle 2/10 Generating narration…" : "Autoplay: cycle 2/10";
      body = body
        .replace(
          /<template data-part="status-display">[\s\S]*?<\/template>/,
          `<template data-part="status-display"><span class="status thinking autoplay" data-status="autoplay">${label}</span></template>`,
        )
        .replace(
          /<template data-part="autoplay-controls">[\s\S]*?<\/template>/,
          `<template data-part="autoplay-controls"><button type="button" id="stop-btn" class="icon-btn stop autoplay-stop" hx-post="/status/reset-busy" hx-swap="none" title="Stop the generation" aria-label="Stop the generation"><svg class="icon" aria-hidden="true"><use href="#i-square"></use></svg> Stop</button></template>`,
        )
        .replace(
          /<template data-part="send-control">[\s\S]*?<\/template>/,
          `<template data-part="send-control"><button type="submit" id="submit-btn" class="icon-btn primary" form="command-form" disabled>Send</button></template>`,
        )
        .replace(
          /<template data-part="more-actions-control">[\s\S]*?<\/template>/,
          `<template data-part="more-actions-control"><button type="button" id="more-actions-btn" class="icon-btn" disabled>More</button></template>`,
        )
        .replace(
          /<template data-part="autoplay-start-control">[\s\S]*?<\/template>/,
          `<template data-part="autoplay-start-control"><button type="submit" id="autoplay-btn" form="autoplay-form" disabled>Start</button></template>`,
        );
    }
    await route.fulfill({ response, body });
  });

  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator("#status-display")).toHaveText("Autoplay: cycle 2/10 Generating narration…");
  await expect(page.locator("#stop-btn")).toBeVisible();
  await expect(page.locator("#more-actions-btn")).toBeHidden();
  await expect(page.locator("#command-input")).toBeHidden();
  await expect(page.locator("#submit-btn")).toBeHidden();
  await expect(page.locator("#autoplay-btn")).toBeHidden();

  mode = "between";
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator("#status-display")).toHaveText("Autoplay: cycle 2/10");
  await expect(page.locator("#stop-btn")).toBeVisible();

  mode = "real";
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#stop-btn")).toBeHidden();
  await expect(page.locator("#more-actions-btn")).toBeVisible();
  await expect(page.locator("#more-actions-btn")).toBeEnabled();
  await expect(page.locator("#command-input")).toBeVisible();
  await expect(page.locator("#command-input")).toBeEnabled();
  await expect(page.locator("#submit-btn")).toBeVisible();
  await expect(page.locator("#submit-btn")).toBeEnabled();
  await openAutoplayMenu(page);
  await expect(page.locator("#autoplay-btn")).toBeVisible();
  await expect(page.locator("#autoplay-btn")).toBeEnabled();
});

// [docs/specs/browser_autoplay.md] SCENARIO: 3
test("a save that the busy Game refuses keeps the editor open with the client's text and shows the busy message", async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: [{ text: "Held.", delay_ms: HOLD_MS }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator("#story-log .log-entry[data-id] .edit-btn").first().click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await page.locator("#edit-textarea").fill("Edited while Autoplay runs");

  const started = await page.request.post(`${engine.url}/autoplay`, { form: { cycles: "1" } });
  expect(started.ok()).toBe(true);
  await pollUntilContainText(page, page.locator("#status-display"), "Autoplay: cycle 1/1");

  await page.locator("[data-editing] .save-btn").click();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    "The Game is busy, so the edit was not saved.",
  );
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await expect(page.locator("#edit-textarea")).toHaveValue("Edited while Autoplay runs");
  await expect(page.locator("#story-log .log-entry[data-editing]")).toHaveCount(1);
  await expect(page.locator("#story-log")).toHaveAttribute("data-editing-entry", "");
  const editSlot = page.locator("#story-log [data-editing] .edit-actions [data-error-slot]");
  await expect(editSlot).toBeHidden();
  await expect(editSlot).toBeEmpty();

  await page.request.post(`${engine.url}/status/reset-busy`);
  await waitUntilEngineIdle(page, engine);
});

// [docs/specs/browser_autoplay.md] SCENARIO: 4
test("a start that the busy Game refuses reports in the notice", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.route(
    "**/autoplay",
    (route) =>
      route.fulfill({
        status: 409,
        contentType: "text/html",
        body: "The Game is busy, so the Autoplay run did not start.\nStill thinking...",
      }),
    { times: 1 },
  );

  await openAutoplayMenu(page);
  await page.locator("#autoplay-btn").click();

  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    "The Game is busy, so the Autoplay run did not start.",
  );
  await page.locator("#notice .error-details-toggle").click();
  await expect(page.locator("#notice .error-detail-popover")).toBeVisible();
  await expect(page.locator("#notice .error-detail-raw")).toHaveText("Still thinking...");
  await expect(page.locator("#command-input")).toBeEnabled();
  await expect(page.locator("#autoplay-btn")).toBeEnabled();
  await expect(page.locator("#action-status")).toHaveText("");
});

// [docs/specs/browser_autoplay.md] SCENARIO: 5
test("an open Game settings dialog enables its Save when the run ends", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Held.", delay_ms: HOLD_MS }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const started = await page.request.post(`${engine.url}/autoplay`, { form: { cycles: "1" } });
  expect(started.ok()).toBe(true);

  await openGamesTab(page);
  await expect(page.locator("#game-row-1")).toHaveAttribute("data-run-held", "");
  await openActiveGameSettings(page);
  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeDisabled();
  await expect(page.locator("#game-settings-held")).toHaveText(
    "A generation or an Autoplay run holds this Game. Stop it to save.",
  );

  await page.locator("#game-settings-name").fill("Typed Before End");
  const stopped = await page.request.post(`${engine.url}/status/reset-busy`);
  expect(stopped.ok()).toBe(true);
  await waitUntilEngineIdle(page, engine);
  await askNow(page);

  await expect(page.locator("#games-tab [data-run-held]")).toHaveCount(0);
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-body .game-settings-form")).toBeVisible();
  await expect(page.locator("#game-settings-name")).toHaveValue("Typed Before End");
  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeEnabled();
  await expect(page.locator("#game-settings-held")).toBeHidden();
});

// [docs/specs/browser_autoplay.md] SCENARIO: 6
test("an open Game settings dialog disables its Save while a Job or a run holds the Game", async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "Plain.", delay_ms: HOLD_MS },
      { text: "Held 1.", delay_ms: HOLD_MS },
      { text: "Held 2.", delay_ms: HOLD_MS },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await createSecondGame(page, engine, "Second Game");
  await askNow(page);

  await openGamesTab(page);
  await expect(page.locator("#games-tab [data-run-held]")).toHaveCount(0);
  await openActiveGameSettings(page);
  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeEnabled();
  await expect(page.locator("#game-settings-held")).toBeHidden();

  await page.locator("#game-settings-name").fill("Typed Before Start");
  const plain = await page.request.post(`${engine.url}/action`, {
    form: { command: "look around" },
    headers: { "X-Chronicler-Game": "1" },
  });
  expect(plain.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeDisabled();
  await expect(page.locator("#game-settings-held")).toHaveText(
    "A generation or an Autoplay run holds this Game. Stop it to save.",
  );
  await expect(page.locator("#games-tab [data-run-held]")).toHaveCount(0);

  const stoppedPlain = await page.request.post(`${engine.url}/status/reset-busy`, {
    headers: { "X-Chronicler-Game": "1" },
  });
  expect(stoppedPlain.ok()).toBe(true);
  await waitUntilEngineIdle(page, engine);
  await askNow(page);

  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeEnabled();
  await expect(page.locator("#game-settings-held")).toBeHidden();

  const started1 = await page.request.post(`${engine.url}/autoplay`, {
    form: { cycles: "1" },
    headers: { "X-Chronicler-Game": "1" },
  });
  expect(started1.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator("#game-row-1")).toHaveAttribute("data-run-held", "");
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-body .game-settings-form")).toBeVisible();
  await expect(page.locator("#game-settings-name")).toHaveValue("Typed Before Start");
  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeDisabled();
  await expect(page.locator("#game-settings-held")).toBeVisible();
  await expect(page.locator("#game-settings-held")).toHaveText(
    "A generation or an Autoplay run holds this Game. Stop it to save.",
  );

  const stopRes = await page.request.post(`${engine.url}/status/reset-busy`, {
    headers: { "X-Chronicler-Game": "1" },
  });
  expect(stopRes.ok()).toBe(true);
  await waitUntilEngineIdle(page, engine);
  const started2 = await page.request.post(`${engine.url}/autoplay`, {
    form: { cycles: "1" },
    headers: { "X-Chronicler-Game": "2" },
  });
  expect(started2.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator("#game-row-2")).toHaveAttribute("data-run-held", "");
  await expect(page.locator("#game-row-1")).not.toHaveAttribute("data-run-held", "");
  await expect(page.locator('#edit-dialog button[type="submit"]')).toBeEnabled();
  await expect(page.locator("#game-settings-held")).toBeHidden();
});

// Real clicks: the claim includes that nothing covers the button.
// [docs/specs/browser_autoplay.md] SCENARIO: 7
test("Autoplay takes clicks while the action area is Checking", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Held.", delay_ms: HOLD_MS }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const heldCheck = holdRoutes(page, "**/action/check");
  await heldCheck.start();
  await sendAction(page, "look around");
  await heldCheck.waitForHeld();
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "checking");

  await openAutoplayMenu(page);
  await expect(page.locator("#autoplay-btn")).toBeEnabled();
  expect(
    await page.evaluate(() => getComputedStyle(document.getElementById("autoplay-btn")!).pointerEvents !== "none"),
  ).toBe(true);

  const autoplayReq = page.waitForRequest("**/autoplay");
  await page.locator("#autoplay-btn").click();
  await autoplayReq;

  heldCheck.setFulfill(200, "");
  await heldCheck.release();
  await pollUntilContainText(page, page.locator("#status-display"), "Autoplay: cycle 1/10");
});

// Real clicks: the claim includes that nothing covers the button.
// [docs/specs/browser_autoplay.md] SCENARIO: 8
test("Autoplay takes clicks while the action area shows a preview", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Held.", delay_ms: HOLD_MS }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await installTextCheckPreview(page);

  await sendAction(page, "look at the casle");
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "preview");
  await expect(page.locator("#action-preview .text-check-preview")).toBeVisible();

  await openAutoplayMenu(page);
  await page.locator("#autoplay-btn").click();

  await pollUntilContainText(page, page.locator("#status-display"), "Autoplay: cycle 1/10");
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "autoplay");
  await expect(page.locator("#action-preview .text-check-preview")).toBeVisible();
});
