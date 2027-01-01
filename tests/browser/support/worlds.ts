import type { Locator, Page } from "@playwright/test";
import { expect } from "./fixtures";

/** Opens the editor of the World of `key`, on the page of the World settings. */
export async function openWorldEditor(page: Page, key: string): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await page.evaluate((world) => {
    window.location.hash = `world/${world}/edit`;
  }, key);
  await expect(page.locator(`#world-settings-${key}`)).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

/** Opens the page of the World of `key`, which holds New Game, Export and Delete. */
export async function openWorldPage(page: Page, key: string): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await page.evaluate((world) => {
    window.location.hash = `world/${world}`;
  }, key);
  await expect(page.locator(`#world-delete-${key}`)).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

/** Opens the group of the list of parts that has this title. */
export async function openGroup(page: Page, title: string): Promise<void> {
  const group = page.locator("details.frame-group", { has: page.locator(`summary > span:text-is("${title}")`) });
  if ((await group.getAttribute("open")) === null) await group.locator("summary").click();
}

/** The entry of a part in the list of parts of the editor. */
export function partLink(page: Page, kind: string, key: string): Locator {
  return page.locator(`#world-part-${kind}-${key}`);
}

/** Opens the group that holds the part, and selects the part. */
export async function selectPart(page: Page, kind: string, key: string): Promise<void> {
  const link = partLink(page, kind, key);
  await expect(link).toHaveCount(1);
  const group = page.locator("details.frame-group", { has: link });
  if ((await group.getAttribute("open")) === null) await group.locator("summary").click();
  await link.click();
  await expect(link).toHaveAttribute("aria-current", "true");
}
