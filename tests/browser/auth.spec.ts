import { needsRealClicks } from "./support/chromium";
import { expect, test } from "./support/fixtures";

// Real clicks: Log out in the header bar.
// [docs/specs/browser_auth.md] SCENARIO: 1
test("unauthenticated browser signs in on /login, sees the dashboard with Log out, and logs out back to /login", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { password: "browser-pass" });

  await page.goto(engine.url + "/");
  await expect(page).toHaveURL(engine.url + "/login");
  await expect(page.locator("#login-password")).toBeVisible();

  await page.locator("#login-password").fill("wrong-pass");
  await page.locator("#login-submit").click();
  await expect(page).toHaveURL(engine.url + "/login");
  await expect(page.locator(".login-error")).toContainText("Incorrect password.");

  await page.locator("#login-password").fill("browser-pass");
  await page.locator("#login-submit").click();
  await expect(page).toHaveURL(engine.url + "/");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#logout-btn")).toBeVisible();

  await page.locator("#logout-btn").click();
  await expect(page).toHaveURL(engine.url + "/login");

  await page.goto(engine.url + "/");
  await expect(page).toHaveURL(engine.url + "/login");
});
