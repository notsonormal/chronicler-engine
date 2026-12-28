import type { Page, Route } from "@playwright/test";
import { acceptDialogs } from "./support/dialogs";
import type { Engine } from "./support/engine";
import { expect, gameOf, openDashboard, sendAction, submitCommand, test, waitForScreen } from "./support/fixtures";
import {
  askNow,
  bumpRevision,
  holdRoutes,
  holdScreenLoads,
  pollUntilContainText,
  pollUntilCount,
  pollUntilNonEmptyText,
  pollUntilReady,
  pollUntilVisible,
  slowTheTimer,
  waitForSendsDone,
  keepTheTimer,
} from "./support/screen";
import { needsRealClicks, needsScrollBeforeClick } from "./support/chromium";

const HOLD_MS = 60_000;
const FAILED_NARRATION = { status: 500, body: "narration failed" };
const CONTINUE_TOOLTIP = "Continue — the narrator writes what happens next (Enter)";

// [docs/specs/browser_dashboard.md] SCENARIO: 2
test("stop replaces send during generation and send returns after confirming a preview", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The door creaks open.", hold: true }] });
  await openDashboard(page, engine);
  await installTextCheckPreview(page);
  await page.evaluate(() => {
    (window as unknown as { __formBefore: Element | null }).__formBefore = document.getElementById("command-form");
  });

  await submitInterceptedCommand(page, "look at the casle");
  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await page.locator(".text-check-preview .btn-original").click();
  await expect(page.locator(".text-check-preview")).toBeHidden();

  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#send-control #submit-btn")).toHaveCount(0);
  const moreBtn = page.locator("#more-actions-btn");
  await expect(moreBtn).toBeDisabled();
  await expect(moreBtn).toHaveAttribute("title", /unavailable while the narrator is writing/);
  const sameForm = await page.evaluate(
    () => document.getElementById("command-form") === (window as unknown as { __formBefore: Element | null }).__formBefore,
  );
  expect(sameForm).toBe(true);

  await engine.release("narration");
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 2, { timeout: 10_000 });
  await expect(page.locator("#status-display")).toHaveText("Ready", { timeout: 10_000 });
  const submitBtn = page.locator("#send-control #submit-btn");
  await expect(submitBtn).toBeEnabled();
  await expect(submitBtn).toHaveAttribute("title", CONTINUE_TOOLTIP);
  await expect(moreBtn).toBeEnabled();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 3
test("a status error after confirming a preview shows in the status display", needsScrollBeforeClick, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Done." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await installTextCheckPreview(page);

  await submitInterceptedCommand(page, "look at the casle");

  await page.route("**/screen?*", async (route) => {
    const response = await route.fetch();
    const body = (await response.text()).replace(
      /<template data-part="status-display">[\s\S]*?<\/template>/,
      `<template data-part="status-display">${statusErrorHtml("The engine failed with an internal error.", "narration failed")}</template>`,
    );
    await route.fulfill({ response, body });
  });

  await page.locator(".text-check-preview .btn-original").click();

  const status = page.locator("#status-display");
  await expect(status.locator(".error-disclosure-text")).toHaveText("The engine failed with an internal error.");
  await expect(page.locator("#command-form")).toBeAttached();
  await expect(status.locator(".error-detail-popover")).toBeHidden();
  await expect(page.locator("#failure-banner")).toBeHidden();

  await status.locator(".error-details-toggle").click();
  await expect(status.locator(".error-detail-popover")).toBeVisible();
  await expect(status.locator(".error-detail-raw")).toHaveText("narration failed");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 4
test("confirming a preview leaves the command form usable and ready", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "You receive the letter." }, { text: "The room is quiet." }],
  });
  await openDashboard(page, engine);
  await installTextCheckPreview(page, { times: 1, corrected: "i receive a letter" });

  await submitInterceptedCommand(page, "i recieve a letter");
  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await page.locator(".text-check-preview .btn-original").click();
  await expect(page.locator(".text-check-preview")).toBeHidden();
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 2);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await expect(page.locator("#command-form")).toBeAttached();
  await expect(page.locator("#command-input")).toBeEnabled();

  await sendAction(page, "look around");
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 4);
  await expect(page.locator("#status-display")).toHaveText("Ready");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 5
