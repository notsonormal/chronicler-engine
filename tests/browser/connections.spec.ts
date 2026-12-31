import { rmSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { expect, openDashboard, sendAction, test } from "./support/fixtures";

function useZeroConnectionData(dir: string): void {
  rmSync(join(dir, "connections.json"));
}

async function openSettings(page: Page): Promise<void> {
  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-connections")).toBeVisible();
}

// [docs/specs/browser_settings.md] SCENARIO: 8
test("with no Connection the dashboard asks for one and the first Connection fills both roles and runs a turn", async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { prepareData: useZeroConnectionData });
  await openDashboard(page, engine);
  await openSettings(page);

  await expect(page.locator("#settings-connections")).toContainText("No Connection yet. Add one to start playing.");
  await expect(page.locator("#role-select-narrator")).toHaveCount(0);
  await expect(page.locator("#role-select-quantifier")).toHaveCount(0);
  await expect(page.locator("#role-select-objective_check")).toHaveCount(0);
  await expect(page.locator("#role-row-narrator")).toHaveCount(0);
  await expect(page.locator(".connection-add button")).toBeVisible();

  const res = await page.request.post(engine.url + "/connections/add", {
    form: {
      conn_name: "First Browser",
      conn_provider: "mock",
      conn_model: "mock-1",
    },
  });
  expect(res.ok()).toBe(true);

  await page.goto(engine.url + "/?after-add");
  await openSettings(page);
  for (const id of ["#role-select-narrator", "#role-select-quantifier"]) {
    await expect(page.locator(id)).toBeVisible();
    await expect(page.locator(`${id} option:checked`)).toHaveText("First Browser");
  }

  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await sendAction(page, "look");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#failure-banner")).toBeHidden();
});

// [docs/specs/browser_settings.md] SCENARIO: 9
test("a refused turn with no Connection says no Connection exists and names Settings", async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: useZeroConnectionData });
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await expect(page.locator("#status-display .error-disclosure-text")).toHaveText(
    "No Connection exists. Add one in Settings.",
  );
});
