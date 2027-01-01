import type { Locator, Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import {
  askNow,
  bumpRevision,
  holdRoutes,
  holdScreenLoads,
  pollUntilContainText,
  pollUntilCount,
  pollUntilReady,
  pollUntilVisible,
  slowTheTimer,
  waitUntilEngineIdle,
} from "./support/screen";

const ENTRIES = "#story-log .log-entry[data-id]";

const NEW_GAME_FIELDS: Record<string, string> = {
  world_key: "death_flag",
  persona_key: "leon_blackwood",
  narrator_mode: "novel",
  narrative_perspective: "second",
  narrative_tense: "past",
  system_preset_id: "system_default",
  quantifier_preset_id: "quantifier_default",
  objective_check_preset_id: "objective_check_default",
  impersonate_preset_id: "impersonate_default",
  options_preset_id: "options_default",
  display_name: "Second Game",
};

function longDraft(label: string): string {
  return label + "\n" + Array.from({ length: 45 }, (_, i) => `${label} filler line ${i + 1}.`).join("\n");
}

async function sendRewriteRequest(page: Page, text: string): Promise<void> {
  const input = page.locator("#rewrite-request");
  await input.fill(text);
  await input.press("Enter");
}

async function scrollMetrics(part: Locator, target: Locator): Promise<{
  partTop: number;
  partBottom: number;
  targetTop: number;
  targetBottom: number;
  scrollTop: number;
  scrollHeight: number;
  clientHeight: number;
}> {
  const partBox = await part.evaluate((el) => {
    const r = el.getBoundingClientRect();
    return {
      top: r.top,
      bottom: r.bottom,
      scrollTop: el.scrollTop,
      scrollHeight: el.scrollHeight,
      clientHeight: el.clientHeight,
    };
  });
  const targetBox = await target.evaluate((el) => {
    const r = el.getBoundingClientRect();
    return { top: r.top, bottom: r.bottom };
  });
  return {
    partTop: partBox.top,
    partBottom: partBox.bottom,
    targetTop: targetBox.top,
    targetBottom: targetBox.bottom,
    scrollTop: partBox.scrollTop,
    scrollHeight: partBox.scrollHeight,
    clientHeight: partBox.clientHeight,
  };
}

// [docs/specs/browser_rewrite.md] SCENARIO: 1
test("the Rewrite control opens the panel in the place of the visual sidebar", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const sidebar = page.locator(".visual-sidebar");
  await expect(sidebar).toBeVisible();
  await expect(sidebar.locator(".character-portrait img").first()).toBeVisible();
  await expect(page.locator("#rewrite-panel")).toBeHidden();

  const lastEntry = page.locator(ENTRIES).last();
  const rawText = (await lastEntry.getAttribute("data-raw-text")) ?? "";
  await lastEntry.locator(".rewrite-btn").click();

  const panel = page.locator(".main-container > #rewrite-panel");
  await expect(panel).toBeVisible();
  await expect(panel.locator(".rewrite-body")).toBeVisible();
  await expect(sidebar).toBeHidden();
  await expect(panel.locator(".rewrite-current")).toHaveText(rawText);
  await expect(panel.locator(".rewrite-title")).toHaveText("Rewrite");
  await expect(page.locator("#rewrite-request")).toBeFocused();

  const logBox = await page.locator(".main-container > #story-log").boundingBox();
  const panelBox = await panel.boundingBox();
  expect(logBox).not.toBeNull();
  expect(panelBox).not.toBeNull();
  expect(panelBox!.x).toBeGreaterThanOrEqual(logBox!.x + logBox!.width - 2);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 2
test("the close control brings the visual sidebar back", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Draft one." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  await page.locator("#rewrite-panel .rewrite-close").click();
  await expect(page.locator("#rewrite-panel")).toBeHidden();
  await expect(page.locator(".visual-sidebar")).toBeVisible();
  await expect(page.locator(".visual-sidebar .character-portrait img").first()).toBeVisible();

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Shorter");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft one.");
});

