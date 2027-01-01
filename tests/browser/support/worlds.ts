import type { Page } from "@playwright/test";
import { expect } from "./fixtures";

/** Opens the screen on which every part of the World of `key` is edited. */
export async function openWorldEditor(page: Page, key: string): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await page.evaluate((world) => {
    window.location.hash = `world/${world}/edit`;
  }, key);
  await expect(page.locator(`#world-${key}`)).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}
