import type { Locator, Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import {
  askNow,
  bumpRevision,
  holdRoutes,
  pollUntilContainText,
  pollUntilCount,
  pollUntilReady,
  pollUntilVisible,
  slowTheTimer,
  waitUntilEngineIdle,
} from "./support/screen";

const ENTRIES = "#story-log .log-entry[data-id]";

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
  await expect(page.locator("#rewrite-request")).toBeFocused();

  const logBox = await page.locator(".main-container > #story-log").boundingBox();
  const panelBox = await panel.boundingBox();
  expect(logBox).not.toBeNull();
  expect(panelBox).not.toBeNull();
  expect(panelBox!.x).toBeGreaterThanOrEqual(logBox!.x + logBox!.width - 2);
});

// Real clicks: Close of the Rewrite panel.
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

  const part = page.locator('[data-part="rewrite-panel"]');
  const turns = page.locator("#rewrite-panel .rewrite-turn");
  const requestInput = page.locator("#rewrite-request");
  const sendButton = page.locator("#rewrite-send");

  await sendRewriteRequest(page, "First request");
  await pollUntilVisible(page, turns.nth(0).locator(".rewrite-draft"));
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
  await pollUntilVisible(page, turns.nth(1).locator(".rewrite-pending"));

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

  const pendingReqMetrics = await scrollMetrics(part, turns.nth(1).locator(".rewrite-request"));
  const pendingLineMetrics = await scrollMetrics(part, turns.nth(1).locator(".rewrite-pending"));
  expect(pendingReqMetrics.targetTop).toBeGreaterThanOrEqual(pendingReqMetrics.partTop - 2);
  expect(pendingLineMetrics.targetBottom).toBeLessThanOrEqual(pendingLineMetrics.partBottom + 2);

  await engine.release("narration");
  await pollUntilVisible(page, turns.nth(1).locator(".rewrite-draft"));
  await pollUntilReady(page);

  await expect(requestInput).toHaveValue("");
  await expect(requestInput).toHaveJSProperty("readOnly", false);
  await expect(requestInput).toHaveAttribute("aria-disabled", "false");

  const draftReqMetrics = await scrollMetrics(part, turns.nth(1).locator(".rewrite-request"));
  const draftStartMetrics = await scrollMetrics(part, turns.nth(1).locator(".rewrite-draft"));
  expect(draftReqMetrics.targetTop).toBeGreaterThanOrEqual(draftReqMetrics.partTop - 2);
  expect(draftReqMetrics.targetTop).toBeLessThanOrEqual(draftReqMetrics.partTop + 36);
  expect(draftStartMetrics.targetTop).toBeGreaterThanOrEqual(draftStartMetrics.partTop);
  expect(draftStartMetrics.targetTop).toBeLessThan(draftStartMetrics.partBottom);

  await turns.nth(1).locator(".rewrite-draft-new").click();
  await pollUntilVisible(page, turns.nth(1).locator(".rewrite-pending"));

  await expect(arrowButtons.first()).toBeDisabled();
  for (const btn of await useButtons.all()) {
    await expect(btn).toBeDisabled();
  }
  for (const btn of await arrowButtons.all()) {
    await expect(btn).toBeDisabled();
  }

  const newPendingMetrics = await scrollMetrics(part, turns.nth(1).locator(".rewrite-pending"));
  expect(newPendingMetrics.targetTop).toBeGreaterThanOrEqual(newPendingMetrics.partTop - 2);
  expect(newPendingMetrics.targetBottom).toBeLessThanOrEqual(newPendingMetrics.partBottom + 2);

  await engine.release("narration");
  await pollUntilContainText(page, turns.nth(1).locator(".rewrite-draft-counter"), "2 / 2");
  await pollUntilReady(page);

  const altReqMetrics = await scrollMetrics(part, turns.nth(1).locator(".rewrite-request"));
  const altStartMetrics = await scrollMetrics(part, turns.nth(1).locator(".rewrite-draft"));
  expect(altReqMetrics.targetTop).toBeGreaterThanOrEqual(altReqMetrics.partTop - 2);
  expect(altReqMetrics.targetTop).toBeLessThanOrEqual(altReqMetrics.partTop + 36);
  expect(altStartMetrics.targetTop).toBeGreaterThanOrEqual(altStartMetrics.partTop);
  expect(altStartMetrics.targetTop).toBeLessThan(altStartMetrics.partBottom);

  const prevArrow = turns.nth(1).locator(".rewrite-draft-prev");
  await prevArrow.scrollIntoViewIfNeeded();
  const scrollBeforePrev = await part.evaluate((el) => el.scrollTop);
  await prevArrow.click();
  await pollUntilContainText(page, turns.nth(1).locator(".rewrite-draft-counter"), "1 / 2");
  expect(await part.evaluate((el) => el.scrollTop)).toBe(scrollBeforePrev);

  await bumpRevision(page, engine);
  await askNow(page);
  expect(await part.evaluate((el) => el.scrollTop)).toBe(scrollBeforePrev);

  await sendRewriteRequest(page, "Third request");
  await pollUntilVisible(page, turns.nth(2).locator(".rewrite-failed"));
  await pollUntilVisible(page, page.locator('#status-display [data-status="failed"]'));

  await turns.nth(2).locator(".rewrite-try-again").click();
  await pollUntilVisible(page, turns.nth(2).locator(".rewrite-pending"));

  const retryPendingMetrics = await scrollMetrics(part, turns.nth(2).locator(".rewrite-pending"));
  expect(retryPendingMetrics.targetTop).toBeGreaterThanOrEqual(retryPendingMetrics.partTop - 2);
  expect(retryPendingMetrics.targetBottom).toBeLessThanOrEqual(retryPendingMetrics.partBottom + 2);

  await engine.release("narration");
  await pollUntilVisible(page, turns.nth(2).locator(".rewrite-draft"));
  await pollUntilReady(page);

  const retryReqMetrics = await scrollMetrics(part, turns.nth(2).locator(".rewrite-request"));
  const retryDraftMetrics = await scrollMetrics(part, turns.nth(2).locator(".rewrite-draft"));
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
  await expect(page.locator("#rewrite-panel .rewrite-turn")).toHaveCount(0);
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

  const turns = page.locator("#rewrite-panel .rewrite-turn");
  await sendRewriteRequest(page, "First request");
  await pollUntilCount(page, turns, 1);
  await pollUntilVisible(page, turns.nth(0).locator(".rewrite-draft"));
  await pollUntilReady(page);

  await sendRewriteRequest(page, "Second request");
  await pollUntilCount(page, turns, 2);
  await pollUntilVisible(page, turns.nth(1).locator(".rewrite-draft"));
  await pollUntilReady(page);

  await expect(turns.nth(0).locator(".rewrite-arrows")).toHaveCount(0);
  await expect(turns.nth(1).locator(".rewrite-arrows")).toHaveCount(1);
  await expect(turns.nth(1).locator(".rewrite-draft-counter")).toHaveText("1 / 1");
  await expect(turns.nth(1).locator(".rewrite-draft-text")).toHaveText("Draft B1.");

  await turns.nth(1).locator(".rewrite-draft-new").click();
  await pollUntilContainText(page, turns.nth(1).locator(".rewrite-draft-counter"), "2 / 2");
  await pollUntilReady(page);
  await expect(turns.nth(1).locator(".rewrite-draft-text")).toHaveText("Draft B2.");

  await turns.nth(1).locator(".rewrite-draft-prev").click();
  await pollUntilContainText(page, turns.nth(1).locator(".rewrite-draft-counter"), "1 / 2");
  await expect(turns.nth(1).locator(".rewrite-draft-text")).toHaveText("Draft B1.");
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