// [docs/specs/browser_rewrite.md] SCENARIO: 3
test("the panel locks its controls while writing and keeps the new request and Draft in view", needsLayout, async ({ page, launch }) => {
  const firstDraft = longDraft("First draft");
  const secondDraft = longDraft("Second draft");
  const anotherSecondDraft = longDraft("Another second draft");
  const recoveredDraft = longDraft("Recovered draft");

  const engine = await launch({
    narration: [
      { text: firstDraft },
      { text: secondDraft, hold: true },
      { text: anotherSecondDraft, hold: true },
      { status: 500, body: "draft call failed" },
      { text: recoveredDraft, hold: true },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  const part = page.locator("#rewrite-panel .rewrite-scroll");
  const entries = page.locator("#rewrite-panel .rewrite-entry");
  const requestInput = page.locator("#rewrite-request");
  const sendButton = page.locator("#rewrite-send");

  await sendRewriteRequest(page, "First request");
  await pollUntilVisible(page, entries.nth(0).locator(".rewrite-draft"));
  await pollUntilReady(page);

  await expect.poll(() => part.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
  await part.evaluate((el) => {
    el.scrollTop = 0;
  });

  const heldRewrite = holdRoutes(page, "**/rewrite");
  await heldRewrite.start();
  await sendRewriteRequest(page, "Second request");
  await heldRewrite.waitForHeld();

  await expect(requestInput).toHaveValue("Second request");
  await expect(requestInput).toHaveJSProperty("readOnly", true);
  await expect(requestInput).toHaveAttribute("aria-disabled", "true");
  await expect(sendButton).toHaveAttribute("aria-disabled", "true");

  await heldRewrite.release();
  await pollUntilVisible(page, entries.nth(1).locator(".rewrite-pending"));

  await expect(requestInput).toHaveValue("");
  await expect(requestInput).toHaveJSProperty("readOnly", true);
  await expect(requestInput).toHaveAttribute("aria-disabled", "true");
  await expect(sendButton).toHaveAttribute("aria-disabled", "true");

  const useButtons = page.locator("#rewrite-panel .rewrite-use");
  const arrowButtons = page.locator("#rewrite-panel .rewrite-draft-arrow");
  await expect(useButtons.first()).toBeDisabled();
  for (const btn of await useButtons.all()) {
    await expect(btn).toBeDisabled();
  }
  for (const btn of await arrowButtons.all()) {
    await expect(btn).toBeDisabled();
  }
  await expect(page.locator("#rewrite-panel .rewrite-clear")).toBeDisabled();
  for (const btn of await page.locator("#rewrite-panel .rewrite-remove").all()) {
    await expect(btn).toBeDisabled();
  }

  const pendingReqMetrics = await scrollMetrics(part, entries.nth(1).locator(".rewrite-request"));
  const pendingLineMetrics = await scrollMetrics(part, entries.nth(1).locator(".rewrite-pending"));
  expect(pendingReqMetrics.targetTop).toBeGreaterThanOrEqual(pendingReqMetrics.partTop - 2);
  expect(pendingLineMetrics.targetBottom).toBeLessThanOrEqual(pendingLineMetrics.partBottom + 2);

  await engine.release("narration");
  await pollUntilVisible(page, entries.nth(1).locator(".rewrite-draft"));
  await pollUntilReady(page);

  await expect(requestInput).toHaveValue("");
  await expect(requestInput).toHaveJSProperty("readOnly", false);
  await expect(requestInput).toHaveAttribute("aria-disabled", "false");
  await expect(page.locator("#rewrite-panel .rewrite-clear")).toBeEnabled();
  for (const btn of await page.locator("#rewrite-panel .rewrite-remove").all()) {
    await expect(btn).toBeEnabled();
  }

  const draftReqMetrics = await scrollMetrics(part, entries.nth(1).locator(".rewrite-request"));
  const draftStartMetrics = await scrollMetrics(part, entries.nth(1).locator(".rewrite-draft"));
  expect(draftReqMetrics.targetTop).toBeGreaterThanOrEqual(draftReqMetrics.partTop - 2);
  expect(draftReqMetrics.targetTop).toBeLessThanOrEqual(draftReqMetrics.partTop + 36);
  expect(draftStartMetrics.targetTop).toBeGreaterThanOrEqual(draftStartMetrics.partTop);
  expect(draftStartMetrics.targetTop).toBeLessThan(draftStartMetrics.partBottom);

  await entries.nth(1).locator(".rewrite-draft-new").click();
  await pollUntilVisible(page, entries.nth(1).locator(".rewrite-pending"));

  await expect(arrowButtons.first()).toBeDisabled();
  for (const btn of await useButtons.all()) {
    await expect(btn).toBeDisabled();
  }
  for (const btn of await arrowButtons.all()) {
    await expect(btn).toBeDisabled();
  }

  const newPendingMetrics = await scrollMetrics(part, entries.nth(1).locator(".rewrite-pending"));
  expect(newPendingMetrics.targetTop).toBeGreaterThanOrEqual(newPendingMetrics.partTop - 2);
  expect(newPendingMetrics.targetBottom).toBeLessThanOrEqual(newPendingMetrics.partBottom + 2);

  await engine.release("narration");
  await pollUntilContainText(page, entries.nth(1).locator(".rewrite-draft-counter"), "2 / 2");
  await pollUntilReady(page);

  const altReqMetrics = await scrollMetrics(part, entries.nth(1).locator(".rewrite-request"));
  const altStartMetrics = await scrollMetrics(part, entries.nth(1).locator(".rewrite-draft"));
  expect(altReqMetrics.targetTop).toBeGreaterThanOrEqual(altReqMetrics.partTop - 2);
  expect(altReqMetrics.targetTop).toBeLessThanOrEqual(altReqMetrics.partTop + 36);
  expect(altStartMetrics.targetTop).toBeGreaterThanOrEqual(altStartMetrics.partTop);
  expect(altStartMetrics.targetTop).toBeLessThan(altStartMetrics.partBottom);

  const prevArrow = entries.nth(1).locator(".rewrite-draft-prev");
  await prevArrow.scrollIntoViewIfNeeded();
  const scrollBeforePrev = await part.evaluate((el) => el.scrollTop);
  await prevArrow.click();
  await pollUntilContainText(page, entries.nth(1).locator(".rewrite-draft-counter"), "1 / 2");
  expect(await part.evaluate((el) => el.scrollTop)).toBe(scrollBeforePrev);

  await bumpRevision(page, engine);
  await askNow(page);
  expect(await part.evaluate((el) => el.scrollTop)).toBe(scrollBeforePrev);

  await sendRewriteRequest(page, "Third request");
  await pollUntilVisible(page, entries.nth(2).locator(".rewrite-failed"));
  await pollUntilVisible(page, page.locator('#status-display [data-status="failed"]'));

  await entries.nth(2).locator(".rewrite-try-again").click();
  await pollUntilVisible(page, entries.nth(2).locator(".rewrite-pending"));

  const retryPendingMetrics = await scrollMetrics(part, entries.nth(2).locator(".rewrite-pending"));
  expect(retryPendingMetrics.targetTop).toBeGreaterThanOrEqual(retryPendingMetrics.partTop - 2);
  expect(retryPendingMetrics.targetBottom).toBeLessThanOrEqual(retryPendingMetrics.partBottom + 2);

  await engine.release("narration");
  await pollUntilVisible(page, entries.nth(2).locator(".rewrite-draft"));
  await pollUntilReady(page);

  const retryReqMetrics = await scrollMetrics(part, entries.nth(2).locator(".rewrite-request"));
  const retryDraftMetrics = await scrollMetrics(part, entries.nth(2).locator(".rewrite-draft"));
  expect(retryReqMetrics.targetTop).toBeGreaterThanOrEqual(retryReqMetrics.partTop - 2);
  expect(retryReqMetrics.targetTop).toBeLessThanOrEqual(retryReqMetrics.partTop + 36);
  expect(retryDraftMetrics.targetTop).toBeGreaterThanOrEqual(retryDraftMetrics.partTop);
  expect(retryDraftMetrics.targetTop).toBeLessThan(retryDraftMetrics.partBottom);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 4
test("a blank request cannot be sent", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  let rewriteRequests = 0;
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/rewrite") rewriteRequests += 1;
  });

  const input = page.locator("#rewrite-request");
  const send = page.locator("#rewrite-send");
  await input.fill("   ");
  await expect(send).toHaveAttribute("aria-disabled", "true");

  await input.press("Enter");
  await askNow(page);

  expect(rewriteRequests).toBe(0);
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(0);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 5
test("only the last Draft has the Draft arrows, and the right arrow of the newest Draft writes another", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Draft A." }, { text: "Draft B1." }, { text: "Draft B2." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  const entries = page.locator("#rewrite-panel .rewrite-entry");
  await sendRewriteRequest(page, "First request");
  await pollUntilCount(page, entries, 1);
  await pollUntilVisible(page, entries.nth(0).locator(".rewrite-draft"));
  await pollUntilReady(page);

  await sendRewriteRequest(page, "Second request");
  await pollUntilCount(page, entries, 2);
  await pollUntilVisible(page, entries.nth(1).locator(".rewrite-draft"));
  await pollUntilReady(page);

  await expect(entries.nth(0).locator(".rewrite-arrows")).toHaveCount(0);
  await expect(entries.nth(1).locator(".rewrite-arrows")).toHaveCount(1);
  await expect(entries.nth(1).locator(".rewrite-draft-counter")).toHaveText("1 / 1");
  await expect(entries.nth(1).locator(".rewrite-draft-text")).toHaveText("Draft B1.");

  await entries.nth(1).locator(".rewrite-draft-new").click();
  await pollUntilContainText(page, entries.nth(1).locator(".rewrite-draft-counter"), "2 / 2");
  await pollUntilReady(page);
  await expect(entries.nth(1).locator(".rewrite-draft-text")).toHaveText("Draft B2.");

  await entries.nth(1).locator(".rewrite-draft-prev").click();
  await pollUntilContainText(page, entries.nth(1).locator(".rewrite-draft-counter"), "1 / 2");
  await expect(entries.nth(1).locator(".rewrite-draft-text")).toHaveText("Draft B1.");
});

// [docs/specs/browser_rewrite.md] SCENARIO: 6
test("a Stop during a Draft Job ends it, and the panel says that no Draft was written", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Held draft.", delay_ms: 60_000 }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-pending"));

  await page.locator("#send-control #stop-btn").click();
  await pollUntilReady(page);

  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#rewrite-panel .rewrite-failed")).toContainText("No Draft was written.");
  await expect(page.locator("#rewrite-request")).toHaveJSProperty("readOnly", false);
  await expect(page.locator("#rewrite-request")).toHaveAttribute("aria-disabled", "false");
});

// [docs/specs/browser_rewrite.md] SCENARIO: 7
test("a failed Draft Job shows its failure line, and Try again writes a Draft for the same request", async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { status: 500, body: "model failed" },
      { text: "Recovered draft." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator('#status-display [data-status="failed"]'));
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-failed"));

  await expect(page.locator('#status-display [data-status="failed"]')).toBeVisible();
  await expect(page.locator("#status-display .error-disclosure-text")).not.toHaveText("");
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Shorter");
  await expect(page.locator("#rewrite-panel .rewrite-failed")).toContainText("No Draft was written.");

  await page.locator("#rewrite-panel .rewrite-try-again").click();
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Shorter");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Recovered draft.");
  await expect(page.locator("#rewrite-panel .rewrite-failed")).toHaveCount(0);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 8
test("each control of the panel shows its refusal in the panel, and the chat stays", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "Draft one." },
      { text: "Draft two." },
      { text: "Later action narration." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "First");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  await page.locator("#rewrite-panel .rewrite-draft-new").click();
  await pollUntilContainText(page, page.locator("#rewrite-panel .rewrite-draft-counter"), "2 / 2");
  await pollUntilReady(page);

  const requestInput = page.locator("#rewrite-request");
  await requestInput.fill("Shorter");

  const game = await gameOf(page);
  const actionRes = await page.request.post(engine.url + "/action", {
    headers: { "X-Chronicler-Game": game },
    form: { command: "look around" },
  });
  expect(actionRes.ok()).toBe(true);
  await waitUntilEngineIdle(page, engine);

  const slot = page.locator("#rewrite-panel .rewrite-refusal");
  const controls: Array<{ act: () => Promise<void>; line: string }> = [
    {
      act: () => requestInput.press("Enter"),
      line: "The last Message changed, so the Draft was not started.",
    },
    {
      act: () => page.locator("#rewrite-panel .rewrite-draft-new").click(),
      line: "The last Message changed, so the Draft was not started.",
    },
    {
      act: () => page.locator("#rewrite-panel .rewrite-draft-prev").click(),
      line: "The last Message changed, so the Draft was not shown.",
    },
    {
      act: () => page.locator("#rewrite-panel .rewrite-use").click(),
      line: "The last Message changed, so the Draft was not used.",
    },
    {
      act: () => page.locator("#rewrite-panel .rewrite-clear").click(),
      line: "The last Message changed, so the request was not removed.",
    },
    {
      act: () => page.locator("#rewrite-panel .rewrite-remove").first().click(),
      line: "The last Message changed, so the request was not removed.",
    },
  ];

  for (const row of controls) {
    await row.act();
    await expect(slot).toBeVisible();
    await expect(slot.locator(".error-disclosure-text")).toHaveText(row.line);
    await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("First");
    await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft two.");
    await expect(page.locator("#rewrite-panel .rewrite-draft-counter")).toHaveText("2 / 2");
    await expect(requestInput).toHaveValue("Shorter");
  }

  await expect(page.locator(ENTRIES).first().locator(".swipe-counter")).toHaveCount(0);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 9
test("each Draft shows plain text by default, and Show changes highlights what changed", async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "The old wooden door opens slowly." },
      { text: "The heavy iron door opens quickly." },
      { text: "The heavy brass door creaks loudly." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  const drafts = page.locator("#rewrite-panel .rewrite-draft");
  await sendRewriteRequest(page, "Change door");
  await pollUntilCount(page, drafts, 1);
  await pollUntilReady(page);

  await sendRewriteRequest(page, "Make it creak");
  await pollUntilCount(page, drafts, 2);
  await pollUntilReady(page);

  const first = drafts.nth(0);
  const second = drafts.nth(1);
  await expect(first.locator(".rewrite-draft-text")).toBeVisible();
  await expect(first.locator(".rewrite-changes")).toBeHidden();
  await expect(second.locator(".rewrite-draft-text")).toBeVisible();
  await expect(second.locator(".rewrite-changes")).toBeHidden();

  await first.locator(".rewrite-diff-toggle").click();
  await expect(first.locator(".rewrite-draft-text")).toBeHidden();
  await expect(first.locator(".rewrite-changes")).toBeVisible();
  await expect(first.locator(".rewrite-changes del").first()).toBeVisible();
  await expect(first.locator(".rewrite-changes ins").first()).toBeVisible();
  await expect(first.locator(".rewrite-changes")).toContainText("old wooden");
  await expect(first.locator(".rewrite-changes")).toContainText("heavy iron");
  await expect(second.locator(".rewrite-draft-text")).toBeVisible();
  await expect(second.locator(".rewrite-changes")).toBeHidden();

  await second.locator(".rewrite-diff-toggle").click();
  await expect(second.locator(".rewrite-draft-text")).toBeHidden();
  await expect(second.locator(".rewrite-changes")).toBeVisible();
  await expect(second.locator(".rewrite-changes del").first()).toBeVisible();
  await expect(second.locator(".rewrite-changes ins").first()).toBeVisible();
  await expect(second.locator(".rewrite-changes")).toContainText("iron");
  await expect(second.locator(".rewrite-changes")).toContainText("brass");

  await first.locator(".rewrite-diff-toggle").click();
  await expect(first.locator(".rewrite-draft-text")).toBeVisible();
  await expect(first.locator(".rewrite-changes")).toBeHidden();
});

