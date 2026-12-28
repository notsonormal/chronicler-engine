import { expect, openDashboard, sendAction, test } from "./support/fixtures";

// [docs/specs/browser_swipes.md] SCENARIO: 1
test("switching to another swipe leaves the dashboard ready and drops options", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "First narration." }, { text: "Second narration." }],
  });
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await expect(page.locator("#story-log")).toContainText("First narration.");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await page.locator("#story-log .swipe-btn[title='Retry']").click();
  await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 2");
  await expect(page.locator("#story-log")).toContainText("Second narration.");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);

  await page.locator("#story-log .swipe-btn[title='Previous swipe']").click();

  await expect(page.locator("#story-log .swipe-counter")).toHaveText("1 / 2");
  await expect(page.locator("#story-log")).toContainText("First narration.");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#submit-btn")).toBeEnabled();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);
  await expect(page.locator("#restore-notice")).toContainText("Restored swipe");
});
