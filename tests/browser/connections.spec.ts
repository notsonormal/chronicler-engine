import { rmSync } from "node:fs";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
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

async function startStubChatServer(): Promise<{ url: string; close(): Promise<void> }> {
  const srv = createServer(async (req, res) => {
    const chunks: Buffer[] = [];
    for await (const chunk of req) {
      chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
    }
    const body = Buffer.concat(chunks).toString("utf8");
    let content = "A quiet reply.";
    if (body.includes("You are a scene quantifier")) {
      content = JSON.stringify({ characters_present: [], movement: { destination: null } });
    } else if (body.includes("ObjectiveCheck") || body.includes("<Objectives>")) {
      content = "[]";
    } else if (body.includes("card_changes")) {
      content = JSON.stringify({ entries: [], card_changes: [] });
    } else if (body.includes("<Option>")) {
      content = "<Option>Wait and listen.</Option>";
    }
    res.writeHead(200, { "Content-Type": "application/json" });
    res.end(JSON.stringify({ choices: [{ message: { content }, finish_reason: "stop" }] }));
  });
  await new Promise<void>((resolve) => srv.listen(0, "127.0.0.1", resolve));
  const addr = srv.address() as AddressInfo;
  return {
    url: `http://127.0.0.1:${addr.port}/v1`,
    async close() {
      await new Promise<void>((resolve) => srv.close(() => resolve()));
    },
  };
}

// [docs/specs/browser_settings.md] SCENARIO: 8
test("with no Connection the dashboard asks for one and the first Connection fills both roles and runs a turn", async ({
  page,
  launch,
}) => {
  const stub = await startStubChatServer();
  try {
    const engine = await launch({}, { prepareData: useZeroConnectionData });
    await openDashboard(page, engine);
    await openSettings(page);

    await expect(page.locator("#settings-connections")).toContainText("No Connection yet. Add one to start playing.");
    await expect(page.locator("#role-select-narrator")).toHaveCount(0);
    await expect(page.locator("#role-select-quantifier")).toHaveCount(0);
    await expect(page.locator("#role-select-objective_check")).toHaveCount(0);
    await expect(page.locator("#role-row-narrator")).toHaveCount(0);
    await expect(page.locator(".connection-add button")).toBeVisible();

    await page.locator("#connection-add-open").click();
    const dialog = page.locator("#edit-dialog");
    await expect(dialog.locator(".connection-form")).toBeVisible();
    await dialog.locator("#conn_name").fill("First Browser");
    await dialog.locator("#conn_provider").selectOption("custom");
    await expect(dialog.locator("#conn_provider option:checked")).toHaveText("Custom endpoint");
    await dialog.locator("#conn_model").fill("custom-model");
    await dialog.locator("#conn_base_url").fill(stub.url);
    await page.evaluate(() => {
      (window as unknown as { __noPageLoad?: string }).__noPageLoad = "kept";
    });
    await dialog.locator('button[type="submit"]').click();
    await expect(dialog).toBeHidden();

    for (const id of ["#role-select-narrator", "#role-select-quantifier"]) {
      await expect(page.locator(id)).toBeVisible();
      await expect(page.locator(`${id} option:checked`)).toHaveText("First Browser");
    }
    expect(await page.evaluate(() => (window as unknown as { __noPageLoad?: string }).__noPageLoad)).toBe("kept");

    await page.locator('[data-tab="game"]').click();
    await expect(page.locator("#status-display")).toHaveText("Ready");
    await sendAction(page, "look");
    await expect(page.locator("#status-display")).toHaveText("Ready");
    await expect(page.locator("#failure-banner")).toBeHidden();
  } finally {
    await stub.close();
  }
});