test("the send preview opens beside the status display", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Done.", delay_ms: HOLD_MS }] });
  await openDashboard(page, engine);
  await sendAction(page, "wait");
  await expect(page.locator("#status-display")).toContainText("Generating narration…");

  await installTextCheckPreview(page);
  await submitInterceptedCommand(page, "look at the casle");

  await expect(page.locator(".text-check-preview")).toBeVisible();
  await expect(page.locator("#corrected-textarea")).toBeFocused();
  await expect(page.locator("#status-display")).toBeAttached();
  await expect(page.locator("#status-display")).toContainText("Generating narration…");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 6
test("focus moves into the preview and back to the command input", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await installTextCheckPreview(page);

  await submitInterceptedCommand(page, "look at the casle");
  await expect(page.locator("#corrected-textarea")).toBeFocused();

  await page.locator(".text-check-preview .preview-cancel").click();
  await expect(page.locator(".text-check-preview")).toBeHidden();
  await expect(page.locator("#command-input")).toBeFocused();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 7
test("the tab bar exposes a tablist and its panels", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await expect(page.locator(".tab-bar")).toHaveAttribute("role", "tablist");
  const tabsOk = await page.evaluate(() =>
    Array.from(document.querySelectorAll(".tab-bar .tab")).every((tab) => {
      const panel = document.getElementById(tab.getAttribute("aria-controls") ?? "");
      return (
        tab.getAttribute("role") === "tab" &&
        !!panel &&
        panel.getAttribute("role") === "tabpanel" &&
        panel.getAttribute("aria-labelledby") === tab.id
      );
    }),
  );
  expect(tabsOk).toBe(true);
  await expect(page.locator('.tab[data-tab="game"]')).toHaveAttribute("aria-selected", "true");

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator('.tab[data-tab="settings"]')).toHaveAttribute("aria-selected", "true");
  await expect(page.locator('.tab[data-tab="game"]')).toHaveAttribute("aria-selected", "false");
  await expect(page.locator("#settings-tab")).toBeVisible();
  await expect(page.locator("#game-tab")).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 8
test("a failed screen load leaves the parts unchanged and shows the screen error", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const logBefore = await page.locator("#story-log").innerHTML();

  await page.route("**/screen?*", (route) => route.fulfill({ status: 500, body: "read failed" }), { times: 1 });
  await bumpRevision(page, engine);
  await askNow(page);

  const notice = page.locator("#notice");
  await expect(notice).toBeVisible();
  await expect(notice.locator(".error-disclosure-text")).toContainText("GET /screen answered 500");
  await expect(notice.locator(".error-detail-raw")).toContainText("read failed");
  await expect(page.locator("#failure-banner")).toBeHidden();
  expect(await page.locator("#story-log").innerHTML()).toBe(logBefore);

  await askNow(page);
  await expect(notice).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 10
test("a degraded role raises a status banner with its Details disclosure", async ({ page, launch }) => {
  const qFail = { status: 500, body: "quantifier timed out" };
  const engine = await launch({ quantifier: [qFail, qFail] });
  await openDashboard(page, engine);
  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();

  await sendAction(page, "look around");
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 2);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  const banner = page.locator("#failure-banner");
  await expect(banner).toBeVisible();
  await expect(banner).toHaveAttribute("role", "status");
  await expect(banner).toContainText("Quantifier failed");
  await expect(banner).toContainText("(engine-wide role health)");

  await page.locator("#failure-banner-degraded .error-details-toggle").click();
  const popover = page.locator("#failure-banner-popover");
  await expect(popover).toBeVisible();
  await expect(popover).toContainText("Narrator");
  await expect(popover).toContainText("Quantifier");
  await expect(popover).toContainText("Mock mock-1");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 11
test("status-display changes are announced to assistive technology", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Slow.", delay_ms: HOLD_MS }, FAILED_NARRATION, { text: "Recovered." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await expect(page.getByRole("status").and(page.locator("#status-announcer"))).toHaveCount(1);
  await expect(page.getByRole("alert").and(page.locator("#status-error-announcer"))).toHaveCount(1);
  await expect(page.locator("#status-announcer")).toHaveText("");

  await watchLiveRegion(page, "status-announcer");
  await watchLiveRegion(page, "status-error-announcer");

  await sendAction(page, "step 1");
  await expect(page.locator("#status-announcer")).toContainText("Generating narration…");
  expect(await liveRegionChanges(page, "status-announcer")).toBe(1);

  await bumpRevision(page, engine);
  await askNow(page);
  expect(await liveRegionChanges(page, "status-announcer")).toBe(1);

  await page.locator("#stop-btn").click();
  await expect(page.locator("#status-announcer")).toHaveText("Ready");

  await sendAction(page, "step 2");
  await pollUntilNonEmptyText(page, page.locator("#status-error-announcer"));
  await waitForSendsDone(page);
  const errText = ((await page.locator("#status-error-announcer").textContent()) ?? "").trim();
  expect(errText).toBe("The language model could not be reached.");
  expect(errText).not.toContain("narration failed");

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await sendAction(page, "step 3");
  await pollUntilCount(page, page.locator("#story-log .log-entry[data-id]"), entriesBefore + 2);
  await expect
    .poll(async () => {
      await askNow(page);
      return page.locator("#status-announcer").textContent();
    })
    .toBe("Ready");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 12
test("a new narration and a changed option set are announced once", async ({ page, launch }) => {
  const engine = await launch({
    options: [
      { text: "<Suggestion>Open the gate</Suggestion><Suggestion>Check the lock</Suggestion>" },
      { text: "<Suggestion>Search the cellar</Suggestion><Suggestion>Climb the stairs</Suggestion>" },
    ],
    narration: [{ text: "A new dawn breaks over the courtyard." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await expect(page.getByRole("status").and(page.locator("#narration-announcer"))).toHaveCount(1);
  await expect(page.getByRole("status").and(page.locator("#options-announcer"))).toHaveCount(1);
  await expect(page.locator("#narration-announcer")).toHaveText("");
  await expect(page.locator("#options-announcer")).toHaveText("");

  // Load an initial option set before watching changes for the transition assertions.
  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  await watchLiveRegion(page, "narration-announcer");
  await watchLiveRegion(page, "options-announcer");

  const openingText = ((await page.locator("#story-log .log-entry.narration[data-id] .text").first().textContent()) ?? "").trim();
  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await sendAction(page, "look");
  await pollUntilCount(page, page.locator("#story-log .log-entry[data-id]"), entriesBefore + 2);
  await pollUntilContainText(page, page.locator("#narration-announcer"), "A new dawn breaks over the courtyard.");
  await pollUntilReady(page);
  if (openingText) {
    expect(await page.locator("#narration-announcer").textContent()).not.toContain(openingText);
  }
  expect(await liveRegionChanges(page, "narration-announcer")).toBe(1);

  await sendAction(page, "/options");
  await pollUntilContainText(page, page.locator("#options-announcer"), "Search the cellar");
  await pollUntilReady(page);
  expect(await liveRegionChanges(page, "options-announcer")).toBe(1);

  await bumpRevision(page, engine);
  await askNow(page);
  await bumpRevision(page, engine);
  await askNow(page);
  expect(await liveRegionChanges(page, "narration-announcer")).toBe(1);
  expect(await liveRegionChanges(page, "options-announcer")).toBe(1);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 13
test("the status display's open Details disclosure survives a load", async ({ page, launch }) => {
  const engine = await launch({ narration: [FAILED_NARRATION] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "wait");
  const toggle = page.locator("#status-display .error-details-toggle");
  await pollUntilVisible(page, toggle);
  await toggle.click();

  const popover = page.locator("#status-error-popover");
  await expect(popover).toBeVisible();
  await expect(toggle).toBeFocused();
  await page.evaluate(() => {
    (window as unknown as { __statusToggleBefore: Element | null }).__statusToggleBefore = document.querySelector(
      "#status-display .error-details-toggle",
    );
  });

  await bumpRevision(page, engine);
  await askNow(page);

  await expect(popover).toBeVisible();
  await expect(toggle).toBeFocused();
  const sameToggle = await page.evaluate(
    () =>
      document.querySelector("#status-display .error-details-toggle") ===
      (window as unknown as { __statusToggleBefore: Element | null }).__statusToggleBefore,
  );
  expect(sameToggle).toBe(true);

  await page.keyboard.press("Escape");
  await expect(popover).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 13
test("an open Details box survives a scroll that leaves its button in place, and closes when its button moves", async ({ page, launch }) => {
  const engine = await launch({ narration: [FAILED_NARRATION] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await sendAction(page, "wait");
  const toggle = page.locator("#status-display .error-details-toggle");
  await pollUntilVisible(page, toggle);
  await toggle.click();
  const popover = page.locator("#status-error-popover");
  await expect(popover).toBeVisible();

  // A dispatched event reaches the listeners at once, so nothing has to be waited for.
  const hiddenAfterScrollOf = (selector: string) =>
    page.evaluate((scrolled) => {
      document.querySelector(scrolled)!.dispatchEvent(new Event("scroll"));
      return document.querySelector<HTMLElement>("#status-error-popover")!.hidden;
    }, selector);
  expect(await hiddenAfterScrollOf("#story-log")).toBe(false);
  expect(await hiddenAfterScrollOf("#status-error-popover")).toBe(false);
  expect(await hiddenAfterScrollOf("#main-content")).toBe(true);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 14
test("a screen load that leaves generating restores send", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }, { text: "Arrived." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game = await gameOf(page);

  const started = await page.request.post(engine.url + "/action", {
    form: { command: "wait" },
    headers: { "X-Chronicler-Game": game },
  });
  expect(started.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator("#status-display")).toContainText("Generating narration…");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#send-control #submit-btn")).toHaveCount(0);
  await expect(page.locator("#more-actions-btn")).toBeDisabled();

  const stopped = await page.request.post(engine.url + "/status/reset-busy", {
    headers: { "X-Chronicler-Game": game },
  });
  expect(stopped.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#send-control #submit-btn")).toBeEnabled();
  await expect(page.locator("#more-actions-btn")).toBeEnabled();

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  const input = page.locator('#command-form input[name="command"]');
  await input.fill("look around");
  await input.focus();
  await input.press("Enter");
  await pollUntilReady(page);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 2);
  await expect(page.locator("#story-log")).toContainText("Arrived.");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 15
test("a failed panel load reports in the screen error", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const failedParts = new Set(["worlds", "games", "settings", "prompt-presets"]);
  await page.route("**/screen?*", async (route) => {
    const parts = (new URL(route.request().url()).searchParams.get("parts") ?? "").split(",");
    if (parts.some((p) => failedParts.has(p))) {
      await route.fulfill({ status: 500, body: "panel load failed" });
      return;
    }
    await route.continue();
  });

  for (const [tab, selector] of [
    ["worlds", ".worlds-panel"],
    ["games", ".games-panel"],
    ["settings", ".settings-panel"],
    ["prompt-presets", ".prompt-presets-panel"],
  ] as const) {
    await page.locator(`[data-tab="${tab}"]`).click();
    const notice = page.locator("#notice");
    await expect(notice).toBeVisible();
    await expect(notice.locator(".error-disclosure-text")).toContainText("GET /screen answered 500");
    await expect(notice.locator(".error-disclosure-text")).not.toContainText("panel load failed");
    await expect(notice.locator(".error-detail-raw")).toContainText("panel load failed");
    const childCount = await page.locator(selector).evaluate((el) => el.childNodes.length);
    expect(childCount).toBe(0);
  }
  await expect(page.locator("#failure-banner")).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 16
test("an invalid or failed row button keeps its row untouched and reports in the notice", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await acceptDialogs(page);

  await page.route(
    "**/worlds/redmist_estate/delete",
    (route) => route.fulfill({ status: 400, body: 'The World "Redmist Estate" was not deleted: World still has games.' }),
    { times: 1 },
  );

  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-redmist_estate")).toBeVisible();
  await page.locator('[data-worlds-sel="world:redmist_estate"]').click();
  const worldDel = page.locator("#world-delete-redmist_estate");
  await expect(worldDel).toBeVisible();
  await page.evaluate(() => {
    (window as unknown as { __rowBefore: Element | null }).__rowBefore = document.getElementById("world-redmist_estate");
  });
  await worldDel.focus();
  await worldDel.click();

  const notice = page.locator("#notice");
  await expect(notice.locator(".error-disclosure-text")).toHaveText(
    'The World "Redmist Estate" was not deleted: World still has games.',
  );
  await expect(notice.locator(".error-details-toggle")).toHaveCount(0);
  expect(
    await page.evaluate(
      () => document.getElementById("world-redmist_estate") === (window as unknown as { __rowBefore: Element | null }).__rowBefore,
    ),
  ).toBe(true);
  await expect(page.locator("#world-redmist_estate [data-error-slot]")).toHaveCount(0);
  await expect(worldDel).toBeFocused();

  await page.route(
    "**/worlds/redmist_estate/delete",
    (route) => route.fulfill({ status: 500, body: 'The World "Redmist Estate" was not deleted.\nStub world delete failure' }),
    { times: 1 },
  );
  await worldDel.focus();
  await worldDel.click();
  await expect(notice.locator(".error-disclosure-text")).toHaveText('The World "Redmist Estate" was not deleted.');
  await expect(notice.locator(".error-detail-raw")).toHaveText("Stub world delete failure");
  expect(
    await page.evaluate(
      () => document.getElementById("world-redmist_estate") === (window as unknown as { __rowBefore: Element | null }).__rowBefore,
    ),
  ).toBe(true);
  await expect(page.locator("#world-redmist_estate [data-error-slot]")).toHaveCount(0);
  await expect(worldDel).toBeFocused();

  await page.route(
    "**/reset",
    (route) => route.fulfill({ status: 500, body: "The Game was not reset.\nStub reset failure" }),
    { times: 1 },
  );
  await page.locator('[data-tab="games"]').click();
  const gameReset = page.locator(".game-item.active .btn-reset-small");
  await expect(gameReset).toBeVisible();
  await page.evaluate(() => {
    (window as unknown as { __gameRowBefore: Element | null }).__gameRowBefore = document.querySelector(".game-item.active");
  });
  await gameReset.focus();
  await gameReset.click();
  await expect(notice.locator(".error-disclosure-text")).toHaveText("The Game was not reset.");
  await expect(notice.locator(".error-detail-raw")).toHaveText("Stub reset failure");
  expect(
    await page.evaluate(
      () => document.querySelector(".game-item.active") === (window as unknown as { __gameRowBefore: Element | null }).__gameRowBefore,
    ),
  ).toBe(true);
  await expect(gameReset).toBeFocused();
  await expect(page.locator("#failure-banner")).toBeHidden();
});

// Real clicks: the two send buttons of the text check preview.
// [docs/specs/browser_dashboard.md] SCENARIO: 17
test("a confirmed preview consumes the command text", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await installTextCheckPreview(page);

  await submitInterceptedCommand(page, "look at the casle");
  await expect(page.locator("#command-input")).toHaveValue("look at the casle");

  let entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await page.locator(".text-check-preview form .btn-cyan").click();
  await expect(page.locator(".text-check-preview")).toBeHidden();
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 2);
  await expect(page.locator("#command-input")).toHaveValue("");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await submitInterceptedCommand(page, "look at the casle");
  entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await page.locator(".text-check-preview .btn-original").click();
  await expect(page.locator(".text-check-preview")).toBeHidden();
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 2);
  await expect(page.locator("#command-input")).toHaveValue("");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await submitInterceptedCommand(page, "look at the casle");
  await page.locator(".text-check-preview .preview-cancel").click();
  await expect(page.locator(".text-check-preview")).toBeHidden();
  await expect(page.locator("#command-input")).toHaveValue("look at the casle");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 18
test("the engine's recovery clears the banner", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const abortRoute = (route: Route) => route.abort("failed");
  await page.route("**/action/check", abortRoute);
  await page.route("**/changes*", abortRoute);

  await sendAction(page, "look around");
  const banner = page.locator("#failure-banner");
  await expect(banner).toBeVisible();
  await expect(page.locator("#failure-banner-unreachable")).toContainText("The engine is unreachable");

  await page.unroute("**/changes*", abortRoute);
  await page.unroute("**/action/check", abortRoute);
  await askNow(page);

  await expect(banner).toBeHidden();
  await expect(page.locator("#command-input")).toHaveValue("look around");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 19
test("the active tab survives a reload", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator('.tab[data-tab="worlds"]')).toHaveAttribute("aria-selected", "true");

  await page.reload();
  await waitForScreen(page);

  await expect(page.locator('.tab[data-tab="worlds"]')).toHaveAttribute("aria-selected", "true");
  await expect(page.locator("#worlds-tab")).toHaveClass(/active/);
  await expect(page.locator("#game-tab")).not.toHaveClass(/active/);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 20
test("a confirm that gets no answer, fails, or is refused keeps the preview open", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await installTextCheckPreview(page);

  await submitInterceptedCommand(page, "look at the casle");

  const abortRoute = (route: Route) => route.abort("failed");
  await page.route("**/action", abortRoute);
  await page.route("**/changes*", abortRoute);
  await page.locator(".text-check-preview form .btn-cyan").click();

  await expect(page.locator("#failure-banner")).toBeVisible();
  await expect(page.locator("#corrected-textarea")).toHaveValue("look at the castle");
  await expect(page.locator("#command-input")).toHaveValue("look at the casle");

  await page.unroute("**/changes*", abortRoute);
  await page.unroute("**/action", abortRoute);
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();

  for (const [status, body, expectedLine] of [
    [500, "The Action was not sent.\nDisk full.", "The Action was not sent."],
    [409, "The Game is busy, so the Action was not sent.\nStill thinking...", "The Game is busy, so the Action was not sent."],
  ] as const) {
    await page.route("**/action", (route) => route.fulfill({ status, body }), { times: 1 });
    await page.locator(".text-check-preview form .btn-cyan").click();
    await expect(page.locator("#notice .error-disclosure-text")).toHaveText(expectedLine);
    await expect(page.locator("#corrected-textarea")).toHaveValue("look at the castle");
    await expect(page.locator("#command-input")).toHaveValue("look at the casle");
  }
});

// [docs/specs/browser_dashboard.md] SCENARIO: 22
test("the action area shows its own state until the status display shows the send", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Done.", delay_ms: HOLD_MS }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const failScreen = (route: Route) => route.fulfill({ status: 500, body: "read failed" });
  await page.route("**/screen?*", failScreen);
  await sendAction(page, "look around");

  await expect(page.locator("#action-status")).toHaveText("Thinking...");
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "generating");
  const takesClicks = await page.evaluate(
    () => getComputedStyle(document.getElementById("submit-btn")!).pointerEvents !== "none",
  );
  expect(takesClicks).toBe(false);

  await page.unroute("**/screen?*", failScreen);
  await askNow(page);

  await expect(page.locator("#action-status")).toHaveText("");
  await expect(page.locator("#status-display")).toContainText("Generating narration…");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#more-actions-btn")).toBeDisabled();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 23
test("a swap into the dialog body opens the modal dialog", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator(".connection-add button")).toBeVisible();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");

  await page.evaluate(() => {
    const landings: string[] = [];
    (window as unknown as { __focusLandings: string[] }).__focusLandings = landings;
    document.addEventListener("focusin", (evt) => {
      const el = evt.target as HTMLElement;
      landings.push(el.id || el.getAttribute("hx-get") || el.getAttribute("hx-post") || el.tagName.toLowerCase());
    });
  });

  await page.locator(".connection-add button").focus();
  await page.locator(".connection-add button").click();

  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(page.locator("#conn_name")).toBeFocused();
  const landings = await page.evaluate(() => (window as unknown as { __focusLandings: string[] }).__focusLandings);
  expect(landings).toEqual(["connection-add-open", "conn_name"]);

  const dialogTitle = await page.evaluate(() => {
    const dialog = document.getElementById("edit-dialog")!;
    const heading = document.getElementById(dialog.getAttribute("aria-labelledby") ?? "");
    return heading ? heading.textContent?.trim() ?? "" : "";
  });
  expect(dialogTitle).toBe("Add Connection");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 24
test("cancel and escape close the dialog and return focus to the opener", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await page.locator('[data-tab="settings"]').click();
  const editBtn = page.locator('#connection-mock button[hx-get$="/edit"]');
  const addBtn = page.locator(".connection-add button");
  await expect(editBtn).toBeVisible();

  await editBtn.focus();
  await editBtn.click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await page.keyboard.press("Escape");
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);
  await expect(editBtn).toBeFocused();

  let newFormRequests = 0;
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/fragment/connections/new") newFormRequests += 1;
  });
  await addBtn.focus();
  await addBtn.click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await page.mouse.click(2, 2);
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");

  await page.locator("#edit-dialog [data-close-dialog]").first().click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);
  await expect(addBtn).toBeFocused();
  expect(newFormRequests).toBe(1);

  await page.evaluate(() => {
    (document.activeElement as HTMLElement | null)?.blur();
    (document.querySelector('#connection-mock button[hx-get$="/edit"]') as HTMLElement).click();
  });
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await page.locator("#edit-dialog [data-close-dialog]").first().click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(editBtn).toBeFocused();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 25
test("a save that the engine accepts closes the dialog", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await page.locator('[data-tab="settings"]').click();
  await page.locator(".connection-add button").click();
  await expect(page.locator("#conn_name")).toBeVisible();

  await page.locator("#conn_name").fill("Second Connection");
  await page.locator("#conn_model").fill("openai/gpt-4o-mini");
  await page.locator("#edit-dialog form").evaluate((f: HTMLFormElement) => f.requestSubmit());

  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);
});

// Real clicks: the Test button of a Connection.
// [docs/specs/browser_dashboard.md] SCENARIO: 26
test("an answer that comes from outside never replaces the form of the open dialog", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await page.locator('[data-tab="settings"]').click();
  const testBtn = page.locator('#connection-mock button[hx-post$="/test"]');
  await expect(testBtn).toBeVisible();

  const held = holdRoutes(page, "**/connections/*/test", { times: 1 });
  await held.start();
  await testBtn.click();
  await held.waitForHeld();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");

  await page.locator(".connection-add button").click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await page.locator("#conn_name").fill("Typed while the test ran");

  held.setFulfill(200, '<div class="connection-test-dialog"><div class="connection-test-result success">OK</div></div>');
  await held.release();

  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(page.locator("#conn_name")).toHaveValue("Typed while the test ran");
  await expect(page.locator("#edit-dialog .connection-test-result")).toHaveCount(0);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 27
test("escape closes an open error detail before it closes the dialog", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await page.locator('[data-tab="settings"]').click();
  await page.locator(".connection-add button").click();
  await expect(page.locator("#conn_name")).toBeVisible();

  await page.locator("#conn_name").fill("Typed before the failure");
  await page.locator("#conn_model").fill("");
  await page.locator("#edit-dialog .form-actions button:has-text('Test')").click();

  const toggle = page.locator("#edit-dialog .connection-test-slot .error-details-toggle");
  await expect(toggle).toBeVisible();
  await toggle.evaluate((el) => {
    el.scrollIntoView({ block: "center" });
    return new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  });
  await toggle.click();
  const popover = page.locator("#edit-dialog .connection-test-slot .error-detail-popover");
  await expect(popover).toBeVisible();

  await page.keyboard.press("Escape");
  await expect(popover).toBeHidden();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(page.locator("#conn_name")).toHaveValue("Typed before the failure");

  await page.keyboard.press("Escape");
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 28
test("closing the dialog focuses the opener by its id", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const created = await page.request.post(`${engine.url}/prompt-presets`, {
    form: { preset_type: "system", name: "Custom Ref", role: "Write." },
  });
  expect(created.status()).toBe(200);

  await page.locator('[data-tab="prompt-presets"]').click();
  const card = page.locator(".preset-card", { hasText: "Custom Ref" });
  await expect(card).toBeVisible();
  const cardId = await card.getAttribute("id");
  const presetId = cardId!.replace(/^preset-card-/, "");

  const opener = page.locator(`#preset-edit-open-${presetId}`);
  await expect(opener).toBeVisible();
  await expect(card.locator('button[hx-post*="/mode-default"]')).toHaveCount(2);
  await opener.focus();
  await opener.click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");

  const madeDefault = await page.request.post(
    `${engine.url}/prompt-presets/${presetId}/mode-default?mode=novel`,
  );
  expect(madeDefault.status()).toBe(200);
  await askNow(page);
  await expect(card.locator('button[hx-post*="/mode-default"]')).toHaveCount(1);

  await page.locator("#edit-dialog [data-close-dialog]").first().click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(opener).toBeFocused();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 29
test("each request carries the Game that the page shows", async ({ page, launch }) => {
  const engine = await launch();
  // This test counts requests.
  await keepTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);
  expect(id).not.toBe("");

  const headers: Record<string, string[]> = {};
  page.on("request", (req) => {
    const path = new URL(req.url()).pathname;
    if (path === "/action/check" || path === "/history/delete") {
      headers[path] = headers[path] ?? [];
      headers[path].push(req.headers()["x-chronicler-game"] ?? "");
    }
  });

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await sendAction(page, "look around");
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore + 2);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  expect(headers["/action/check"]).toEqual([id]);

  await acceptDialogs(page);
  await page.locator("#story-log .log-entry[data-id] .delete-btn").last().click();
  await expect.poll(() => (headers["/history/delete"] ?? []).length).toBe(1);
  expect(headers["/history/delete"]).toEqual([id]);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 30
test("the page names a Game only when the screen shows it", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const firstGame = await gameOf(page);

  await createSecondGame(page, engine);
  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  const askPromise = askNow(page);
  await held.waitForHeld();

  expect(await gameOf(page)).toBe(firstGame);

  await held.release();
  await askPromise;
  const secondGame = await gameOf(page);
  expect(secondGame).not.toBe(firstGame);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 31
test("a send after a switch that this page sent gets the refusal of a changed Game and keeps its text", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const firstGame = await gameOf(page);

  await createSecondGame(page, engine);
  const switchBack = await page.request.post(engine.url + `/games/${firstGame}/switch`);
  expect(switchBack.ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(firstGame);

  await page.locator("#command-input").fill("look around");
  await page.locator('[data-tab="games"]').click();
  const switchBtn = page.locator('.games-list button[hx-post^="/games/"][hx-post$="/switch"]').first();
  await expect(switchBtn).toBeVisible();

  const sentHeaders: string[] = [];
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/action/check") {
      sentHeaders.push(req.headers()["x-chronicler-game"] ?? "");
    }
  });

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await switchBtn.click();
  await held.waitForHeld();
  expect(await gameOf(page)).toBe(firstGame);

  await submitCommand(page);
  await expect(page.locator("#notice .error-disclosure-text")).toContainText("The active Game changed");
  expect(sentHeaders).toEqual([firstGame]);
  await expect(page.locator("#command-input")).toHaveValue("look around");

  await held.release();
  await expect.poll(() => gameOf(page)).not.toBe(firstGame);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 32
test("a preview send clears the Action input only if it still holds the text that the preview sent", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await installTextCheckPreview(page);

  await submitInterceptedCommand(page, "look at the casle");
  const held = holdRoutes(page, "**/action", { times: 1 });
  await held.start();
  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await page.locator(".text-check-preview .btn-original").click();
  await held.waitForHeld();

  await page.locator("#command-input").fill("look at the casle and then wait");
  await held.release();
  await pollUntilCount(page, page.locator("#story-log .log-entry[data-id]"), entriesBefore + 2);
  await pollUntilReady(page);
  await expect(page.locator("#command-input")).toHaveValue("look at the casle and then wait");
});

// Real clicks: Send.
// [docs/specs/browser_dashboard.md] SCENARIO: 33
test("a check request shows Send as busy and leaves the Action input enabled until it ends", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const held = holdRoutes(page, "**/action/check", { times: 1 });
  await held.start();
  await page.locator("#command-input").fill("look around");
  await page.locator("#submit-btn").click();
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "checking");
  await expect(page.locator("#command-input")).toBeEnabled();
  await expect(page.locator("#submit-btn")).toBeEnabled();
  expect(
    await page.evaluate(() => getComputedStyle(document.getElementById("submit-btn")!).pointerEvents !== "none"),
  ).toBe(false);

  held.setFulfill(409, "The Game is busy, so the Action was not sent.\nStill thinking...");
  await held.release();
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "idle");
  await expect(page.locator("#command-input")).toBeEnabled();
  expect(
    await page.evaluate(() => getComputedStyle(document.getElementById("submit-btn")!).pointerEvents !== "none"),
  ).toBe(true);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 34
test("a Send while a check request runs is not sent twice", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  let checkRequests = 0;
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/action/check") checkRequests += 1;
  });

  const held = holdRoutes(page, "**/action/check", { times: 1 });
  await held.start();
  await page.locator("#command-input").fill("look around");
  await page.locator("#submit-btn").click();
  await held.waitForHeld();

  await page.evaluate(() => {
    document.getElementById("submit-btn")!.click();
    (document.getElementById("command-form") as HTMLFormElement).requestSubmit();
    document.getElementById("command-input")!.focus();
  });
  await page.keyboard.press("Enter");
  expect(checkRequests).toBe(1);

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await held.release();
  await pollUntilCount(page, page.locator("#story-log .log-entry[data-id]"), entriesBefore + 2);
  await pollUntilReady(page);
  expect(checkRequests).toBe(1);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 35
test("a load that lands during a check request renders the action controls as the server does", async ({
  page,
  launch,
}) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game = await gameOf(page);

  const held = holdRoutes(page, "**/action/check", { times: 1 });
  await held.start();
  await page.locator("#command-input").fill("look around");
  await page.locator("#submit-btn").click();
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "checking");

  const started = await page.request.post(engine.url + "/action", {
    form: { command: "wait" },
    headers: { "X-Chronicler-Game": game },
  });
  expect(started.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#send-control #submit-btn")).toHaveCount(0);
  await expect(page.locator("#more-actions-btn")).toBeDisabled();

  held.setFulfill(409, "The Game is busy, so the Action was not sent.\nStill thinking...");
  await held.release();
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#more-actions-btn")).toBeDisabled();
  await expect(page.locator("#command-input")).toBeEnabled();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 36
test("a check request writes no disabled on the action controls", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "wait");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#more-actions-btn")).toBeDisabled();

  await page.evaluate(() => {
    (window as unknown as { __disabledWrites: number }).__disabledWrites = 0;
    new MutationObserver((records) => {
      (window as unknown as { __disabledWrites: number }).__disabledWrites += records.length;
    }).observe(document.getElementById("action-area")!, {
      attributes: true,
      attributeFilter: ["disabled"],
      subtree: true,
    });
  });

  await sendAction(page, "look around");
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#more-actions-btn")).toBeDisabled();
  expect(await page.evaluate(() => (window as unknown as { __disabledWrites: number }).__disabledWrites)).toBe(0);
});

function previewHtml(original: string, corrected: string): string {
  return `<div class="text-check-preview" role="group" aria-label="Text check suggestions" data-shell-form>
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
}

function statusErrorHtml(line: string, raw: string): string {
  return `<div data-status="failed"><div class="error-disclosure"><span class="error-disclosure-message"><span class="error-disclosure-text">${line}</span></span><button type="button" class="error-details-toggle" aria-expanded="false" aria-controls="status-error-popover" data-keep="aria-expanded">Details</button><div class="error-detail-popover" id="status-error-popover" hidden data-keep="hidden style"><pre class="error-detail-raw">${raw}</pre></div></div></div>`;
}

async function installTextCheckPreview(
  page: Page,
  opts: { times?: number; corrected?: string } = {},
): Promise<void> {
  await page.route(
    "**/action/check",
    async (route) => {
      const params = new URLSearchParams(route.request().postData() ?? "");
      const original = params.get("command") ?? "";
      const corrected = opts.corrected ?? original.replace("casle", "castle");
      await route.fulfill({
        status: 200,
        contentType: "text/html",
        body: previewHtml(original, corrected),
      });
    },
    opts.times ? { times: opts.times } : undefined,
  );
}

async function submitInterceptedCommand(page: Page, command: string): Promise<void> {
  await sendAction(page, command);
  await expect(page.locator(".text-check-preview")).toBeVisible();
}

async function watchLiveRegion(page: Page, regionId: string): Promise<void> {
  await page.evaluate((id) => {
    const counts = ((window as unknown as { __liveCounts?: Record<string, number> }).__liveCounts ??= {});
    counts[id] = 0;
    new MutationObserver(() => {
      counts[id] += 1;
    }).observe(document.getElementById(id)!, { childList: true, characterData: true, subtree: true });
  }, regionId);
}

async function liveRegionChanges(page: Page, regionId: string): Promise<number> {
  return page.evaluate(
    (id) => ((window as unknown as { __liveCounts?: Record<string, number> }).__liveCounts ?? {})[id] ?? 0,
    regionId,
  );
}

async function createSecondGame(page: Page, engine: Engine): Promise<void> {
  const res = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: "Second Game",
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
}