// [docs/specs/browser_rewrite.md] SCENARIO: 10
test("Use this makes the Draft the active Swipe, and the panel stays open on the new Swipe", async ({ page, launch }) => {
  const validQuantifier = JSON.stringify({ characters_present: [], movement: { destination: null } });
  const engine = await launch({
    narration: [
      { text: "Original narration." },
      { text: "Rewritten narration." },
    ],
    quantifier: [
      { text: validQuantifier },
      { text: validQuantifier, hold: true },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "Make it vivid");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  await page.locator("#rewrite-panel .rewrite-use").click();
  await pollUntilContainText(page, page.locator("#status-display"), "Quantifying…");

  const lastEntry = page.locator(ENTRIES).last();
  await expect(lastEntry.locator(".text")).toContainText("Rewritten narration.");
  await expect(lastEntry.locator(".swipe-counter")).toHaveText("2 / 2");

  await engine.release("quantifier");
  await pollUntilReady(page);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite · Swipe 2 of 2");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("Rewritten narration.");
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(0);
  await expect(page.locator("#rewrite-panel .rewrite-draft")).toHaveCount(0);
  await expect(page.locator("#rewrite-panel .rewrite-clear")).toBeHidden();

  await lastEntry.locator('.swipe-controls .swipe-btn[title="Previous swipe"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "1 / 2");
  await pollUntilContainText(page, page.locator("#rewrite-panel .rewrite-title"), "Rewrite · Swipe 1 of 2");
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Make it vivid");
  await expect(page.locator("#rewrite-panel .rewrite-draft.rewrite-used")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-use")).toHaveCount(0);
  await expect(page.locator("#rewrite-panel .rewrite-clear")).toBeVisible();
});

// [docs/specs/browser_rewrite.md] SCENARIO: 11
test("a Retry, a Swipe switch or an edit keeps the panel on each Swipe's own chat", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "First narration." },
      { text: "Second narration." },
      { text: "Draft one." },
      { text: "Retry text." },
      { text: "Darker after retry." },
      { text: "Darker after edit." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  const lastEntry = page.locator(ENTRIES).last();
  await lastEntry.locator('.swipe-controls .swipe-btn[title="Retry"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "2 / 2");
  await pollUntilReady(page);

  await lastEntry.locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite · Swipe 2 of 2");

  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  await lastEntry.locator('.swipe-controls .swipe-btn[title="Retry"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "3 / 3");
  await pollUntilReady(page);
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite · Swipe 3 of 3");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("Retry text.");
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(0);

  await sendRewriteRequest(page, "Darker");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Darker after retry.");
  await expect(page.locator("#rewrite-panel .rewrite-refusal")).toBeHidden();

  await lastEntry.locator('.swipe-controls .swipe-btn[title="Previous swipe"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "2 / 3");
  await pollUntilContainText(page, page.locator("#rewrite-panel .rewrite-title"), "Rewrite · Swipe 2 of 3");
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Shorter");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft one.");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("Second narration.");

  await lastEntry.locator('.swipe-controls .swipe-btn[title="Previous swipe"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "1 / 3");
  await pollUntilContainText(page, page.locator("#rewrite-panel .rewrite-title"), "Rewrite · Swipe 1 of 3");
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(0);
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("First narration.");

  await lastEntry.locator(".edit-btn").click();
  await page.locator("#edit-textarea").fill("Edited text.");
  await lastEntry.locator(".save-btn").click();
  await pollUntilContainText(page, lastEntry.locator(".text"), "Edited text.");
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite · Swipe 1 of 3");
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(0);
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("Edited text.");

  await sendRewriteRequest(page, "Darker");
  await pollUntilCount(page, page.locator("#rewrite-panel .rewrite-entry"), 1);
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Darker after edit.");
  await expect(page.locator("#rewrite-panel .rewrite-refusal")).toBeHidden();
});

// [docs/specs/browser_rewrite.md] SCENARIO: 12
test("an Action leaves the panel open on the old Message, and its next request is refused", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Draft one." }, { text: "Later narration." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "First");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  await sendAction(page, "look around");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("First");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft one.");
  await expect(page.locator("#rewrite-request")).toBeEnabled();
  await expect(page.locator("#rewrite-panel .rewrite-use")).toBeEnabled();

  await sendRewriteRequest(page, "Shorter");
  const slot = page.locator("#rewrite-panel .rewrite-refusal");
  await expect(slot).toBeVisible();
  await expect(slot.locator(".error-disclosure-text")).toHaveText("The last Message changed, so the Draft was not started.");
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(1);
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("First");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft one.");
});

// [docs/specs/browser_rewrite.md] SCENARIO: 13
test("after a delete of the Message, the panel moves to the last Message of the story", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Second narration." }, { text: "Draft one." }, { text: "Draft for the new last Message." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  const lastEntry = page.locator(ENTRIES).last();
  await lastEntry.locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);
  await page.locator("#rewrite-request").fill("Keep this");

  await acceptDialogs(page, { once: true });
  await lastEntry.locator(".delete-btn").click();
  await pollUntilCount(page, page.locator(ENTRIES), 2);
  const newLast = page.locator(ENTRIES).last();
  const newLastId = await newLast.getAttribute("data-id");
  await pollUntilCount(page, page.locator("#rewrite-panel .rewrite-request"), 0);

  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toHaveAttribute("data-message", newLastId ?? "");
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("look");
  await expect(page.locator("#rewrite-request")).toHaveValue("Keep this");
  await expect(page.locator("#rewrite-panel .rewrite-composer")).toBeVisible();
  await expect(page.locator(".visual-sidebar")).toBeHidden();
  await page.locator("#rewrite-request").press("Enter");
  await pollUntilContainText(page, page.locator("#rewrite-panel .rewrite-draft-text"), "Draft for the new last Message.");
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Keep this");
  await pollUntilReady(page);

  await page.locator("#rewrite-panel .rewrite-close").click();
  await expect(page.locator("#rewrite-panel")).toBeHidden();
  await expect(page.locator(".visual-sidebar")).toBeVisible();
});

// [docs/specs/browser_rewrite.md] SCENARIO: 14
test("a reload closes the panel, and the Rewrite control shows the stored chat", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Draft one." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  await page.reload();
  await waitForScreen(page);

  await expect(page.locator("#rewrite-panel")).toBeHidden();
  await expect(page.locator(".visual-sidebar")).toBeVisible();

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Shorter");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft one.");
});

