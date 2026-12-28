import type { Locator, Page, Route } from "@playwright/test";
import { needsPlaceholderShown, needsRealClicks } from "./support/chromium";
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
  recordScreenLoads,
  slowTheTimer,
  waitForSendsDone,
} from "./support/screen";

const HOLD_MS = 60_000;
const FAILED_NARRATION = { status: 500, body: "narration failed" };
const CONTINUE_LABEL = "Continue — the narrator writes what happens next (Enter)";
const SEND_LABEL = "Send your action (Enter)";

// [docs/specs/browser_dashboard.md] SCENARIO: 37
test("#action-area carries the state preview while the text-check preview is open", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await installTextCheckPreview(page);

  await sendAction(page, "look at the casle");
  await expect(page.locator(".text-check-preview")).toBeVisible();
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "preview");

  await page.locator(".text-check-preview .btn-original").click();
  await expect(page.locator(".text-check-preview")).toBeHidden();
  await expect(page.locator("#action-area")).not.toHaveAttribute("data-state", "preview");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 38
test("tab follows the visual order of the action controls", needsPlaceholderShown, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await expect(page.locator("#more-actions-btn")).toBeVisible();
  await expect(page.locator("#submit-btn")).toBeVisible();

  const visualOrder = await page.evaluate(() => {
    const ids = ["more-actions-btn", "command-input", "submit-btn"];
    return ids
      .map((id) => [id, document.getElementById(id)!.getBoundingClientRect().left] as const)
      .sort((a, b) => a[1] - b[1])
      .map((entry) => entry[0]);
  });
  expect(visualOrder).toEqual(["more-actions-btn", "command-input", "submit-btn"]);

  expect(await tabOrderFrom(page, "more-actions-btn", 2)).toEqual(["command-input", "submit-btn"]);

  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#more-actions-menu")).toBeVisible();
  await page.locator("#menu-action-autoplay").click();
  await expect(page.locator("#autoplay-form")).toBeVisible();
  await expect(page.locator("#autoplay-cycles")).toBeFocused();
  expect(await tabOrderFrom(page, "autoplay-cycles", 1)).toEqual(["autoplay-btn"]);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 39
test("a check answer whose swap throws leaves the command form dead and the screen loading", async ({
  page,
  launch,
}) => {
  const engine = await launch({ narration: [{ text: "Done." }] });
  await page.clock.install();
  await slowTheTimer(page);
  await page.goto(engine.url);
  await waitForScreen(page);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  let checkPosts = 0;
  page.on("request", (req) => {
    if (req.method() === "POST" && new URL(req.url()).pathname === "/action/check") checkPosts += 1;
  });

  await page.evaluate(() => {
    (window as unknown as { __loadErrors: number }).__loadErrors = 0;
    document.body.addEventListener("htmx:beforeSwap", (evt) => {
      const detail = (evt as CustomEvent).detail;
      if (detail.requestConfig.path === "/action/check") {
        detail.shouldSwap = true;
        detail.target = null;
      }
    });
    document.body.addEventListener("htmx:onLoadError", () => {
      (window as unknown as { __loadErrors: number }).__loadErrors += 1;
    });
  });

  const loads = recordScreenLoads(page);
  const loadsBefore = loads.length;

  await sendAction(page, "look around");
  await expect.poll(() => page.evaluate(() => (window as unknown as { __loadErrors: number }).__loadErrors)).toBeGreaterThanOrEqual(1);
  await expect.poll(() => loads.length).toBeGreaterThan(loadsBefore);
  // That load can find the Job still running, and the server then renders Stop for Send.
  await pollUntilReady(page);
  await expect(page.locator("#submit-btn")).toBeEnabled();
  await expect(page.locator("#action-area")).not.toHaveAttribute("data-state", "checking");
  expect(
    await page.evaluate(() => getComputedStyle(document.getElementById("submit-btn")!).pointerEvents !== "none"),
  ).toBe(false);

  await submitCommand(page);
  await page.clock.runFor(500);
  expect(checkPosts).toBe(1);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 40
test("a pending state ends when the screen shows the answer of its request", async ({ page, launch }) => {
  const engine = await launch({
    options: [
      { text: "<Suggestion>Open the door</Suggestion><Suggestion>Wait</Suggestion>" },
      { text: "<Suggestion>Listen</Suggestion><Suggestion>Knock</Suggestion>" },
    ],
    narration: [
      { text: "One." },
      { text: "Two." },
      { text: "Three." },
      { text: "Four." },
      { text: "Five." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  // Load options and ensure a retryable narration row is present.
  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  const nextStamp = async () => {
    const rev = await page.evaluate(() => document.documentElement.dataset.revision ?? "");
    const at = rev.lastIndexOf(":");
    const server = rev.slice(0, at);
    const num = Number(rev.slice(at + 1));
    return { server, next: `${server}:${num + 1}` };
  };

  const starters = ["newOptions", "send", "previewSend", "autoplayStart", "retry", "retrigger"] as const;
  for (const starter of starters) {
    let overrideRevision: string | null = null;
    if (starter === "retrigger") {
      await interceptScreen(page, (body) =>
        body.replace(
          '<div class="message-actions">',
          '<div class="message-actions"><button class="action-btn retrigger-btn" hx-post="/retrigger" hx-swap="none" hx-on::before-request="updateToThinking()" hx-on::after-request="endPendingAfterRequest(event)" title="Retrigger Event">Retrigger</button>',
        ),
      );
      await bumpRevision(page, engine);
      await askNow(page);
      await expect(page.locator("#story-log .retrigger-btn").first()).toBeVisible();
    }

    const held = holdScreenLoads(page);
    await held.start();

    if (starter === "send") {
      await sendAction(page, "look around");
    } else if (starter === "previewSend") {
      await installTextCheckPreview(page, { times: 1 });
      await sendAction(page, "look at the casle");
      await expect(page.locator(".text-check-preview")).toBeVisible();
      await page.locator(".text-check-preview .btn-original").click();
    } else if (starter === "autoplayStart") {
      const { next } = await nextStamp();
      overrideRevision = next;
      await page.route(
        "**/autoplay",
        (route) => route.fulfill({ status: 200, headers: { "X-Revision": next }, body: "" }),
        { times: 1 },
      );
      await page.locator("#more-actions-btn").click();
      await page.locator("#menu-action-autoplay").click();
      await page.locator("#autoplay-btn").click();
    } else if (starter === "retry") {
      await page.locator('.swipe-btn[title="Retry"]').first().click();
    } else if (starter === "retrigger") {
      const { next } = await nextStamp();
      overrideRevision = next;
      await page.route(
        "**/retrigger",
        (route) => route.fulfill({ status: 200, headers: { "X-Revision": next }, body: "" }),
        { times: 1 },
      );
      await page.locator("#story-log .retrigger-btn").first().click();
    } else if (starter === "newOptions") {
      await page.locator(".options-regen-form button").click();
    }

    await expect(page.locator("#action-status"), `${starter}: #action-status shows Thinking...`).toHaveText("Thinking...");
    await held.waitForHeld();
    await expect(page.locator("#action-status"), `${starter}: #action-status keeps Thinking...`).toHaveText("Thinking...");

    if (overrideRevision) {
      await bumpRevision(page, engine);
      held.setHeaderOverride({ "X-Revision": overrideRevision });
    }

    await held.release();
    await expect(page.locator("#action-status"), `${starter}: #action-status clears`).toHaveText("");
    const expectedOutputs: Partial<Record<(typeof starters)[number], [Locator, string]>> = {
      newOptions: [page.locator("#options-dock"), "Listen"],
      send: [page.locator("#story-log"), "One."],
      previewSend: [page.locator("#story-log"), "Two."],
      retry: [page.locator("#story-log"), "Three."],
    };
    const expected = expectedOutputs[starter];
    if (expected) {
      await pollUntilContainText(page, expected[0], expected[1]);
    }
    await pollUntilReady(page);

    if (starter === "retrigger") {
      await page.unroute("**/screen?*");
    }
  }
});

// Real clicks: Retry and new Swipe on a story entry, and new Options.
// [docs/specs/browser_dashboard.md] SCENARIO: 41
test("a pending state ends at once when the engine does not take its request", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    options: [{ text: "<Suggestion>Open the door</Suggestion><Suggestion>Wait</Suggestion>" }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  await interceptScreen(page, (body) =>
    body.replace(
      '<div class="message-actions">',
      '<div class="message-actions"><button class="action-btn retrigger-btn" hx-post="/retrigger" hx-swap="none" hx-on::before-request="updateToThinking()" hx-on::after-request="endPendingAfterRequest(event)" title="Retrigger Event">Retrigger</button>',
    ),
  );
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator("#story-log .retrigger-btn").first()).toBeVisible();

  for (const [status, expectedSummary, retryBody, retriggerBody, optionsBody] of [
    [
      409,
      "The Game is busy",
      "The Game is busy, so the Retry was not started.\nStill thinking...",
      "The Game is busy, so the Retrigger was not started.\nStill thinking...",
      "The Game is busy, so the Action was not sent.\nStill thinking...",
    ],
    [
      500,
      "was not",
      "The Retry was not started.\nStub retry error",
      "The Retrigger was not started.\nStub retrigger error",
      "The Action was not sent.\nStub options error",
    ],
  ] as const) {
    await page.route("**/swipe/new", (route) => route.fulfill({ status, body: retryBody }), { times: 1 });
    await page.locator('.swipe-btn[title="Retry"]').first().click();
    await expect(page.locator("#notice .error-disclosure-text")).toContainText(expectedSummary);
    await expect(page.locator("#action-status")).toHaveText("");

    await page.route("**/retrigger", (route) => route.fulfill({ status, body: retriggerBody }), { times: 1 });
    await page.locator("#story-log .retrigger-btn").first().click();
    await expect(page.locator("#notice .error-disclosure-text")).toContainText(expectedSummary);
    await expect(page.locator("#action-status")).toHaveText("");

    await page.route("**/action/check", (route) => route.fulfill({ status, body: optionsBody }), { times: 1 });
    await page.locator(".options-regen-form button").click();
    await expect(page.locator("#notice .error-disclosure-text")).toContainText(expectedSummary);
    await expect(page.locator("#action-status")).toHaveText("");
  }
  await page.unroute("**/screen?*");
  await askNow(page);
});

// Real clicks: the close control of the notice.
// [docs/specs/browser_dashboard.md] SCENARIO: 42
test("the close control of the notice hides it", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await acceptDialogs(page);

  await page.route("**/worlds/redmist_estate/delete", (route) =>
    route.fulfill({ status: 500, body: 'The World "Redmist Estate" was not deleted.\nStub delete error' }),
  );

  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-redmist_estate")).toBeVisible();
  await page.locator('[data-worlds-sel="world:redmist_estate"]').click();
  await expect(page.locator("#world-delete-redmist_estate")).toBeVisible();
  await page.locator("#world-delete-redmist_estate").click();

  const notice = page.locator("#notice");
  await expect(notice).toBeVisible();
  const closeBtn = notice.locator("[data-close-notice]");
  await expect(closeBtn).toHaveAttribute("aria-label", "Close the notice");

  await closeBtn.click();
  await expect(notice).toBeHidden();
  await expect(notice.locator("[data-report]")).toHaveText("");
  await expect(page.locator("#main-content")).toBeFocused();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 43
test("request answers route by status and context and format line one and details", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The room is dim." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game = await gameOf(page);
  await acceptDialogs(page);

  // 1. Status 0 -> #failure-banner unreachable, #notice and all slots empty.
  const abortCheck = (route: Route) => route.abort("failed");
  const abortChanges = (route: Route) => route.abort("failed");
  await page.route("**/action/check", abortCheck);
  await page.route("**/changes*", abortChanges);
  await sendAction(page, "look");
  await expect(page.locator("#failure-banner")).toBeVisible();
  await expect(page.locator("#failure-banner-unreachable")).toContainText("The engine is unreachable");
  await expect(page.locator("#notice")).toBeHidden();
  expect(await visibleSlotsOutsideNotice(page)).toEqual([]);

  await page.unroute("**/changes*", abortChanges);
  await page.unroute("**/action/check", abortCheck);
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();

  // 2. Inside a panel with a report slot (#rewrite-panel): 409, 4xx, 5xx stay in panel slot, #notice empty.
  await page.locator("#story-log .rewrite-btn").first().click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  for (const [status, body, expectedSummary, expectedDetail] of [
    [409, "The Game is busy, so the Draft was not started.\nStill thinking...", "The Game is busy, so the Draft was not started.", "Still thinking..."],
    [400, "The Draft was not started: The request is empty.", "The Draft was not started: The request is empty.", null],
    [500, "The Draft was not started.\nStub rewrite failure", "The Draft was not started.", "Stub rewrite failure"],
  ] as const) {
    await page.route("**/rewrite", (route) => route.fulfill({ status, body }), { times: 1 });
    await page.locator("#rewrite-request").fill("Shorter");
    await page.locator("#rewrite-request").press("Enter");
    const slot = page.locator("#rewrite-panel .rewrite-refusal");
    await expect(slot.locator(".error-disclosure-text")).toHaveText(expectedSummary);
    if (expectedDetail) {
      const raw = (await slot.locator(".error-detail-raw").textContent()) ?? "";
      expect(raw).toContain(expectedDetail);
      expect(raw).not.toContain(expectedSummary);
    } else {
      await expect(slot.locator(".error-details-toggle, .error-detail-popover")).toHaveCount(0);
    }
    await expect(page.locator("#notice")).toBeHidden();
  }
  await page.locator("#rewrite-panel .rewrite-close").click();
  await expect(page.locator("#rewrite-panel")).toBeHidden();

  // 3a. 500 on command form -> #notice with Details.
  await page.route(
    "**/action/check",
    (route) => route.fulfill({ status: 500, body: "The Action was not sent.\nFailed to process action: look around" }),
    { times: 1 },
  );
  await sendAction(page, "look around");
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("The Action was not sent.");
  await expect(page.locator("#notice .error-detail-raw")).toHaveText("Failed to process action: look around");

  // 3b. 409 on dialog form -> #notice with Details.
  await page.locator('[data-tab="games"]').click();
  await page.locator(`#game-rename-open-${game}`).click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await page.route(
    `**/games/${game}/settings`,
    (route) => route.fulfill({ status: 409, body: "The Game is busy, so the Game settings were not saved.\nStill thinking..." }),
    { times: 1 },
  );
  await page.locator("#edit-dialog .game-settings-form form button[type=submit]").click();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("The Game is busy, so the Game settings were not saved.");
  await expect(page.locator("#notice .error-detail-raw")).toHaveText("Still thinking...");
  await page.locator("#edit-dialog [data-close-dialog]").first().click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");

  // 3c. 1-line 400 on row button -> #notice with NO Details.
  await page.route(
    "**/worlds/redmist_estate/delete",
    (route) => route.fulfill({ status: 400, body: 'The World "Redmist Estate" was not deleted: World still has games.' }),
    { times: 1 },
  );
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-redmist_estate")).toBeVisible();
  await page.locator('[data-worlds-sel="world:redmist_estate"]').click();
  await expect(page.locator("#world-delete-redmist_estate")).toBeVisible();
  await page.locator("#world-delete-redmist_estate").click();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    'The World "Redmist Estate" was not deleted: World still has games.',
  );
  await expect(page.locator("#notice .error-details-toggle, #notice .error-detail-popover")).toHaveCount(0);
  expect(await visibleSlotsOutsideNotice(page)).toEqual([]);

  // 4a. 1-line 400 on #command-form -> form slot with no Details, #notice empty.
  await page.locator('[data-tab="game"]').click();
  await page.route(
    "**/action/check",
    (route) => route.fulfill({ status: 400, body: "The Action was not sent: The value is not allowed." }),
    { times: 1 },
  );
  await sendAction(page, "look around");
  const actionSlot = page.locator("#command-form [data-error-slot]");
  await expect(actionSlot.locator(".error-disclosure-text")).toHaveText("The Action was not sent: The value is not allowed.");
  await expect(actionSlot.locator(".error-details-toggle, .error-detail-popover")).toHaveCount(0);
  await expect(page.locator("#notice")).toBeHidden();
  await expect(page.locator("#command-input")).toHaveValue("look around");

  // 4b. 1-line 400 on #autoplay-form -> autoplay slot with no Details, #notice empty.
  await page.locator("#more-actions-btn").click();
  await page.locator("#menu-action-autoplay").click();
  await page.locator("#autoplay-cycles").fill("50");
  await page.route(
    "**/autoplay",
    (route) => route.fulfill({ status: 400, body: "The Autoplay run did not start: The value is not allowed." }),
    { times: 1 },
  );
  await page.locator("#autoplay-btn").click();
  const autoplaySlot = page.locator("#autoplay-form [data-error-slot]");
  await expect(autoplaySlot.locator(".error-disclosure-text")).toHaveText(
    "The Autoplay run did not start: The value is not allowed.",
  );
  await expect(autoplaySlot.locator(".error-details-toggle, .error-detail-popover")).toHaveCount(0);
  await expect(page.locator("#notice")).toBeHidden();
  await expect(page.locator("#autoplay-cycles")).toHaveValue("50");

  // 4c. 1-line 422 on story-log edit -> .edit-actions slot with no Details, #notice empty.
  await page.route(
    "**/history/*",
    (route) => route.fulfill({ status: 422, body: "The edit was not saved: The value is not allowed." }),
    { times: 1 },
  );
  await page.locator(".log-entry.narration .edit-btn").first().click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await page.locator("[data-editing] .save-btn").click();
  const editSlot = page.locator("#story-log [data-editing] .edit-actions [data-error-slot]");
  await expect(editSlot.locator(".error-disclosure-text")).toHaveText("The edit was not saved: The value is not allowed.");
  await expect(editSlot.locator(".error-details-toggle, .error-detail-popover")).toHaveCount(0);
  await expect(page.locator("#notice")).toBeHidden();
  await page.locator("[data-editing] .cancel-btn").click();
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 44
test("a notice stays until the next request, until a failing screen load works again, or until close", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await acceptDialogs(page);

  await page.route("**/worlds/redmist_estate/delete", (route) =>
    route.fulfill({ status: 500, body: 'The World "Redmist Estate" was not deleted.\nStub error' }),
  );

  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-redmist_estate")).toBeVisible();
  await page.locator('[data-worlds-sel="world:redmist_estate"]').click();
  await expect(page.locator("#world-delete-redmist_estate")).toBeVisible();
  await page.locator("#world-delete-redmist_estate").click();
  const notice = page.locator("#notice");
  await expect(notice).toBeVisible();

  await bumpRevision(page, engine);
  await askNow(page);
  await expect(notice).toBeVisible();

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#game-new-open")).toBeVisible();
  await expect(notice).toBeVisible();

  await page.locator("#game-new-open").click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(notice).toBeHidden();
  await page.locator("#edit-dialog [data-close-dialog]").first().click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");

  await page.locator('[data-tab="worlds"]').click();
  await page.locator("#world-delete-redmist_estate").click();
  await expect(notice).toBeVisible();

  await page.locator('[data-tab="game"]').click();
  await sendAction(page, "look around");
  await expect(notice).toBeHidden();
  // A load of this send that is still to come would take the failing answer below, and the
  // next load would then clear the notice.
  await pollUntilReady(page);

  await page.unroute("**/screen?*");
  await page.route("**/screen?*", (route) => route.fulfill({ status: 500, body: "read failed" }), { times: 1 });
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(notice).toBeVisible();
  await expect(notice.locator(".error-disclosure-text")).toContainText("GET /screen answered 500");

  await askNow(page);
  await expect(notice).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 45
test("a report in the slot of a form clears when that form sends again", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.evaluate(() => {
    (window as unknown as { __slotHiddenAtSend: HTMLElement["hidden"][] }).__slotHiddenAtSend = [];
    document.body.addEventListener("htmx:beforeRequest", (evt) => {
      const detail = (evt as CustomEvent).detail;
      if (detail.elt && detail.elt.id === "command-form") {
        const slot = document.querySelector("#command-form [data-error-slot]") as HTMLElement;
        (window as unknown as { __slotHiddenAtSend: HTMLElement["hidden"][] }).__slotHiddenAtSend.push(slot.hidden);
      }
    });
  });

  await page.route(
    "**/action/check",
    (route) => route.fulfill({ status: 400, body: "The Action was not sent: The value is not allowed." }),
    { times: 1 },
  );
  await sendAction(page, "look around");
  await expect(page.locator("#command-form [data-error-slot] .error-disclosure-text")).toBeVisible();

  await submitCommand(page);
  await expect.poll(() => page.evaluate(() => (window as unknown as { __slotHiddenAtSend: HTMLElement["hidden"][] }).__slotHiddenAtSend.length)).toBe(2);
  expect(await page.evaluate(() => (window as unknown as { __slotHiddenAtSend: HTMLElement["hidden"][] }).__slotHiddenAtSend)).toEqual([
    true,
    true,
  ]);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 46
test("no answer raises the unreachable banner and nothing else", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game = await gameOf(page);
  await acceptDialogs(page);

  const abortChanges = (route: Route) => route.abort("failed");

  // 1. Row button.
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-redmist_estate")).toBeVisible();
  await page.locator('[data-worlds-sel="world:redmist_estate"]').click();
  await expect(page.locator("#world-delete-redmist_estate")).toBeVisible();
  const abortWorldDelete = (route: Route) => route.abort("failed");
  await page.route("**/worlds/redmist_estate/delete", abortWorldDelete);
  await page.route("**/changes*", abortChanges);
  await page.locator("#world-delete-redmist_estate").click();
  await expectUnreachableOnly(page);
  await page.unroute("**/changes*", abortChanges);
  await page.unroute("**/worlds/redmist_estate/delete", abortWorldDelete);
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();

  // 2. Control that saves on change (requires a second connection to switch to).
  await page.locator('[data-tab="settings"]').click();
  await page.locator(".connection-add button").click();
  await page.locator("#conn_name").fill("Second");
  await page.locator("#conn_model").fill("openai/gpt-4o-mini");
  await page.locator("#edit-dialog form").evaluate((f: HTMLFormElement) => f.requestSubmit());
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(page.locator("#role-select-quantifier")).toBeVisible();

  const abortQuantifier = (route: Route) => route.abort("failed");
  await page.route("**/connections/set-quantifier", abortQuantifier);
  await page.route("**/changes*", abortChanges);
  await page.evaluate(() => {
    const select = document.getElementById("role-select-quantifier") as HTMLSelectElement;
    const other = Array.from(select.options).find((o) => o.value !== select.value)!;
    select.value = other.value;
    select.dispatchEvent(new Event("change", { bubbles: true }));
  });
  await expectUnreachableOnly(page);
  await page.unroute("**/changes*", abortChanges);
  await page.unroute("**/connections/set-quantifier", abortQuantifier);
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();

  // 3. Dialog form save.
  await page.locator('[data-tab="games"]').click();
  await page.locator(`#game-rename-open-${game}`).click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  const abortGameSettings = (route: Route) => route.abort("failed");
  await page.route(`**/games/${game}/settings`, abortGameSettings);
  await page.route("**/changes*", abortChanges);
  await page.locator("#edit-dialog .game-settings-form form button[type=submit]").click();
  await expectUnreachableOnly(page);
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-status")).toContainText("The engine is unreachable");

  await page.unroute("**/changes*", abortChanges);
  await page.unroute(`**/games/${game}/settings`, abortGameSettings);
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();
  await expect(page.locator("#edit-dialog-status")).not.toContainText("unreachable");
  await page.locator("#edit-dialog [data-close-dialog]").first().click();

  // 4. Story-log edit Save.
  await page.locator('[data-tab="game"]').click();
  await page.locator(".log-entry.narration .edit-btn").first().click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
  const abortEdit = (route: Route) => route.abort("failed");
  await page.route("**/history/*", abortEdit);
  await page.route("**/changes*", abortChanges);
  await page.locator("[data-editing] .save-btn").click();
  await expectUnreachableOnly(page);
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  await page.unroute("**/changes*", abortChanges);
  await page.unroute("**/history/*", abortEdit);
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 47
test("a load error of the new-options form does not end a check that is in flight", async ({ page, launch }) => {
  const engine = await launch({
    options: [{ text: "<Suggestion>Open</Suggestion><Suggestion>Wait</Suggestion>" }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await pollUntilReady(page);
  await expect(page.locator(".options-regen-form button")).toBeVisible();

  await page.evaluate(() => {
    (window as unknown as { __loadErrors: number }).__loadErrors = 0;
    document.body.addEventListener("htmx:beforeSwap", (evt) => {
      const detail = (evt as CustomEvent).detail;
      if (detail.requestConfig.path === "/action/check") {
        detail.shouldSwap = true;
        detail.target = null;
      }
    });
    document.body.addEventListener("htmx:onLoadError", () => {
      (window as unknown as { __loadErrors: number }).__loadErrors += 1;
    });
    (window as unknown as { onCommandBeforeRequest(): void }).onCommandBeforeRequest();
  });

  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "checking");
  await page.locator(".options-regen-form button").click();
  await expect.poll(() => page.evaluate(() => (window as unknown as { __loadErrors: number }).__loadErrors)).toBe(1);
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "checking");

  await sendAction(page, "look around");
  await expect.poll(() => page.evaluate(() => (window as unknown as { __loadErrors: number }).__loadErrors)).toBe(2);
  await expect(page.locator("#action-area")).not.toHaveAttribute("data-state", "checking");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 48
test("an opener keeps its id through a load, and an opener that is gone takes no focus", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await createSecondGame(page, engine, "Game Two");
  await createSecondGame(page, engine, "Game Three");
  const switchBack = await page.request.post(engine.url + `/games/${game1}/switch`);
  expect(switchBack.ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(game1);

  await page.locator('[data-tab="games"]').click();
  const savedRows = page.locator(".games-list .game-item[data-id]");
  await expect(savedRows).toHaveCount(2);
  const aboveId = await savedRows.nth(0).getAttribute("data-id");
  const targetId = await savedRows.nth(1).getAttribute("data-id");
  expect(aboveId).toBeTruthy();
  expect(targetId).toBeTruthy();

  const opener = page.locator(`#game-rename-open-${targetId}`);
  await opener.focus();
  await opener.click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");

  const delAbove = await page.request.post(engine.url + `/games/${aboveId}/delete`);
  expect(delAbove.ok()).toBe(true);
  await askNow(page);
  await expect(savedRows).toHaveCount(1);

  await page.locator("#edit-dialog [data-close-dialog]").first().click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(opener).toBeFocused();

  await opener.click();
  await expect(page.locator("#edit-dialog")).toHaveAttribute("open", "");
  const delTarget = await page.request.post(engine.url + `/games/${targetId}/delete`);
  expect(delTarget.ok()).toBe(true);
  await askNow(page);
  await expect(savedRows).toHaveCount(0);

  await page.locator("#edit-dialog [data-close-dialog]").first().click();
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");
  await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);
  expect(
    await page.evaluate(() =>
      document.activeElement === document.body
        ? ""
        : "focus is on " + (document.activeElement?.outerHTML.slice(0, 120) ?? "null"),
    ),
  ).toBe("");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 49
test("a command names the game that it was typed for", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Accepted for game two." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await createSecondGame(page, engine, "Game Two");
  await askNow(page);
  const game2 = await gameOf(page);
  expect(game2).not.toBe(game1);

  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(game1);

  const sentHeaders: string[] = [];
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/action/check") {
      sentHeaders.push(req.headers()["x-chronicler-game"] ?? "");
    }
  });

  const input = page.locator("#command-input");
  await input.fill("look around");

  expect((await page.request.post(engine.url + `/games/${game2}/switch`)).ok()).toBe(true);
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game2);

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await input.press("Enter");
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    "The active Game changed, so the Action was not sent.",
  );
  expect(sentHeaders).toEqual([game1]);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore);
  await expect(input).toHaveValue("look around");

  await expect.poll(() => page.locator("#command-form").getAttribute("data-draft-game")).toBe(game2);
  await input.press("Enter");
  await expect.poll(() => sentHeaders.length).toBe(2);
  expect(sentHeaders[1]).toBe(game2);
  await pollUntilCount(page, page.locator("#story-log .log-entry[data-id]"), entriesBefore + 2);
  await pollUntilReady(page);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 50
test("a message edit names the game that it was opened for", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await createSecondGame(page, engine, "Game Two");
  await askNow(page);
  const game2 = await gameOf(page);
  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(game1);

  await page.locator(".log-entry.narration .edit-btn").first().click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await page.locator("#edit-textarea").fill("Text typed before the switch");

  expect((await page.request.post(engine.url + `/games/${game2}/switch`)).ok()).toBe(true);
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game2);

  await page.locator("[data-editing] .save-btn").click();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    "The active Game changed, so the edit was not saved.",
  );
  await expect(page.locator("#edit-textarea")).toHaveValue("Text typed before the switch");

  await page.locator("[data-editing] .cancel-btn").click();
  await expect(page.locator("#story-log [data-editing]")).toHaveCount(0);
  await expect(page.locator("#story-log [data-draft-game]")).toHaveCount(0);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 51
test("the action input keeps focus through a send", async ({ page, launch }) => {
  const engine = await launch();
  await page.clock.install();
  await slowTheTimer(page);
  await page.goto(engine.url);
  await waitForScreen(page);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  const held = holdRoutes(page, "**/action/check", { times: 1 });
  await held.start();
  const input = page.locator("#command-input");
  await input.fill("look around");
  await input.press("Enter");
  await held.waitForHeld();

  await page.clock.runFor(200);
  await expect(input).toBeFocused();

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await held.release();
  await page.clock.runFor(50);
  await pollUntilCount(page, page.locator("#story-log .log-entry[data-id]"), entriesBefore + 2);
  await pollUntilReady(page);
  await expect(input).toBeFocused();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 52
test("an option clicked after a game change names the new game", async ({ page, launch }) => {
  const engine = await launch({
    options: [
      { text: "<Suggestion>Option A</Suggestion><Suggestion>Option B</Suggestion>" },
      { text: "<Suggestion>Option C</Suggestion><Suggestion>Option D</Suggestion>" },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  await createSecondGame(page, engine, "Game Two");
  await askNow(page);
  const game2 = await gameOf(page);
  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(game1);

  await page.locator("#command-input").fill("typed for the first Game");
  expect((await page.request.post(engine.url + `/games/${game2}/switch`)).ok()).toBe(true);
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game2);

  const sentHeaders: string[] = [];
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/action/check") {
      sentHeaders.push(req.headers()["x-chronicler-game"] ?? "");
    }
  });

  await page.locator("#options-dock .option-btn").first().click();
  await expect.poll(() => sentHeaders.length).toBe(1);
  expect(sentHeaders).toEqual([game2]);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 53
test("an option edited after a game change names the new game", async ({ page, launch }) => {
  const engine = await launch({
    options: [
      { text: "<Suggestion>Option A</Suggestion><Suggestion>Option B</Suggestion>" },
      { text: "<Suggestion>Option C</Suggestion><Suggestion>Option D</Suggestion>" },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  await createSecondGame(page, engine, "Game Two");
  await askNow(page);
  const game2 = await gameOf(page);
  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(game1);

  await page.locator("#command-input").fill("typed for the first Game");
  expect((await page.request.post(engine.url + `/games/${game2}/switch`)).ok()).toBe(true);
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game2);

  const sentHeaders: string[] = [];
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/action/check") {
      sentHeaders.push(req.headers()["x-chronicler-game"] ?? "");
    }
  });

  await page.locator('#options-dock .option-item [aria-label="Edit before send"]').first().click();
  await page.locator("#command-input").press("Enter");
  await expect.poll(() => sentHeaders.length).toBe(1);
  expect(sentHeaders).toEqual([game2]);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 55
test("text typed during the job stays after a failed job", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ status: 500, body: "narration failed", hold: true }] });
  await openDashboard(page, engine);

  await sendAction(page, "look at the door");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("");
  await page.locator("#command-input").fill("open the door");

  await engine.release("narration");
  await expect(page.locator('#status-display [data-status="failed"]')).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("open the door");
  await expect(page.locator("#command-input")).not.toHaveValue("look at the door");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 57
test("a single job's stop leaves ready and gives the action back", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await openDashboard(page, engine);

  await sendAction(page, "look at the door");
  await expect(page.locator("#story-log .log-entry.input[data-pending]")).toBeVisible();
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  // The input clears once the send has its answer; until then the area reads "checking".
  await expect(page.locator("#command-input")).toHaveValue("");

  const during = await page.evaluate(() => {
    const input = document.getElementById("command-input") as HTMLInputElement;
    const more = document.getElementById("more-actions-btn") as HTMLButtonElement;
    return {
      inputVisible: input.checkVisibility(),
      inputEnabled: !input.disabled,
      submitPresent: !!document.getElementById("submit-btn"),
      stopInSend: !!document.querySelector("#send-control #stop-btn")?.checkVisibility(),
      stopInAutoplay: !!document.querySelector("#autoplay-controls #stop-btn"),
      moreDisabled: more.disabled,
      state: document.getElementById("action-area")!.dataset.state,
    };
  });
  expect(during).toEqual({
    inputVisible: true,
    inputEnabled: true,
    submitPresent: false,
    stopInSend: true,
    stopInAutoplay: false,
    moreDisabled: true,
    state: "generating",
  });

  await page.locator("#stop-btn").click();
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator('#status-display [data-status="failed"]')).toHaveCount(0);
  await expect(page.locator("#story-log .log-entry[data-pending]")).toHaveCount(0);
  await expect(page.locator("#command-input")).toHaveValue("look at the door");
  await expect(page.locator("#send-control #stop-btn")).toHaveCount(0);
  await expect(page.locator("#send-control #submit-btn")).toBeEnabled();
  await expect(page.locator("#more-actions-btn")).toBeEnabled();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 58
test("a failed /impersonate gives its action back", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ status: 500, body: "narration failed", hold: true }] });
  await openDashboard(page, engine);

  await sendAction(page, "/impersonate");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#story-log .log-entry[data-pending]")).toHaveCount(0);

  await engine.release("narration");
  await expect(page.locator('#status-display [data-status="failed"]')).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("/impersonate");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 59
test("send switches icon, title and aria-label between continue and send", needsPlaceholderShown, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await expect(page.locator("#submit-btn")).toBeVisible();

  const readSubmitState = () =>
    page.evaluate(() => {
      const btn = document.getElementById("submit-btn")!;
      const sendIcon = btn.querySelector(".send-icon-send")!;
      const contIcon = btn.querySelector(".send-icon-continue")!;
      const sendUse = sendIcon.querySelector("use")?.getAttribute("href") ?? "";
      const contUse = contIcon.querySelector("use")?.getAttribute("href") ?? "";
      return {
        title: btn.getAttribute("title") ?? "",
        aria: btn.getAttribute("aria-label") ?? "",
        sendVisible: getComputedStyle(sendIcon).display !== "none",
        contVisible: getComputedStyle(contIcon).display !== "none",
        sendUse,
        contUse,
      };
    });

  expect(await readSubmitState()).toEqual({
    title: CONTINUE_LABEL,
    aria: CONTINUE_LABEL,
    sendVisible: false,
    contVisible: true,
    sendUse: "#i-send",
    contUse: "#i-chevrons-right",
  });

  await page.locator("#command-input").fill("look");
  expect(await readSubmitState()).toEqual({
    title: SEND_LABEL,
    aria: SEND_LABEL,
    sendVisible: true,
    contVisible: false,
    sendUse: "#i-send",
    contUse: "#i-chevrons-right",
  });

  await page.locator("#command-input").fill("");
  expect(await readSubmitState()).toEqual({
    title: CONTINUE_LABEL,
    aria: CONTINUE_LABEL,
    sendVisible: false,
    contVisible: true,
    sendUse: "#i-send",
    contUse: "#i-chevrons-right",
  });
});

// [docs/specs/browser_dashboard.md] SCENARIO: 60
test("a switch to another game keeps the unsaved action of its own game", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ status: 500, body: "narration failed", hold: true }, FAILED_NARRATION],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await createSecondGame(page, engine, "Game Two");
  await askNow(page);
  const game2 = await gameOf(page);
  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(game1);

  // Send in Game 1 and let the page clear the input, then hold /screen before the Job fails.
  await sendAction(page, "look at the door");
  await expect(page.locator("#command-input")).toHaveValue("");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  const held = holdScreenLoads(page);
  await held.start();
  await engine.release("narration");
  await expect.poll(async () => {
    const res = await page.request.get(engine.url + "/debug/is_busy");
    return (await res.text()).trim();
  }).toBe("false");

  // Fail a narration in Game 2 as well so Game 2's status display carries a failure line.
  expect((await page.request.post(engine.url + `/games/${game2}/switch`)).ok()).toBe(true);
  expect(
    (await page.request.post(engine.url + "/action", {
      form: { command: "wait" },
      headers: { "X-Chronicler-Game": game2 },
    })).ok(),
  ).toBe(true);
  await expect.poll(async () => {
    const res = await page.request.get(engine.url + "/debug/is_busy");
    return (await res.text()).trim();
  }).toBe("false");

  await held.release();
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game2);
  await expect(page.locator('#status-display [data-status="failed"]')).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("");

  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game1);
  await expect(page.locator("#command-input")).toHaveValue("look at the door");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 61
test("a screen load before the stop answers keeps the action", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game = await gameOf(page);

  await sendAction(page, "look at the door");
  await expect(page.locator("#story-log .log-entry.input[data-pending]")).toBeVisible();
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();

  const held = holdRoutes(page, "**/status/reset-busy", { times: 1 });
  await held.start();
  await page.locator("#stop-btn").click();
  await held.waitForHeld();

  // Reset the engine directly so a screen load returns Ready idle while the browser's Stop request is still held.
  expect(
    (await page.request.post(engine.url + "/status/reset-busy", {
      headers: { "X-Chronicler-Game": game },
    })).ok(),
  ).toBe(true);
  await askNow(page);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#story-log .log-entry[data-pending]")).toHaveCount(0);

  held.setFulfill(200, "");
  await held.release();
  await expect(page.locator("#command-input")).toHaveValue("look at the door");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 62
test("a refused second send keeps the pending state of the accepted first send", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const held = holdScreenLoads(page);
  await held.start();

  await page.locator('.swipe-btn[title="Retry"]').first().click();
  await expect(page.locator("#action-status")).toHaveText("Thinking...");
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "generating");
  await held.waitForHeld();

  await page.locator('.swipe-btn[title="Retry"]').first().click();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toContainText("The Game is busy");
  await expect(page.locator("#action-status")).toHaveText("Thinking...");
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "generating");

  await held.release();
  await expect(page.locator("#action-status")).toHaveText("");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 63
test("a preview send keeps its draft game when the action input was emptied", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await createSecondGame(page, engine, "Game Two");
  await askNow(page);
  const game2 = await gameOf(page);
  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await askNow(page);
  expect(await gameOf(page)).toBe(game1);

  await installTextCheckPreview(page);
  await sendAction(page, "look at the casle");
  await expect(page.locator(".text-check-preview")).toBeVisible();

  await page.locator("#command-input").fill("");
  expect((await page.request.post(engine.url + `/games/${game2}/switch`)).ok()).toBe(true);
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game2);

  const actionHeaders: string[] = [];
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/action") {
      actionHeaders.push(req.headers()["x-chronicler-game"] ?? "");
    }
  });

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await page.locator(".text-check-preview .btn-original").click();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    "The active Game changed, so the Action was not sent.",
  );
  expect(actionHeaders).toEqual([game1]);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 64
