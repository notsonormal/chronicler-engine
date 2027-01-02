import { inflateRawSync } from "node:zlib";
import type { Locator, Page, Route } from "@playwright/test";
import { needsRealClicks } from "./support/chromium";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { openWorldEditor } from "./support/worlds";

// One rule, after any order of actions: a typed text is in the World, or an Undo or a delete of the person
// took it from there, or it is in a field on the screen, or in the notice. A text in a form that saves only
// by its button waits in its field, so the rule asks for it while its screen shows.
// A held save or screen load is answered by a later step, and each step ends when the page is quiet, so that a
// seed plays the same way again.
// `TYPED_SEEDS=200 python3 tests/browser/run.py typed_text` runs the seeds 1 to 200, `TYPED_SEEDS=201-400`
// others, and `TYPED_SEED=17` one.

// Each of these found a fault once.
const GATE_SEEDS = [3, 19, 39, 64, 129, 295];
const STEPS = 30;
function range(text: string): number[] {
  const ends = text.split("-").map(Number);
  const first = ends.length > 1 ? ends[0] : 1;
  return Array.from({ length: ends[ends.length - 1] - first + 1 }, (_, i) => first + i);
}

const seeds = process.env.TYPED_SEED
  ? [Number(process.env.TYPED_SEED)]
  : process.env.TYPED_SEEDS
    ? range(process.env.TYPED_SEEDS)
    : GATE_SEEDS;

const WORLDS = ["redmist_estate", "the_pk_girl"];
const PARTS = [
  "edit",
  "edit/character/gabriella",
  "edit/character/carla",
  "edit/character/louise",
  "try",
];
const DELETABLE = ["carla", "louise"];
const TOKEN = /zq\d+x/g;

function mulberry32(seed: number): () => number {
  let a = seed;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// The text of every entry of a zip file, such as a World file.
function unzippedText(zip: Buffer): string {
  let end = zip.length - 22;
  while (zip.readUInt32LE(end) !== 0x06054b50) end -= 1;
  let at = zip.readUInt32LE(end + 16);
  const texts: string[] = [];
  for (let n = zip.readUInt16LE(end + 10); n > 0; n -= 1) {
    const method = zip.readUInt16LE(at + 10);
    const size = zip.readUInt32LE(at + 20);
    const name = zip.subarray(at + 46, at + 46 + zip.readUInt16LE(at + 28)).toString();
    const local = zip.readUInt32LE(at + 42);
    const start = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28);
    const data = zip.subarray(start, start + size);
    if (name.endsWith(".json")) texts.push((method === 8 ? inflateRawSync(data) : data).toString());
    at += 46 + zip.readUInt16LE(at + 28) + zip.readUInt16LE(at + 30) + zip.readUInt16LE(at + 32);
  }
  return texts.join("\n");
}

const tokensIn = (text: string): string[] => text.match(TOKEN) ?? [];

type Typed = {
  // The screen of a text that waits for the button of its form.
  held: string;
  // Its part was deleted, so no screen has that field any more.
  gone?: boolean;
  world: string;
  sent: boolean;
  accepted: boolean;
};

// Until nothing more happens by itself: the saves are answered or held, and so is the screen.
async function quiet(page: Page, held: { saves: number; screens: boolean }): Promise<void> {
  // A released save can be followed by another one that is held.
  await expect.poll(async () => held.saves > 0 || (await page.evaluate("saveQueue.length === 0"))).toBe(true);
  if (held.screens) return;
  await page.waitForFunction(() => {
    const shown = document.querySelector('[data-part="worlds"] > [data-world-address]')?.getAttribute("data-world-address");
    return !document.getElementById("worlds-tab")!.checkVisibility() || shown === document.documentElement.dataset.worldsAddress;
  });
  await waitForScreen(page);
}

const FIELDS = "#worlds-tab textarea:visible, #worlds-tab input[type=text]:visible:not([id=world-find])";

async function fieldValues(page: Page): Promise<string> {
  return page.locator(FIELDS).evaluateAll((fields) => (fields as HTMLInputElement[]).map((f) => f.value).join("\n"));
}

async function noticeText(page: Page): Promise<string> {
  return page.locator("#notice:visible, #save-notice:visible").evaluateAll((notices) =>
    notices
      .flatMap((n) => [n.textContent ?? "", ...Array.from(n.querySelectorAll("textarea"), (t) => t.value)])
      .join("\n"),
  );
}

