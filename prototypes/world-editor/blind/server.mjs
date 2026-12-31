// PROTOTYPE, throwaway. Lets a tester use the World editor only through pictures, clicks and keys.
// One page per session name. It logs each step, and /state gives the edited World to whoever scores the test.
//   node server.mjs   (port 19448, needs the prototype on 19440)
import http from "node:http"; import fs from "node:fs"; import { createRequire } from "node:module";
const { chromium } = createRequire(process.env.PW_FROM)("@playwright/test");
const out = process.env.OUT; fs.mkdirSync(out, { recursive: true });
const browser = await chromium.launch(), pages = new Map();
async function open(name, world) {
  // Each tester gets a browser of its own, so that no World of another one shows. "list" starts at the list of Worlds.
  const page = await (await browser.newContext({ viewport: { width: 1440, height: 900 } })).newPage();
  await page.goto("http://localhost:19440/?variant=E"); await page.waitForTimeout(400);
  await page.locator("[data-act=worlds]").click(); if (world !== "list") await page.locator(`[data-act="open-world"][data-k="${world}"]`).click();
  await page.addStyleTag({ content: ".pw-switch{display:none!important}.tab-bar,nav.tabs{pointer-events:none}" });
  pages.set(name, { page, n: 0 }); return "opened";
}
const field = (page, x, y) => page.evaluate(([x, y]) => { const e = document.elementFromPoint(x, y)?.closest("select,label"); const s = e?.matches("select") ? e : e?.querySelector("select"); if (!s) return null; s.setAttribute("data-t", "1"); document.querySelectorAll("[data-t]").forEach((o) => o !== s && o.removeAttribute("data-t")); return [...s.options].map((o) => o.label.trim()); }, [x, y]);
const DO = {
  open: (s, a) => open(a.session, a.world ?? "the_pk_girl"),
  look: async () => "",
  click: async ({ page }, a) => { const l = await field(page, +a.x, +a.y); if (l) return "This is a list. Use: choose x y \"option\". Options:\n" + l.join("\n"); await page.mouse.click(+a.x, +a.y); return ""; },
  hover: async ({ page }, a) => { await page.mouse.move(+a.x, +a.y); return ""; },
  choose: async ({ page }, a) => { const l = await field(page, +a.x, +a.y); if (!l) return "There is no list at that point."; const i = l.findIndex((o) => o === a.text); if (i < 0) return "No such option. Options:\n" + l.join("\n"); await page.locator("[data-t]").first().selectOption({ index: i }); return ""; },
  type: async ({ page }, a) => { await page.keyboard.type(a.text); return ""; },
  replace: async ({ page }, a) => { await page.mouse.click(+a.x, +a.y); await page.keyboard.press("Control+A"); await page.keyboard.type(a.text); return ""; },
  key: async ({ page }, a) => { await page.keyboard.press(a.text); return ""; },
  scroll: async ({ page }, a) => { await page.mouse.move(+a.x, +a.y); await page.mouse.wheel(0, +a.text); return ""; },
};
http.createServer(async (req, res) => {
  const a = JSON.parse(await new Promise((r) => { let b = ""; req.on("data", (d) => (b += d)); req.on("end", () => r(b || "{}")); }));
  let reply;
  try {
    if (a.do === "state") reply = JSON.stringify(await pages.get(a.session).page.evaluate(() => window.PW.S));
    else {
      if (a.do !== "open" && !pages.has(a.session)) throw new Error("open the session first");
      const said = await DO[a.do](pages.get(a.session), a), s = pages.get(a.session);
      await s.page.waitForTimeout(150);
      const shot = `${out}/${a.session}-${String(++s.n).padStart(3, "0")}.png`;
      await s.page.screenshot({ path: shot });
      fs.appendFileSync(`${out}/${a.session}.log`, JSON.stringify({ n: s.n, ...a, said: said?.slice?.(0, 80) }) + "\n");
      reply = (said ? said + "\n" : "") + "picture: " + shot;
    }
  } catch (e) { reply = "error: " + e.message.split("\n")[0]; }
  res.end(reply + "\n");
}).listen(19448, "127.0.0.1", () => console.log("ready"));
