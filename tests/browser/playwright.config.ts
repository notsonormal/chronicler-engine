import { defineConfig } from "@playwright/test";
import type { BrowserEngine } from "./support/fixtures";

// CHRONICLER_BROWSER picks who runs the pages: `chromium`, `lightpanda`, or `split`, where
// Lightpanda runs every test that is not tagged @chromium. run.py always sets it and holds the
// default. A playwright call without run.py gets Chromium, which needs no other binary.
const browser = process.env.CHRONICLER_BROWSER || "chromium";
if (browser !== "chromium" && browser !== "lightpanda" && browser !== "split") {
  throw new Error(`CHRONICLER_BROWSER is ${browser}: use chromium, lightpanda or split`);
}
const split = [
  { name: "lightpanda", grepInvert: /@chromium/, use: { browserEngine: "lightpanda" as const } },
  { name: "chromium", grep: /@chromium/, use: { browserEngine: "chromium" as const } },
];

// Two workers: every test starts its own engine, port and SQLite file, so tests do not share
// state, and the browser slot of the machine allows one browser run at a time (see run.py).
// The step is bound by the CPU, so a third worker buys no time. Measured with the split suite on
// the 4-vCPU dev machine: 2 workers take 84 s, 175 CPU-seconds and 2.1 GiB of memory; 3 workers
// take 83 and 86 s, 199 CPU-seconds and 2.9 GiB. Do not raise it without two clean full runs.
export default defineConfig<object, { browserEngine: BrowserEngine }>({
  testDir: ".",
  testMatch: "**/*.spec.ts",
  globalSetup: "./support/global-setup.ts",
  workers: 2,
  fullyParallel: true,
  retries: 0,
  timeout: 30_000,
  expect: { timeout: 5_000 },
  reporter: [["list"]],
  projects: browser === "split" ? split : undefined,
  use: {
    browserEngine: browser === "lightpanda" ? "lightpanda" : "chromium",
    viewport: { width: 1280, height: 720 },
    actionTimeout: 5_000,
    trace: "off",
  },
});
