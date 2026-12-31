import { needsLayout } from "./support/chromium";
import { expect, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { keepTheTimer } from "./support/screen";

const HOLD_MS = 60_000;
const FAILED_NARRATION = { status: 500, body: "narration failed" };

// [docs/specs/browser_dashboard.md] SCENARIO: 1
test("status display updates during generation", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The door opens.", delay_ms: HOLD_MS }] });
  // The page itself shows the busy state within the limits below, not a tick of its timer.
  await keepTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "wait");

  const status = page.locator("#status-display");
  await expect(status).not.toHaveText("Ready", { timeout: 500 });
  await expect(status).toContainText("Generating narration…", { timeout: 500 });
});

// [docs/specs/browser_dashboard.md] SCENARIO: 9
test("a generation error clamps to one line with a popover", needsLayout, async ({ page, launch }) => {
  const engine = await launch({ narration: [FAILED_NARRATION] });
  await openDashboard(page, engine);
  const measure = () =>
    page.evaluate(() => ({
      input: document.getElementById("command-input")!.getBoundingClientRect().width,
      area: document.getElementById("command-form")!.parentElement!.getBoundingClientRect().height,
    }));
  const before = await measure();

  await sendAction(page, "wait");

  const display = page.locator("#status-display .error-disclosure");
  await expect(display).toBeVisible();
  const message = page.locator("#status-display .error-disclosure-message");
  const raw = await page.locator("#status-display .error-detail-raw").textContent();
  expect(raw?.trim()).not.toBe("");
  const line = (await message.textContent())?.trim() ?? "";
  expect(line).not.toBe("");
  expect(line).not.toContain(raw!.trim());
  const popover = page.locator("#status-error-popover");
  await expect(popover).toBeHidden();
  expect(await measure(), "the error does not move the action area").toEqual(before);

  await page.locator("#status-display .error-details-toggle").click();
  await expect(popover).toBeVisible();
  await expect(popover.locator(".error-detail-raw")).toHaveText(raw!.trim());
  await expectInsideWindow(page, "#status-error-popover");

  await page.keyboard.press("Escape");
  await expect(popover).toBeHidden();

  // A narrow window puts the Details control near the right edge.
  await page.setViewportSize({ width: 375, height: 812 });
  await page.locator("#status-display .error-details-toggle").click();
  await expect(popover).toBeVisible();
  const geometry = await page.evaluate(() => {
    const toggle = document.querySelector("#status-display .error-details-toggle")!.getBoundingClientRect();
    const box = document.getElementById("status-error-popover")!.getBoundingClientRect();
    return { toggleLeft: toggle.left, width: box.width, window: window.innerWidth };
  });
  expect(
    geometry.toggleLeft + geometry.width,
    "the control sits nearer the right edge than the disclosure is wide, or the check means nothing",
  ).toBeGreaterThan(geometry.window);
  await expectInsideWindow(page, "#status-error-popover");
  await page.keyboard.press("Escape");

  await returnToReady(page);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#status-display .error-disclosure")).toHaveCount(0);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 21
test("a refused concurrent send keeps the typed command and reports in the notice", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The door opens.", delay_ms: HOLD_MS }] });
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await expect(page.locator("#status-display")).toContainText("Generating narration…");
  const statusBefore = await page.locator("#status-display").textContent();

  await sendAction(page, "look again");

  const notice = page.locator("#notice");
  await expect(notice).toBeVisible();
  await expect(notice.locator(".error-disclosure-message")).toHaveText("The Game is busy, so the Action was not sent.");
  await expect(notice.locator(".error-detail-raw")).toHaveText("Still thinking...");
  expect(await page.locator("#status-display").textContent()).toBe(statusBefore);
  await expect(page.locator("#command-input")).toHaveValue("look again");
  await expect(page.locator("#action-preview > *")).toHaveCount(0);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 54
test("a failed Job gives the Action back to the Action input", async ({ page, launch }) => {
  const engine = await launch({ narration: [FAILED_NARRATION] });
  await openDashboard(page, engine);
  const entries = await page.locator("#story-log .log-entry[data-id]").count();

  await sendAction(page, "look at the door");

  await expect(page.locator("#status-display [data-status=failed]")).toBeVisible();
  await expect(page.locator("#status-display [data-status=failed]")).toHaveAttribute("data-last-job-end", "failed");
  await expect(page.locator("#command-input")).toHaveValue("look at the door");
  await expect(page.locator("#story-log .log-entry[data-pending]")).toHaveCount(0);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entries);
});

// [docs/specs/browser_dashboard.md] SCENARIO: 56
test("the pending Input row shows the Action, and the saved Messages replace it", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The door creaks open.", hold: true }] });
  await openDashboard(page, engine);

  await sendAction(page, "look at the door");

  const pending = page.locator("#story-log .log-entry.input[data-pending]");
  await expect(pending).toHaveText(/look at the door/);
  expect(
    await page.evaluate(
      () =>
        (document.querySelector('#story-log [data-part="story-log"]')!.lastElementChild as HTMLElement).dataset
          .pending,
    ),
    "the pending Input row is the last row of the story entries",
  ).toBe("input");

  await engine.release("narration");
  await expect(page.locator("#story-log .log-entry[data-pending]")).toHaveCount(0);
  await expect(page.locator("#story-log")).toContainText("The door creaks open.");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#command-input")).toHaveValue("");
});

async function expectInsideWindow(page: import("@playwright/test").Page, selector: string): Promise<void> {
  const box = await page.evaluate((sel) => {
    const r = document.querySelector(sel)!.getBoundingClientRect();
    return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, w: window.innerWidth, h: window.innerHeight };
  }, selector);
  expect(box.left).toBeGreaterThanOrEqual(0);
  expect(box.right).toBeLessThanOrEqual(box.w);
  expect(box.top).toBeGreaterThanOrEqual(0);
  expect(box.bottom).toBeLessThanOrEqual(box.h);
}

// A new Action that the Narrator answers frees the status display of the failure line.
async function returnToReady(page: import("@playwright/test").Page): Promise<void> {
  await sendAction(page, "try again");
  await waitForScreen(page);
}