// Real clicks: Use this in the Rewrite panel.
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
test("Use this makes the Draft the active Swipe, and the panel stays open and marks it", async ({ page, launch }) => {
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
  await expect(page.locator("#rewrite-panel .rewrite-draft.rewrite-used")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-use")).toHaveCount(0);
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("Rewritten narration.");
});

// Real clicks: Save of an edited story entry, and the Swipe arrows.
// [docs/specs/browser_rewrite.md] SCENARIO: 11
test("a Retry, a Swipe switch or an edit keeps the panel, and the next Draft starts from the new text", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "First narration." },
      { text: "Draft one." },
      { text: "Retry text." },
      { text: "Darker after retry." },
      { text: "Darker after swipe." },
      { text: "Darker after edit." },
    ],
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

  const turns = page.locator("#rewrite-panel .rewrite-turn");

  // Retry control
  await lastEntry.locator('.swipe-controls .swipe-btn[title="Retry"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "2 / 2");
  await pollUntilReady(page);
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(turns.nth(0).locator(".rewrite-request")).toHaveText("Shorter");
  await expect(turns.nth(0).locator(".rewrite-draft-text")).toHaveText("Draft one.");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("Retry text.");

  await sendRewriteRequest(page, "Darker");
  await pollUntilCount(page, turns, 2);
  await pollUntilVisible(page, turns.nth(1).locator(".rewrite-draft"));
  await pollUntilReady(page);
  await expect(turns.nth(1).locator(".rewrite-draft-text")).toHaveText("Darker after retry.");
  await expect(page.locator("#rewrite-panel .rewrite-refusal")).toBeHidden();

  // Swipe switch control
  await lastEntry.locator('.swipe-controls .swipe-btn[title="Previous swipe"]').click();
  await pollUntilContainText(page, lastEntry.locator(".swipe-counter"), "1 / 2");
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(turns.nth(0).locator(".rewrite-draft-text")).toHaveText("Draft one.");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("First narration.");

  await sendRewriteRequest(page, "Darker");
  await pollUntilCount(page, turns, 3);
  await pollUntilVisible(page, turns.nth(2).locator(".rewrite-draft"));
  await pollUntilReady(page);
  await expect(turns.nth(2).locator(".rewrite-draft-text")).toHaveText("Darker after swipe.");
  await expect(page.locator("#rewrite-panel .rewrite-refusal")).toBeHidden();

  // Edit control
  await lastEntry.locator(".edit-btn").click();
  await page.locator("#edit-textarea").fill("Edited text.");
  await lastEntry.locator(".save-btn").click();
  await pollUntilContainText(page, lastEntry.locator(".text"), "Edited text.");
  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(turns.nth(0).locator(".rewrite-draft-text")).toHaveText("Draft one.");
  await expect(page.locator("#rewrite-panel .rewrite-current")).toHaveText("Edited text.");

  await sendRewriteRequest(page, "Darker");
  await pollUntilCount(page, turns, 4);
  await pollUntilVisible(page, turns.nth(3).locator(".rewrite-draft"));
  await pollUntilReady(page);
  await expect(turns.nth(3).locator(".rewrite-draft-text")).toHaveText("Darker after edit.");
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
  await expect(page.locator("#rewrite-panel .rewrite-turn")).toHaveCount(1);
  await expect(page.locator("#rewrite-panel .rewrite-request")).toHaveText("First");
  await expect(page.locator("#rewrite-panel .rewrite-draft-text")).toHaveText("Draft one.");
});

// [docs/specs/browser_rewrite.md] SCENARIO: 13
test("after a delete of the Message, the panel says the Message is gone and stays open", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Second narration." }, { text: "Draft one." }],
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

  await acceptDialogs(page, { once: true });
  await lastEntry.locator(".delete-btn").click();
  await pollUntilCount(page, page.locator(ENTRIES), 2);

  await expect(page.locator("#rewrite-panel")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-gone")).toBeVisible();
  await expect(page.locator("#rewrite-panel .rewrite-gone")).toHaveText("This Message is no longer in the story.");
  await expect(page.locator("#rewrite-panel .rewrite-body")).toHaveCount(0);
  await expect(page.locator("#rewrite-panel .rewrite-composer")).toBeHidden();
  await expect(page.locator(".visual-sidebar")).toBeHidden();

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

/** The story log's box, and how far the end of the log and of its last Message lie below its view. */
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