for (const seed of seeds) {
  // [docs/specs/browser_worlds.md] SCENARIO: 35
  test(`no typed text is lost, seed ${seed}`, needsRealClicks, async ({ page, launch }) => {
    const engine = await launch();
    await openDashboard(page, engine);
    await openWorldEditor(page, "redmist_estate");

    await page.evaluate(() =>
      document.addEventListener(
        "beforeinput",
        (event) => {
          // Read at the keystroke: a load can change the screen up to it.
          const field = event.target as HTMLInputElement;
          document.documentElement.dataset.typedOver = JSON.stringify({
            over: field.value,
            waits: !field.closest("form")?.getAttribute("hx-trigger")?.includes("change"),
            shown: field.closest("[data-world-address]")?.getAttribute("data-world-address") ?? "",
          });
        },
        true,
      ),
    );

    page.on("pageerror", (error) => steps.push(`  page error: ${error.stack}`));
    page.on("console", (message) => message.type() === "error" && steps.push(`  console: ${message.text()}`));

    const random = mulberry32(seed);
    const pick = <T>(list: readonly T[]): T => list[Math.floor(random() * list.length)];
    const typed = new Map<string, Typed>();
    const excused = new Set<string>();
    const steps: string[] = [];
    let counter = 0;
    let mode = "ok";
    const deleted = new Set<string>();
    let releases: (() => void)[] = [];
    const held = { saves: 0, screens: false };
    let screenReleases: (() => void)[] = [];
    const release = () => {
      held.screens = false;
      held.saves = 0;
      [...releases, ...screenReleases].forEach((go) => go());
      releases = [];
      screenReleases = [];
    };
    // Answers everything, also what is held next, until nothing is left.
    const settle = async () => {
      await expect
        .poll(() => {
          release();
          return page.evaluate("saveQueue.length");
        })
        .toBe(0);
      await quiet(page, held);
    };
    await page.route(
      (url) => url.pathname === "/screen",
      async (route) => {
        if (held.screens) await new Promise<void>((resolve) => screenReleases.push(resolve));
        await route.continue().catch(() => {});
      },
    );

    const shownAddress = () =>
      page.evaluate(
        () => document.querySelector("#worlds-tab [data-world-address]")?.getAttribute("data-world-address") ?? "",
      );
    const currentWorld = () =>
      page.evaluate(() => (document.documentElement.dataset.worldsAddress ?? "").split("/")[1] ?? "");

    await page.route("**/worlds/**", async (route: Route) => {
      const request = route.request();
      if (request.method() !== "POST") return route.continue();
      const sent = tokensIn(decodeURIComponent(request.postData() ?? ""));
      sent.forEach((t) => typed.has(t) && (typed.get(t)!.sent = true));
      const how = mode;
      try {
        if (how === "refused") return await route.fulfill({ status: 409, body: "Refused." });
        if (how === "unanswered") return await route.abort();
        if (how === "held") {
          held.saves += 1;
          await new Promise<void>((resolve) => releases.push(resolve));
        }
        const response = await route.fetch();
        if (response.ok()) {
          sent.forEach((t) => typed.has(t) && (typed.get(t)!.accepted = true));
          const step = /\/worlds\/([^/]+)\/(undo|redo)$/.exec(request.url());
          // Undo takes back what the World has. Undo and Redo replace what is typed there and not yet sent,
          // except in "Try it", whose text is not of the World.
          if (step) {
            typed.forEach((v, t) => {
              const taken = v.accepted ? step[2] === "undo" : !v.sent && !v.held.endsWith("/try");
              if (v.world === step[1] && taken) excused.add(t);
            });
          }
        }
        if (how === "answer lost") return await route.abort();
        await route.fulfill({ response });
      } catch {
        // The page ended while the request was on its way.
      }
    });

    const clickIfThere = async (target: Locator): Promise<boolean> => {
      if (!(await target.isVisible()) || !(await target.isEnabled())) return false;
      await target.click({ timeout: 1000 });
      return true;
    };

    const actions: [number, () => Promise<string>][] = [
      [
        8,
        async () => {
          const fields = page.locator(FIELDS);
          const count = await fields.count();
          if (!count) return "";
          const field = fields.nth(Math.floor(random() * count));
          const name = await field.getAttribute("name");
          if (!name) return "";
          const token = `zq${++counter}x`;
          const world = await currentWorld();
          const waits = await field.evaluate((f) => !f.closest("form")?.getAttribute("hx-trigger")?.includes("change"));
          // The screen that shows, which a held load leaves behind the asked one.
          const held = waits ? await shownAddress() : "";
          typed.set(token, { held, world, sent: false, accepted: false });
          await field.fill(token).catch((error) => {
            typed.delete(token);
            throw error;
          });
          const at = JSON.parse(await page.evaluate(() => document.documentElement.dataset.typedOver ?? "{}"));
          // A load took the field as the keys came, and no field got them.
          if (at.over === undefined) {
            typed.delete(token);
            return "";
          }
          const written = typed.get(token)!;
          written.world = at.shown.split("/")[1];
          written.held = at.waits ? at.shown : "";
          // The person saw what the field held, and typed over it.
          tokensIn(at.over).forEach((t) => excused.add(t));
          return `type ${token} into ${name} of ${world}${held ? ` (waits on ${held})` : ""}`;
        },
      ],
      [
        3,
        async () => {
          await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
          return "leave the field";
        },
      ],
      [
        3,
        async () => {
          const tab = pick(["games", "settings", "worlds", "worlds"]);
          await page.locator(`[data-tab="${tab}"]`).click({ timeout: 1000 });
          return `tab ${tab}`;
        },
      ],
      [
        6,
        async () => {
          if (!(await page.locator("#worlds-tab").isVisible())) return "";
          const now = (await currentWorld()) || WORLDS[0];
          const target = `world/${random() < 0.7 ? now : pick(WORLDS)}/${pick(PARTS)}`;
          await page.evaluate((hash) => (window.location.hash = hash), target);
          return `open ${target}`;
        },
      ],
      [
        3,
        async () => ((await clickIfThere(page.locator("#world-undo"))) ? "Undo" : ""),
      ],
      [1, async () => ((await clickIfThere(page.locator("#world-redo"))) ? "Redo" : "")],
      [
        4,
        async () => {
          mode = pick(["ok", "ok", "refused", "unanswered", "answer lost", "held"]);
          return `saves: ${mode}`;
        },
      ],
      [
        1,
        async () => {
          const key = pick(DELETABLE);
          if (deleted.has(key)) return "";
          await settle();
          const looked = await shownAddress();
          const response = await page.request.post(`${engine.url}/worlds/redmist_estate/characters/${key}/delete`, {
            form: { name: key },
          });
          if (!response.ok()) return "";
          deleted.add(key);
          typed.forEach((v, t) => {
            if (v.accepted) excused.add(t);
            // A text that waits on a screen the person has left goes with its part, unseen.
            if (!v.held.endsWith(`/character/${key}`)) return;
            if (v.held === looked) v.gone = true;
            else excused.add(t);
          });
          return `another tab deletes ${key}`;
        },
      ],
      [
        1,
        async () => {
          const close = page.locator("#notice [data-close-notice]:visible, #save-notice button[aria-label='Close the notice']:visible");
          if (!(await close.count())) return "";
          const text = await close.first().evaluate((button) => {
            const entry = button.parentElement!;
            return [entry.textContent, ...Array.from(entry.querySelectorAll("textarea"), (t) => t.value)].join("\n");
          });
          await close.first().click({ timeout: 1000 });
          tokensIn(text).forEach((t) => excused.add(t));
          return "close a notice";
        },
      ],
      [
        2,
        async () => {
          await settle();
          await check();
          return "check";
        },
      ],
      [
        3,
        async () => {
          release();
          return "answer what is held";
        },
      ],
      [
        1,
        async () => {
          held.screens = true;
          return "hold the screen loads";
        },
      ],
    ];
    const total = actions.reduce((sum, [weight]) => sum + weight, 0);

    async function lost(): Promise<string[]> {
      let stored = "";
      for (const world of WORLDS) {
        const response = await page.request.get(`${engine.url}/worlds/${world}/export`);
        stored += unzippedText(await response.body());
      }
      const shown = await page.evaluate(() =>
        document.getElementById("worlds-tab")?.checkVisibility() ? (document.documentElement.dataset.worldsAddress ?? "") : "",
      );
      const present = new Set(tokensIn([stored, await fieldValues(page), await noticeText(page)].join("\n")));
      return Array.from(typed)
        .filter(([token, v]) => !excused.has(token) && !present.has(token) && (!v.held || v.held === shown || (v.gone && shown.startsWith("world/redmist_estate/edit"))))
        .map(([token]) => token);
    }

    async function check(): Promise<void> {
      await expect.poll(lost, { message: "lost texts", timeout: 2000 }).toEqual([]);
    }

    try {
      while (steps.length < STEPS) {
        let at = random() * total;
        const [, act] = actions.find(([weight]) => (at -= weight) < 0)!;
        // The page takes no click while it loads a held screen, and a load can take a field away.
        const done = await act().catch((error: Error) => {
          if (error.name !== "TimeoutError") throw error;
          return "";
        });
        if (done) steps.push(done);
        else if (random() < 0.05) steps.push("nothing");
        await quiet(page, held);
      }
      await settle();
      await check();
    } catch (error) {
      console.log(
        await page.evaluate(
          "JSON.stringify([...unsavedForms.values()].map((u) => [u.id, u.state, u.message, [...u.fields]])) + ' asked ' + document.documentElement.dataset.worldsAddress",
        ),
      );
      console.log(`seed ${seed} failed after:\n  ${steps.join("\n  ")}`);
      throw error;
    }
  });
}