test("a game switch resets the announcement memories, and a cleared failure line announces ready", async ({
  page,
  launch,
}) => {
  const engine = await launch({
    options: [
      { text: "<Suggestion>First A</Suggestion><Suggestion>First B</Suggestion>" },
      { text: "<Suggestion>Second A</Suggestion><Suggestion>Second B</Suggestion>" },
    ],
    narration: [
      { text: "Game two earlier turn." },
      { text: "A ship bell rings across the quay." },
      { text: "Slow.", delay_ms: HOLD_MS },
      FAILED_NARRATION,
      { text: "Recovered." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);

  await createSecondGame(page, engine, "Game Two");
  await askNow(page);
  const game2 = await gameOf(page);
  await sendAction(page, "/options");
  await pollUntilCount(page, page.locator("#options-dock .option-btn"), 2);
  await pollUntilReady(page);
  await sendAction(page, "earlier action");
  await pollUntilContainText(page, page.locator("#story-log"), "Game two earlier turn.");
  await pollUntilReady(page);

  expect((await page.request.post(engine.url + `/games/${game1}/switch`)).ok()).toBe(true);
  await page.reload();
  await waitForScreen(page);
  expect(await gameOf(page)).toBe(game1);
  await expect(page.locator("#narration-announcer")).toHaveText("");
  await expect(page.locator("#options-announcer")).toHaveText("");

  // Switch to Game 2: other Game's story and options must not be announced.
  expect((await page.request.post(engine.url + `/games/${game2}/switch`)).ok()).toBe(true);
  await askNow(page);
  await expect.poll(() => gameOf(page)).toBe(game2);
  await expect(page.locator("#story-log")).toContainText("Game two earlier turn.");
  await expect(page.locator("#narration-announcer")).toHaveText("");
  await expect(page.locator("#options-announcer")).toHaveText("");

  // A new Narration in Game 2 announces only that new Narration.
  await sendAction(page, "look at the quay");
  await expect.poll(async () => {
    await askNow(page);
    return page.locator("#narration-announcer").textContent();
  }).toContain("A ship bell rings across the quay.");
  expect(await page.locator("#narration-announcer").textContent()).not.toContain("Game two earlier turn.");
  // The narration shows before its Job ends, and the engine refuses a send until then.
  await pollUntilReady(page);

  // Now test cleared failure line announcing Ready even after Ready had been shown earlier.
  await sendAction(page, "slow step");
  await expect(page.locator("#status-announcer")).toContainText("Generating narration");
  await page.locator("#stop-btn").click();
  await expect(page.locator("#status-announcer")).toHaveText("Ready");

  await sendAction(page, "fail step");
  await pollUntilNonEmptyText(page, page.locator("#status-error-announcer"));
  await waitForSendsDone(page);

  await page.evaluate(() => {
    (window as unknown as { __statusChanges: number }).__statusChanges = 0;
    new MutationObserver(() => {
      (window as unknown as { __statusChanges: number }).__statusChanges += 1;
    }).observe(document.getElementById("status-announcer")!, {
      childList: true,
      characterData: true,
      subtree: true,
    });
  });

  await sendAction(page, "recover step");
  await expect.poll(async () => {
    await askNow(page);
    return page.locator("#status-announcer").textContent();
  }).toBe("Ready");
  expect(await page.evaluate(() => (window as unknown as { __statusChanges: number }).__statusChanges)).toBeGreaterThanOrEqual(1);
});

// Real clicks: Delete of a Game.
// [docs/specs/browser_dashboard.md] SCENARIO: 65
test("dismissing a role's failure line hides it across reloads, tab switches, and game deletes until a newer failed call arrives", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await acceptDialogs(page);

  await createSecondGame(page, engine, "Game Two");
  await createSecondGame(page, engine, "Game Three");

  type DegradedSpec = { agent: string; label: string; id: number; sentence: string };
  let degraded: DegradedSpec[] = [{ agent: "quantifier", label: "Quantifier", id: 10, sentence: "Quantifier failed" }];

  await interceptScreen(page, (body) => {
    const bannerHtml =
      degraded.length === 0
        ? ""
        : `<div class="error-disclosure" data-keep="hidden"><span class="error-disclosure-message"><span class="error-disclosure-text failure-banner-lines">${degraded
            .map(
              (d) =>
                `<span class="failure-banner-role" id="failure-banner-role-${d.agent}" data-role="${d.agent}" data-failure-id="${d.id}" data-keep="hidden"><span class="failure-banner-role-text">${d.sentence}</span><button type="button" class="failure-banner-dismiss" data-dismiss-role="${d.agent}" data-dismiss-id="${d.id}" aria-label="Dismiss ${d.label} failure" title="Dismiss"><svg class="icon" aria-hidden="true"><use href="#i-x"/></svg></button></span>`,
            )
            .join("")}<span class="failure-banner-scope">(engine-wide role health)</span></span></span><button type="button" class="error-details-toggle" aria-expanded="false" aria-controls="failure-banner-popover" data-keep="aria-expanded">Details</button><div class="error-detail-popover" id="failure-banner-popover" hidden data-keep="hidden style"></div></div>`;
    return body.replace(
      /<template data-part="failure-banner">[\s\S]*?<\/template>/,
      `<template data-part="failure-banner">${bannerHtml}</template>`,
    );
  });

  await bumpRevision(page, engine);
  await askNow(page);
  const banner = page.locator("#failure-banner");
  await expect(banner).toBeVisible();

  await page.locator("#failure-banner-role-quantifier .failure-banner-dismiss").click();
  await expect(banner).toBeHidden();

  await page.locator('[data-tab="settings"]').click();
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator(".games-list .game-item")).toHaveCount(2);
  await page.locator(".games-list .game-item:first-child .btn-danger").click();
  await expect(page.locator(".games-list .game-item")).toHaveCount(1);
  await page.locator(".games-list .game-item .btn-primary").click();
  await expect(page.locator("#story-log")).toBeVisible();
  await expect(banner).toBeHidden();

  await page.locator('[data-tab="games"]').click();
  await page.locator(".game-item.active .btn-reset-small").click();
  await expect(page.locator("#story-log")).toBeVisible();
  await expect(banner).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await expect(banner).toBeHidden();

  degraded = [{ agent: "quantifier", label: "Quantifier", id: 11, sentence: "Quantifier failed" }];
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(banner).toBeVisible();

  degraded = [
    { agent: "quantifier", label: "Quantifier", id: 11, sentence: "Quantifier failed" },
    { agent: "narration", label: "Narrator", id: 12, sentence: "Narrator failed" },
  ];
  await bumpRevision(page, engine);
  await askNow(page);
  await page.locator("#failure-banner-role-quantifier .failure-banner-dismiss").click();
  await expect(page.locator("#failure-banner-role-quantifier")).toBeHidden();
  await expect(page.locator("#failure-banner-role-narration")).toBeVisible();
  await expect(banner).toBeVisible();

  degraded = [{ agent: "quantifier", label: "Quantifier", id: 11, sentence: "Quantifier failed" }];
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(banner).toBeHidden();

  degraded = [
    { agent: "quantifier", label: "Quantifier", id: 11, sentence: "Quantifier failed" },
    { agent: "narration", label: "Narrator", id: 13, sentence: "Narrator failed" },
  ];
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(banner).toBeVisible();
  await expect(page.locator("#failure-banner-role-quantifier")).toBeHidden();
  await expect(page.locator("#failure-banner-role-narration")).toBeVisible();
  await page.locator("#failure-banner-role-narration .failure-banner-dismiss").click();
  await expect(banner).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 66
test("the unreachable banner stays visible without a dismiss control when role failures are dismissed", async ({
  page,
  launch,
}) => {
  const qFail = { status: 500, body: "quantifier timed out" };
  const engine = await launch({ quantifier: [qFail, qFail] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look around");
  const banner = page.locator("#failure-banner");
  await pollUntilVisible(page, banner);
  await pollUntilReady(page);
  await page.locator("#failure-banner-role-quantifier .failure-banner-dismiss").click();
  await expect(banner).toBeHidden();

  const abortCheck = (route: Route) => route.abort("failed");
  const abortChanges = (route: Route) => route.abort("failed");
  await page.route("**/action/check", abortCheck);
  await page.route("**/changes*", abortChanges);

  await sendAction(page, "look");
  await expect(banner).toBeVisible();
  await expect(banner).toHaveAttribute("role", "alert");
  await expect(page.locator("#failure-banner-unreachable")).toBeVisible();
  await expect(page.locator("#failure-banner-unreachable")).toContainText("The engine is unreachable");
  await expect(page.locator("#failure-banner-unreachable [data-dismiss-role], #failure-banner-unreachable .failure-banner-dismiss")).toHaveCount(0);
  await expect(page.locator("#failure-banner-degraded .error-disclosure")).toBeHidden();

  await page.unroute("**/changes*", abortChanges);
  await page.unroute("**/action/check", abortCheck);
  await askNow(page);
  await expect(banner).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 67
test("more actions menu lists its actions and prefixes slash commands into the action input", needsPlaceholderShown, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await page.clock.install();
  await slowTheTimer(page);
  await page.goto(engine.url);
  await waitForScreen(page);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  let actionRequests = 0;
  page.on("request", (req) => {
    const path = new URL(req.url()).pathname;
    if (path === "/action/check" || path === "/action") actionRequests += 1;
  });

  const readSubmitState = () =>
    page.evaluate(() => {
      const btn = document.getElementById("submit-btn")!;
      const sendIcon = btn.querySelector(".send-icon-send")!;
      const contIcon = btn.querySelector(".send-icon-continue")!;
      return {
        title: btn.getAttribute("title") ?? "",
        aria: btn.getAttribute("aria-label") ?? "",
        sendVisible: getComputedStyle(sendIcon).display !== "none",
        contVisible: getComputedStyle(contIcon).display !== "none",
      };
    });

  expect(await readSubmitState()).toEqual({
    title: CONTINUE_LABEL,
    aria: CONTINUE_LABEL,
    sendVisible: false,
    contVisible: true,
  });

  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#more-actions-menu")).toBeVisible();
  const menuInfo = await page.evaluate(() => {
    const items = Array.from(document.querySelectorAll('#more-actions-menu [role="menuitem"]'));
    return {
      names: items.map((el) => el.querySelector(".more-menu-name")!.textContent!.trim()),
      cmds: items
        .map((el) => el.querySelector(".more-menu-cmd"))
        .filter(Boolean)
        .map((el) => el!.textContent!.trim()),
      autoplayHidden: document.getElementById("autoplay-form")!.hidden,
    };
  });
  expect(menuInfo).toEqual({
    names: ["Options", "Impersonate", "Guide", "Autoplay…"],
    cmds: ["/options", "/impersonate", "/guide"],
    autoplayHidden: true,
  });

  await page.locator("#menu-action-options").click();
  await expect(page.locator("#more-actions-menu")).toBeHidden();
  expect(await readInputSelection(page)).toEqual({ value: "/options ", focused: true, start: 9, end: 9 });
  expect(await readSubmitState()).toEqual({
    title: SEND_LABEL,
    aria: SEND_LABEL,
    sendVisible: true,
    contVisible: false,
  });
  expect(actionRequests).toBe(0);

  await page.locator("#command-input").fill("open the chest");
  for (const [selector, expected] of [
    ["#menu-action-options", "/options open the chest"],
    ["#menu-action-impersonate", "/impersonate open the chest"],
    ["#menu-action-guide", "/guide open the chest"],
  ] as const) {
    await page.locator("#more-actions-btn").click();
    await expect(page.locator("#more-actions-menu")).toBeVisible();
    await page.locator(selector).click();
    await expect(page.locator("#more-actions-menu")).toBeHidden();
    expect(await readInputSelection(page)).toEqual({
      value: expected,
      focused: true,
      start: expected.length,
      end: expected.length,
    });
  }

  await page.locator("#command-input").fill("");
  expect(await readSubmitState()).toEqual({
    title: CONTINUE_LABEL,
    aria: CONTINUE_LABEL,
    sendVisible: false,
    contVisible: true,
  });

  await page.clock.runFor(100);
  expect(actionRequests).toBe(0);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 68
test("more actions menu supports keyboard navigation, safe autoplay entry, and dismiss", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const moreBtn = page.locator("#more-actions-btn");
  await expect(moreBtn).toBeVisible();

  await expect(moreBtn).toHaveAttribute("aria-haspopup", "menu");
  await expect(moreBtn).toHaveAttribute("aria-expanded", "false");

  await moreBtn.focus();
  await page.keyboard.press("ArrowDown");
  await expect(page.locator("#more-actions-menu")).toBeVisible();
  await expect(moreBtn).toHaveAttribute("aria-expanded", "true");
  await expect(page.locator("#menu-action-options")).toBeFocused();

  await page.keyboard.press("ArrowDown");
  await expect(page.locator("#menu-action-impersonate")).toBeFocused();

  await page.keyboard.press("End");
  await expect(page.locator("#menu-action-autoplay")).toBeFocused();

  await page.keyboard.press("Home");
  await expect(page.locator("#menu-action-options")).toBeFocused();

  await page.keyboard.press("ArrowUp");
  await expect(page.locator("#menu-action-autoplay")).toBeFocused();

  await page.keyboard.press("Enter");
  await expect(page.locator("#autoplay-form")).toBeVisible();
  await expect(page.locator("#autoplay-cycles")).toBeFocused();
  await expect(page.locator("#autoplay-cycles")).toHaveValue("10");

  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowUp");
  await page.locator("#autoplay-cycles").pressSequentially("5");
  await expect(page.locator("#more-actions-menu")).toBeVisible();
  await expect(page.locator("#autoplay-cycles")).toBeFocused();

  await page.keyboard.press("Escape");
  await expect(page.locator("#more-actions-menu")).toBeHidden();
  await expect(moreBtn).toBeFocused();
  await expect(moreBtn).toHaveAttribute("aria-expanded", "false");

  await moreBtn.click();
  await expect(page.locator("#more-actions-menu")).toBeVisible();
  await page.locator("#story-log").click();
  await expect(page.locator("#more-actions-menu")).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 69
test("while a job runs before send frees, stop replaces send and more actions is disabled", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await openDashboard(page, engine);

  await sendAction(page, "wait");
  const stopBtn = page.locator("#send-control #stop-btn");
  await expect(stopBtn).toBeVisible();
  await expect(page.locator("#send-control #submit-btn")).toHaveCount(0);
  await expect(stopBtn.locator("use")).toHaveAttribute("href", "#i-square");
  await expect(stopBtn).toHaveAttribute("title", "Stop the generation");

  const moreBtn = page.locator("#more-actions-btn");
  await expect(moreBtn).toBeDisabled();
  await expect(moreBtn).toHaveAttribute("title", "More actions — unavailable while the narrator is writing");

  await moreBtn.evaluate((btn: HTMLButtonElement) => btn.click());
  await expect(page.locator("#more-actions-menu")).toBeHidden();
});

// [docs/specs/browser_dashboard.md] SCENARIO: 70
test("a failed job whose failure line cannot be saved still gives the action back", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game = await gameOf(page);

  await sendAction(page, "look at the door");
  await expect(page.locator("#story-log .log-entry.input[data-pending]")).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("");

  // Reset the Job directly on the engine so the screen returns Ready with no failure line, simulating a failed failure-line save.
  expect(
    (await page.request.post(engine.url + "/status/reset-busy", {
      headers: { "X-Chronicler-Game": game },
    })).ok(),
  ).toBe(true);
  await askNow(page);

  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator('#status-display [data-status="failed"]')).toHaveCount(0);
  await expect(page.locator("#command-input")).toHaveValue("look at the door");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 71
test("a stop gives the sent action back only into an empty action input", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow.", delay_ms: HOLD_MS }] });
  await openDashboard(page, engine);

  await sendAction(page, "look at the door");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("");

  await page.locator("#command-input").fill("close the door");
  await page.locator("#stop-btn").click();

  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#command-input")).toHaveValue("close the door");
  await expect(page.locator("#command-input")).not.toHaveValue("look at the door");
});

// [docs/specs/browser_dashboard.md] SCENARIO: 72
test("a /options action is given back when its job or its options call fails, and not when it works", async ({
  page,
  launch,
}) => {
  const engine = await launch({
    options: [
      { text: "<Suggestion>Slow</Suggestion>", delay_ms: HOLD_MS },
      { status: 500, body: "options failed", hold: true },
      { status: 500, body: "options failed" },
      { text: "<Suggestion>Look around</Suggestion><Suggestion>Wait</Suggestion>", hold: true },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const game = await gameOf(page);

  // 1. Job fails before storing anything (settings read failure): status-display reports failed, no options notice.
  await interceptScreen(page, (body) =>
    body.replace(
      /<template data-part="status-display">[\s\S]*?<\/template>/,
      `<template data-part="status-display"><div data-status="failed"><div class="error-disclosure"><span class="error-disclosure-message"><span class="error-disclosure-text">The settings could not be read.</span></span><button type="button" class="error-details-toggle" aria-expanded="false" aria-controls="status-error-popover" data-keep="aria-expanded">Details</button><div class="error-detail-popover" id="status-error-popover" hidden data-keep="hidden style"><pre class="error-detail-raw">read failed</pre></div></div></div></template>`,
    ),
  );
  await sendAction(page, "/options");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  expect(
    (await page.request.post(engine.url + "/status/reset-busy", {
      headers: { "X-Chronicler-Game": game },
    })).ok(),
  ).toBe(true);
  await askNow(page);
  await expect(page.locator('#status-display [data-status="failed"]')).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("/options");
  await page.unroute("**/screen?*");
  await page.locator("#command-input").fill("");

  // 2. Options call fails -> dock shows Options failure, input holds /options.
  await sendAction(page, "/options");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("");
  await engine.release("options");
  await expect.poll(async () => {
    await askNow(page);
    return page.locator("#options-dock .options-notice").count();
  }, { timeout: 10_000 }).toBe(1);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#command-input")).toHaveValue("/options");
  await page.locator("#command-input").fill("");

  // 3. Options call works -> dock shows options with no failure, input stays empty.
  await sendAction(page, "/options");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#command-input")).toHaveValue("");
  await engine.release("options");
  await expect.poll(async () => {
    await askNow(page);
    return page.locator("#options-dock .option-item").count();
  }, { timeout: 10_000 }).toBe(2);
  await expect(page.locator("#options-dock .options-notice")).toHaveCount(0);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#command-input")).toHaveValue("");
});

async function tabOrderFrom(page: Page, startId: string, presses: number): Promise<string[]> {
  await page.evaluate((id) => document.getElementById(id)!.focus(), startId);
  const reached: string[] = [];
  for (let i = 0; i < presses; i += 1) {
    await page.keyboard.press("Tab");
    reached.push(await page.evaluate(() => document.activeElement?.id ?? ""));
  }
  return reached;
}

async function readInputSelection(page: Page): Promise<{ value: string; focused: boolean; start: number; end: number }> {
  return page.evaluate(() => {
    const input = document.getElementById("command-input") as HTMLInputElement;
    return {
      value: input.value,
      focused: document.activeElement === input,
      start: input.selectionStart ?? 0,
      end: input.selectionEnd ?? 0,
    };
  });
}

async function visibleSlotsOutsideNotice(page: Page): Promise<string[]> {
  return page.evaluate(() =>
    Array.from(document.querySelectorAll("[data-error-slot]"))
      .filter((el) => !el.closest("#notice") && !(el as HTMLElement).hidden && el.innerHTML.trim() !== "")
      .map((el) => el.getAttribute("data-error-slot") || ""),
  );
}

async function expectUnreachableOnly(page: Page): Promise<void> {
  await expect(page.locator("#failure-banner")).toBeVisible();
  await expect(page.locator("#failure-banner-unreachable")).toContainText("The engine is unreachable");
  await expect(page.locator("#notice")).toBeHidden();
  expect(await visibleSlotsOutsideNotice(page)).toEqual([]);
}

async function interceptScreen(page: Page, transform: (body: string, url: URL) => string): Promise<void> {
  await page.route("**/screen?*", async (route) => {
    try {
      const response = await route.fetch();
      const url = new URL(route.request().url());
      const body = transform(await response.text(), url);
      await route.fulfill({ response, body });
    } catch {
      // Teardown may stop the engine while a background screen request is in flight.
    }
  });
}

async function installTextCheckPreview(page: Page, opts: { times?: number; corrected?: string } = {}): Promise<void> {
  await page.route(
    "**/action/check",
    async (route) => {
      const params = new URLSearchParams(route.request().postData() ?? "");
      const original = params.get("command") ?? "";
      const corrected = opts.corrected ?? original.replace("casle", "castle");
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
    },
    opts.times ? { times: opts.times } : undefined,
  );
}

async function createSecondGame(page: Page, engine: Engine, displayName = "Second Game"): Promise<void> {
  const res = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: displayName,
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