async function readLogView(page: Page) {
  return page.evaluate(
    (entries) =>
      new Promise<{ width: number; height: number; bottomGap: number; entryBottomGap: number }>((resolve) =>
        requestAnimationFrame(() =>
          requestAnimationFrame(() => {
            const log = document.getElementById("story-log")!;
            const all = log.querySelectorAll(entries);
            const entry = all[all.length - 1].getBoundingClientRect();
            resolve({
              width: log.clientWidth,
              height: log.clientHeight,
              bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
              entryBottomGap: entry.bottom - log.getBoundingClientRect().bottom,
            });
          }),
        ),
      ),
    ENTRIES,
  );
}

// [docs/specs/browser_rewrite.md] SCENARIO: 15
test("opening the panel keeps the end of the Message being rewritten in view", needsLayout, async ({ page, launch }) => {
  const paragraph = "A paragraph of the last Narration, long enough to fill several lines of the story log when it is narrow.";
  const narration = Array.from({ length: 20 }, (_, i) => `Paragraph ${i + 1}. ${paragraph}`).join("\n\n");
  const engine = await launch({ narration: [{ text: narration }] });
  await openDashboard(page, engine);
  await sendAction(page, "look");
  await expect(page.locator("#story-log")).toContainText("Paragraph 20.");
  await pollUntilReady(page);
  await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    log.scrollTop = log.scrollHeight;
  });
  const before = await readLogView(page);
  expect(before.bottomGap, "the log starts at its bottom").toBeLessThanOrEqual(1);
  expect(before.entryBottomGap, "the end of the last Message is in view").toBeLessThanOrEqual(1);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  const after = await readLogView(page);
  expect(after.width, "the panel narrows the log").toBeLessThan(before.width);
  expect(after.bottomGap, "the log stays at its bottom").toBeLessThanOrEqual(1);
  expect(after.entryBottomGap, "the end of the Message stays in view").toBeLessThanOrEqual(1);
  expect(after.entryBottomGap).toBeGreaterThan(-after.height);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 16
