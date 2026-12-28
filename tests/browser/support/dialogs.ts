import type { Page } from "@playwright/test";
import { isLightpanda } from "./lightpanda";

/**
 * Answers yes to the confirm dialogs of the page from now on, or with `once` to the next one
 * only. The list that it gives fills with the message of each dialog.
 *
 * Lightpanda never holds a dialog open: the answer is set before the dialog opens, with a
 * command of its own, and `dialog.accept()` fails there.
 */
export async function acceptDialogs(page: Page, { once = false } = {}): Promise<string[]> {
  const messages: string[] = [];
  const listen = once ? "once" : "on";
  const browser = page.context().browser();
  if (!browser || !isLightpanda(browser)) {
    page[listen]("dialog", async (dialog) => {
      messages.push(dialog.message());
      await dialog.accept();
    });
    return messages;
  }
  const session = await page.context().newCDPSession(page);
  const send = session.send.bind(session) as (method: string, params: object) => Promise<unknown>;
  const setAnswer = () => send("LP.handleJavaScriptDialog", { accept: true });
  await setAnswer();
  page[listen]("dialog", async (dialog) => {
    messages.push(dialog.message());
    // The test can end before the answer for a later dialog arrives.
    if (!once) await setAnswer().catch(() => {});
  });
  return messages;
}
