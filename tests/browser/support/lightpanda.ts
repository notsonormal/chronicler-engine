import { spawn } from "node:child_process";
import { chromium, type Browser } from "@playwright/test";

const START_LIMIT_MS = 15_000;

const connected = new WeakSet<Browser>();

/** Whether this browser is a Lightpanda server and not Chromium. */
export function isLightpanda(browser: Browser): boolean {
  return connected.has(browser);
}

export interface Lightpanda {
  browser: Browser;
  stop(): Promise<void>;
}

/** Starts one Lightpanda server on a free port and connects to it over CDP. */
export async function startLightpanda(): Promise<Lightpanda> {
  // run.py looks the binary up. There is no fallback to one on PATH.
  const binary = process.env.CHRONICLER_LIGHTPANDA;
  if (!binary) throw new Error("CHRONICLER_LIGHTPANDA is not set: run the tests with tests/browser/run.py");
  // Without these flags the server fetches no style sheet and no picture, and then a check of
  // what is visible passes on a page that has no styles at all.
  const resources = ["--load-resources", "stylesheet", "--load-resources", "image"];
  // setpriv makes the kernel kill the server when its worker dies. A killed worker runs no
  // teardown, and the server would stay.
  const command = ["--pdeathsig", "KILL", "--", binary, "serve", "--port", "0", ...resources];
  const child = spawn("setpriv", command, {
    env: { ...process.env, LIGHTPANDA_DISABLE_TELEMETRY: "true" },
  });
  const exited = new Promise<void>((resolve) => child.once("exit", () => resolve()));
  let log = "";
  const address = await new Promise<string>((resolve, reject) => {
    const timer = setTimeout(
      () => reject(new Error("Lightpanda did not start in time:\n" + log)),
      START_LIMIT_MS,
    );
    const onData = (chunk: Buffer) => {
      // Only the start is kept: the output is read to the end so the server never blocks on it.
      if (log.length < 4000) log += chunk.toString();
      const found = /msg="server running" address=(\S+)/.exec(log);
      if (found) {
        clearTimeout(timer);
        resolve(found[1]);
      }
    };
    child.stdout.on("data", onData);
    child.stderr.on("data", onData);
    child.once("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
    child.once("exit", (code) => {
      clearTimeout(timer);
      reject(new Error(`Lightpanda exited with ${code}:\n${log}`));
    });
  });
  const browser = await chromium.connectOverCDP(`ws://${address}`);
  connected.add(browser);
  return {
    browser,
    async stop() {
      await browser.close().catch(() => {});
      if (child.exitCode === null && child.signalCode === null) {
        child.kill("SIGKILL");
        await exited;
      }
    },
  };
}