test("the header names the active Swipe, shows Clear chat only with requests, and stays on one line at 1280, 768 and 375 px", needsLayout, async ({ context, launch }) => {
  test.setTimeout(60_000);
  await test.step("active Swipe title and Clear chat visibility", async () => {
    const page = await context.newPage();
    try {
      const validQuantifier = JSON.stringify({ characters_present: [], movement: { destination: null } });
      const engine = await launch({
        narration: [
          { text: "Original narration." },
          { text: "Draft one." },
        ],
        quantifier: [{ text: validQuantifier }],
      });
      await slowTheTimer(page);
      await openDashboard(page, engine);

      await sendAction(page, "look");
      await pollUntilCount(page, page.locator(ENTRIES), 3);
      await pollUntilReady(page);

      const lastEntry = page.locator(ENTRIES).last();
      await lastEntry.locator(".rewrite-btn").click();
      await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
      await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite");
      await expect(page.locator("#rewrite-panel .rewrite-clear")).toHaveCount(0);

      await sendRewriteRequest(page, "Shorter");
      await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
      await pollUntilReady(page);
      await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite");
      await expect(page.locator("#rewrite-panel .rewrite-clear")).toBeVisible();

      await page.locator("#rewrite-panel .rewrite-use").click();
      await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "2 / 2");
      await pollUntilReady(page);
      await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite · Swipe 2 of 2");
      await expect(page.locator("#rewrite-panel .rewrite-clear")).toHaveCount(0);

      await lastEntry.locator('.swipe-controls .swipe-btn[title="Previous swipe"]').click();
      await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "1 / 2");
      await pollUntilContainText(page, page.locator("#rewrite-panel .rewrite-title"), "Rewrite · Swipe 1 of 2");
      await expect(page.locator("#rewrite-panel .rewrite-clear")).toBeVisible();
      await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Shorter");
    } finally {
      await page.close();
    }
  });

  await test.step("one-line header and control targets at 1280, 768 and 375 px", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({ narration: [{ text: "Draft one." }] });
      await slowTheTimer(page);
      await openDashboard(page, engine);

      await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
      await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
      await sendRewriteRequest(page, "Shorter");
      await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
      await pollUntilReady(page);

      for (const width of [1280, 768, 375]) {
        await page.setViewportSize({ width, height: 800 });
        await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(width);
        const look = await page.evaluate(() => {
          const title = document.querySelector("#rewrite-panel .rewrite-title")!;
          const clear = document.querySelector("#rewrite-panel .rewrite-clear")!;
          const close = document.querySelector("#rewrite-panel .rewrite-close")!;
          const header = document.querySelector("#rewrite-panel .rewrite-header")!;
          const current = document.querySelector("#rewrite-panel .rewrite-current")!;
          const remove = document.querySelector("#rewrite-panel .rewrite-remove")!;
          const panel = document.getElementById("rewrite-panel")!;
          title.textContent = "Rewrite · Swipe 2 of 3";
          const box = (el: Element) => el.getBoundingClientRect();
          const probe = (token: string, property: "color" | "backgroundColor") => {
            const span = document.createElement("span");
            span.style.setProperty(property === "color" ? "color" : "background-color", `var(${token})`);
            document.body.appendChild(span);
            const value = getComputedStyle(span)[property];
            span.remove();
            return value;
          };
          const clearStyle = getComputedStyle(clear);
          return {
            header: box(header).toJSON(),
            title: box(title).toJSON(),
            clear: box(clear).toJSON(),
            close: box(close).toJSON(),
            current: box(current).toJSON(),
            remove: box(remove).toJSON(),
            panel: box(panel).toJSON(),
            clearBackground: clearStyle.backgroundColor,
            clearColor: clearStyle.color,
            clearBorderColor: clearStyle.borderTopColor,
            orangeTint: probe("--color-tint-orange", "backgroundColor"),
            orangeAccent: probe("--color-accent-orange", "color"),
            overflow: document.body.scrollWidth > document.documentElement.clientWidth,
          };
        });
        expect(look.overflow, `${width}px has no horizontal overflow`).toBe(false);
        expect(look.header.height, `${width}px header is one row`).toBeLessThanOrEqual(50);
        for (const item of [look.title, look.clear, look.close]) {
          expect(item.top, `${width}px controls share a row`).toBeGreaterThanOrEqual(look.header.top);
          expect(item.bottom, `${width}px controls share a row`).toBeLessThanOrEqual(look.header.bottom + 0.5);
          expect(item.left, `${width}px controls stay inside`).toBeGreaterThanOrEqual(look.header.left);
          expect(item.right, `${width}px controls stay inside`).toBeLessThanOrEqual(look.header.right + 0.5);
        }
        expect(look.title.left, `${width}px title lines up with the chat`).toBeCloseTo(look.current.left, 0);
        expect(look.clear.height, `${width}px Clear chat height`).toBeCloseTo(28, 1);
        expect(look.clearBackground, `${width}px Clear chat background`).toBe(look.orangeTint);
        expect(look.clearColor, `${width}px Clear chat text`).toBe(look.orangeAccent);
        expect(look.clearBorderColor, `${width}px Clear chat border`).toBe(look.orangeAccent);
        for (const target of [look.clear, look.close, look.remove]) {
          expect(target.height, `${width}px target height`).toBeGreaterThanOrEqual(28);
          expect(target.width, `${width}px target width`).toBeGreaterThanOrEqual(28);
        }
        expect(look.title.right, `${width}px title stays before Clear chat`).toBeLessThanOrEqual(look.clear.left);
        expect(look.clear.right, `${width}px Clear chat stays before Close`).toBeLessThanOrEqual(look.close.left);
      }
    } finally {
      await page.close();
    }
  });
});

// [docs/specs/browser_rewrite.md] SCENARIO: 17
test("Clear chat and the remove control act at once on the active Swipe's chat", async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "Draft one." },
      { text: "Draft two." },
      { text: "Draft three." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  const entries = page.locator("#rewrite-panel .rewrite-entry");
  for (const [index, request] of ["First", "Second", "Third"].entries()) {
    await sendRewriteRequest(page, request);
    await pollUntilCount(page, entries, index + 1);
    await pollUntilVisible(page, entries.nth(index).locator(".rewrite-draft"));
    await pollUntilReady(page);
  }
  const entriesBefore = await page.locator(ENTRIES).count();

  const removes = page.locator("#rewrite-panel .rewrite-remove");
  await expect(removes).toHaveCount(3);
  for (const remove of await removes.all()) {
    await expect(remove).toHaveAttribute("aria-label", "Remove this request and everything after it");
  }

  await entries.filter({ hasText: "Second" }).locator(".rewrite-remove").click();
  await pollUntilCount(page, entries, 1);
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("First");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft one.");
  await expect(page.locator(ENTRIES)).toHaveCount(entriesBefore);
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite");
  await expect(page.locator("#rewrite-request")).toBeFocused();

  await page.locator("#rewrite-panel .rewrite-diff-toggle").focus();
  await page.locator("#rewrite-panel .rewrite-clear").click();
  await pollUntilCount(page, entries, 0);
  await expect(page.locator("#rewrite-panel .rewrite-clear")).toHaveCount(0);
  await expect(page.locator("#rewrite-request")).toBeFocused();
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite");
  await expect(page.locator(ENTRIES)).toHaveCount(entriesBefore);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 18
test("every Draft has a label and shows its full text", needsLayout, async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: longDraft("Long first") },
      { text: "Brief." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  const entries = page.locator("#rewrite-panel .rewrite-entry");
  await sendRewriteRequest(page, "First");
  await pollUntilCount(page, entries, 1);
  await pollUntilVisible(page, entries.nth(0).locator(".rewrite-draft"));
  await pollUntilReady(page);
  await sendRewriteRequest(page, "Second");
  await pollUntilCount(page, entries, 2);
  await pollUntilVisible(page, entries.nth(1).locator(".rewrite-draft"));
  await pollUntilReady(page);

  const labels = page.locator("#rewrite-panel .rewrite-draft-label");
  await expect(labels).toHaveCount(2);
  await expect(labels.nth(0)).toHaveText("Draft");
  await expect(labels.nth(1)).toHaveText("Draft");

  const texts = page.locator("#rewrite-panel .rewrite-draft-text");
  await expect(texts.nth(0)).toContainText("Long first filler line 45.");
  await expect(texts.nth(1)).toHaveText("Brief.");
  for (const text of await texts.all()) {
    expect(await text.evaluate((el) => el.scrollHeight <= el.clientHeight + 1)).toBe(true);
  }

  for (let i = 0; i < 2; i += 1) {
    const request = (await entries.nth(i).locator(".rewrite-request-row").boundingBox())!;
    const draft = (await entries.nth(i).locator(".rewrite-draft").boundingBox())!;
    expect(request.x + request.width, "the request stands at the right side").toBeGreaterThan(draft.x + draft.width);
    expect(draft.x, "the Draft stands at the left side").toBeLessThan(request.x);
  }

  const colors = await page.evaluate(() => {
    const root = document.getElementById("rewrite-panel")!;
    const probeColor = (token: string) => {
      const span = document.createElement("span");
      span.style.color = `var(${token})`;
      document.body.appendChild(span);
      const value = getComputedStyle(span).color;
      span.remove();
      return value;
    };
    const label = root.querySelector<HTMLElement>(".rewrite-draft-label")!;
    const use = root.querySelector<HTMLElement>(".rewrite-use")!;
    const useStyle = getComputedStyle(use);
    return {
      labelColor: getComputedStyle(label).color,
      green: probeColor("--color-accent-green-bright"),
      useColor: useStyle.color,
      useBorder: useStyle.borderTopColor,
      ok: probeColor("--color-accent-ok"),
    };
  });
  expect(colors.labelColor).toBe(colors.green);
  expect(colors.useColor).toBe(colors.ok);
  expect(colors.useBorder).toBe(colors.ok);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 19
test("after Use this and after a swipe switch, the panel shows the top of the new Swipe", needsLayout, async ({ page, launch }) => {
  const validQuantifier = JSON.stringify({ characters_present: [], movement: { destination: null } });
  const narration = Array.from({ length: 12 }, (_, i) => `Paragraph ${i + 1} of the long narration.`).join("\n\n");
  const engine = await launch({
    narration: [
      { text: narration },
      { text: longDraft("Drafted narration") },
    ],
    quantifier: [{ text: validQuantifier }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  const lastEntry = page.locator(ENTRIES).last();
  await lastEntry.locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await sendRewriteRequest(page, "Make it long");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  const scroller = page.locator("#rewrite-panel .rewrite-scroll");
  await expect.poll(() => scroller.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(true);
  const use = page.locator("#rewrite-panel .rewrite-use");
  await use.scrollIntoViewIfNeeded();
  expect(await scroller.evaluate((el) => el.scrollTop)).toBeGreaterThan(0);
  await use.click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "2 / 2");
  await pollUntilReady(page);
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(0);
  await expect.poll(() => scroller.evaluate((el) => el.scrollTop)).toBe(0);

  await lastEntry.locator('.swipe-controls .swipe-btn[title="Previous swipe"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "1 / 2");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await expect.poll(() => scroller.evaluate((el) => el.scrollTop)).toBe(0);
  const usedColors = await page.evaluate(() => {
    const span = document.createElement("span");
    span.style.color = "var(--color-accent-green-bright)";
    document.body.appendChild(span);
    const green = getComputedStyle(span).color;
    span.remove();
    const usedLabel = document.querySelector<HTMLElement>("#rewrite-panel .rewrite-used-label")!;
    return { usedLabelColor: getComputedStyle(usedLabel).color, green };
  });
  expect(usedColors.usedLabelColor).toBe(usedColors.green);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 20
test("after a Reset, the panel moves to the opening Narration of the new Game", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Narration before reset." }, { text: "Draft before reset." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);
  const oldTarget = await page.locator("#rewrite-panel .rewrite-body").getAttribute("data-message");

  const oldGame = await gameOf(page);
  await acceptDialogs(page);
  await page.locator('[data-tab="games"]').click();
  await page.locator(".game-item.active .btn-reset-small").click();
  await expect.poll(() => gameOf(page)).not.toBe(oldGame);
  await page.locator('[data-tab="game"]').click();

  await pollUntilCount(page, page.locator(ENTRIES), 1);
  await pollUntilCount(page, page.locator("#rewrite-panel .rewrite-entry"), 0);
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  const newTarget = await page.locator("#rewrite-panel .rewrite-body").getAttribute("data-message");
  expect(newTarget).not.toBe(oldTarget);
  await expect(page.locator("#rewrite-panel .rewrite-body")).toHaveAttribute(
    "data-message",
    (await page.locator(ENTRIES).last().getAttribute("data-id")) ?? "",
  );
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite");
  await expect(page.locator("#rewrite-panel .rewrite-clear")).toHaveCount(0);
  const openingText = (await page.locator(ENTRIES).last().getAttribute("data-raw-text")) ?? "";
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText(openingText);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 21
test("after a Game switch, the panel shows the last Message of the active Game", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Narration A." }, { text: "Draft A." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const gameA = await gameOf(page);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);
  const targetA = await page.locator("#rewrite-panel .rewrite-body").getAttribute("data-message");

  await page.locator("#rewrite-request").fill("Typed for Game A");
  await page.locator('[data-tab="games"]').click();
  await page.locator("#game-new-open").click();
  await expect(page.locator("#edit-dialog .game-settings-form form")).toBeVisible();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await page.locator('[data-tab="game"]').click();
  await pollUntilCount(page, page.locator("#rewrite-panel .rewrite-entry"), 0);
  await expect(page.locator("#rewrite-request")).toHaveValue("");
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  const targetB = await page.locator("#rewrite-panel .rewrite-body").getAttribute("data-message");
  expect(targetB).not.toBe(targetA);
  await expect(page.locator("#rewrite-panel .rewrite-title")).toHaveText("Rewrite");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText(
    (await page.locator(ENTRIES).last().getAttribute("data-raw-text")) ?? "",
  );

  await page.locator('[data-tab="games"]').click();
  await page.locator(`.games-list button[hx-post="/games/${gameA}/switch"]`).click();
  await page.locator('[data-tab="game"]').click();
  await pollUntilCount(page, page.locator("#rewrite-panel .rewrite-entry"), 1);
  await expect(page.locator("#rewrite-panel .rewrite-body")).toHaveAttribute("data-message", targetA ?? "");
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("Shorter");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft A.");
});

// [docs/specs/browser_rewrite.md] SCENARIO: 22
test("with no active Game, the panel closes", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();

  await page.route("**/screen?*", async (route) => {
    const response = await route.fetch();
    const body = (await response.text()).replace(
      /<template data-part="rewrite-panel">[\s\S]*?<\/template>/,
      '<template data-part="rewrite-panel"></template>',
    );
    await route.fulfill({ response, body });
  });
  await bumpRevision(page, engine);
  await askNow(page);

  await expect(page.locator("#rewrite-panel")).toBeHidden();
  await expect(page.locator(".visual-sidebar")).toBeVisible();
});

// [docs/specs/browser_rewrite.md] SCENARIO: 23
test("a slow answer for the old Message does not overwrite the panel after it opens another Message", async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "Old narration." },
      { text: "Old draft." },
      { text: "New narration." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await sendRewriteRequest(page, "Shorter");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);
  const oldId = await page.locator(ENTRIES).last().getAttribute("data-id");

  await sendAction(page, "wait");
  await pollUntilCount(page, page.locator(ENTRIES), 5);
  await pollUntilReady(page);
  const newId = await page.locator(ENTRIES).last().getAttribute("data-id");

  let releaseOld!: () => void;
  let releaseNew!: () => void;
  const oldGate = new Promise<void>((resolve) => {
    releaseOld = resolve;
  });
  const newGate = new Promise<void>((resolve) => {
    releaseNew = resolve;
  });
  const seen = { old: false, new: false };
  await page.route("**/screen?*", async (route) => {
    const url = new URL(route.request().url());
    const message = url.searchParams.get("rewrite_message");
    if (message === oldId) {
      seen.old = true;
      await oldGate;
    } else if (message === newId) {
      seen.new = true;
      await newGate;
    }
    await route.continue();
  });

  await bumpRevision(page, engine);
  const oldLoad = page.evaluate(() => (window as unknown as { askNow(): Promise<void> }).askNow());
  await expect.poll(() => seen.old).toBe(true);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  releaseOld();
  await oldLoad;
  await expect.poll(() => seen.new).toBe(true);
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveCount(0);

  releaseNew();
  await pollUntilContainText(page, page.locator("#rewrite-panel .rewrite-current"), "New narration.");
  await expect(page.locator("#rewrite-panel .rewrite-body")).toHaveAttribute("data-message", newId ?? "");
  await expect(page.locator("#rewrite-panel .rewrite-entry")).toHaveCount(0);
});

// [docs/specs/browser_rewrite.md] SCENARIO: 26
test("an old load that started with the panel closed does not hide the panel's new load", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const lastId = await page.locator(ENTRIES).last().getAttribute("data-id");

  let releaseOld!: () => void;
  let releaseNew!: () => void;
  const oldGate = new Promise<void>((resolve) => {
    releaseOld = resolve;
  });
  const newGate = new Promise<void>((resolve) => {
    releaseNew = resolve;
  });
  const seen = { old: false, new: false };
  await page.route("**/screen?*", async (route) => {
    const url = new URL(route.request().url());
    const message = url.searchParams.get("rewrite_message");
    if (message === null) {
      seen.old = true;
      await oldGate;
    } else if (message === lastId) {
      seen.new = true;
      await newGate;
    }
    await route.continue();
  });

  await bumpRevision(page, engine);
  const oldLoad = page.evaluate(() => (window as unknown as { askNow(): Promise<void> }).askNow());
  await expect.poll(() => seen.old).toBe(true);

  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  releaseOld();
  await oldLoad;
  await expect.poll(() => seen.new).toBe(true);

  releaseNew();
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-body"));
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText(
    (await page.locator(ENTRIES).last().getAttribute("data-raw-text")) ?? "",
  );
});

// [docs/specs/browser_rewrite.md] SCENARIO: 24
test("close stays available while the panel loads and after a failed screen load", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const loads = holdScreenLoads(page);
  await loads.start();
  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await loads.waitForHeld();
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-close")).toBeVisible();

  await page.locator("#rewrite-panel .rewrite-close").click();
  await expect(page.locator("#rewrite-panel")).toBeHidden();
  await expect(page.locator(".visual-sidebar")).toBeVisible();
  await loads.release();
  await page.waitForFunction(() => !document.documentElement.hasAttribute("data-screen-busy"));

  await page.route("**/screen?*", (route) => route.fulfill({ status: 500, body: "read failed" }), { times: 1 });
  await page.locator(ENTRIES).last().locator(".rewrite-btn").click();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-close")).toBeVisible();
  await page.locator("#rewrite-panel .rewrite-close").click();
  await expect(page.locator("#rewrite-panel")).toBeHidden();
});

// [docs/specs/browser_rewrite.md] SCENARIO: 25
test("Clear chat on an old page removes nothing from the chat of another Swipe", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Draft one." }, { text: "Second Swipe." }, { text: "Draft two." }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const last = page.locator(ENTRIES).last();
  const requests = page.locator("#rewrite-panel .rewrite-request");
  await last.locator(".rewrite-btn").click();
  await expect(page.locator("#rewrite-panel .rewrite-body")).toBeVisible();
  await sendRewriteRequest(page, "First Swipe request");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);
  await last.locator('.swipe-controls .swipe-btn[title="Retry"]').click();
  await pollUntilCount(page, requests, 0);
  await pollUntilReady(page);
  await sendRewriteRequest(page, "Second Swipe request");
  await pollUntilVisible(page, page.locator("#rewrite-panel .rewrite-draft"));
  await pollUntilReady(page);

  const switched = await page.request.post(`${engine.url}/message/${await last.getAttribute("data-id")}/swipe/0`, {
    headers: { "X-Chronicler-Game": await gameOf(page) },
  });
  expect(switched.ok(), await switched.text()).toBe(true);
  await expect(requests).toHaveText("Second Swipe request");
  await page.locator("#rewrite-panel .rewrite-clear").click();
  await expect(page.locator("#rewrite-panel .rewrite-refusal .error-disclosure-text")).toHaveText(
    "The request was not removed: Request not found.",
  );
  await expect(requests).toHaveText("First Swipe request");
});
