import { spawn, type ChildProcess } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { binaryPath, dataDir, engineFolderPrefix, smallImagesDir } from "./paths";

/** One scripted answer of the Mock provider (internal/adapters/llm/mock, FromFile). */
export interface Reply {
  text?: string;
  /** Holds the call until the test calls `release`, so "Generating narration…" stays on screen. */
  hold?: boolean;
  /** Holds the call for a time. Only for a call that the test never waits to see end. */
  delay_ms?: number;
  /** Makes the call an HTTP failure with this status. */
  status?: number;
  body?: string;
}

/** Replies by kind of call; a call with nothing left gets the default answer. */
export interface Script {
  narration?: Reply[];
  quantifier?: Reply[];
  options?: Reply[];
  memory?: Reply[];
}

export interface EngineOptions {
  /** Runs on the temporary data folder before the engine boots. */
  prepareData?: (dataDir: string) => void;
  /** Serves data/images/ themselves instead of the small copies of the run. */
  shippedImages?: boolean;
  /** Sets CHRONICLER_PASSWORD for the launched engine when provided. */
  password?: string;
}

export interface Engine {
  url: string;
  dbPath: string;
  /** Lets the oldest held reply of this kind answer. It waits for that call to reach the mock. */
  release(kind: keyof Script): Promise<void>;
  stop(): Promise<void>;
}

const START_LIMIT_MS = 15_000;

/**
 * No test can use a real provider key. The variables of internal/domain/settings/connection.go
 * are set empty, not removed: the engine would fill a missing one from a .env file.
 */
const noProviderKeys = { OPENROUTER_API_KEY: "", OPENCODE_GO_API_KEY: "" };

/**
 * Starts the real binary on a free port with the Mock provider. It runs on a temporary
 * copy of data/ whose settings.json names a Mock Connection for both Roles, and on its
 * own SQLite file, so a test never sees another's Game. images/ is a link, not a copy: to
 * the small copies of data/images/, or to data/images/ with `shippedImages`. So `prepareData`
 * must not write under images/: that would change what other tests are served, or the
 * checkout. Uploaded pictures go to the SQLite file.
 */
export async function startEngine(script: Script = {}, opts: EngineOptions = {}): Promise<Engine> {
  const dir = mkdtempSync(join(tmpdir(), engineFolderPrefix));
  const data = join(dir, "data");
  const images = join(dataDir, "images");
  cpSync(dataDir, data, { recursive: true, filter: (source) => source !== images });
  symlinkSync(opts.shippedImages ? images : smallImagesDir, join(data, "images"), "dir");
  const settings = JSON.parse(readFileSync(join(data, "settings.json"), "utf8"));
  settings.connections = [
    {
      id: "mock",
      name: "Mock",
      provider: "Mock",
      model: "mock-1",
      max_context_tokens: 32768,
      single_user_message: false,
    },
  ];
  settings.narration_connection_id = "mock";
  settings.quantifier_connection_id = "mock";
  writeFileSync(join(data, "settings.json"), JSON.stringify(settings));
  if (opts.prepareData) {
    opts.prepareData(data);
  }
  const scriptPath = join(dir, "mock-script.json");
  writeFileSync(scriptPath, JSON.stringify(script));

  const dbPath = join(dir, "chronicler.sqlite");
  // Port 0 lets the system pick, and the engine logs the address it got.
  const args = ["-addr", "127.0.0.1:0", "-data", data, "-db", dbPath];
  // setpriv makes the kernel kill the engine when its worker dies. A killed worker runs no
  // teardown, and the engine would stay.
  const child = spawn(
    "setpriv",
    ["--pdeathsig", "KILL", "--", binaryPath, ...args],
    {
      cwd: dir,
      env: {
        ...process.env,
        ...noProviderKeys,
        CHRONICLER_EXTRA_DATA_DIRS: "",
        CHRONICLER_MOCK_SCRIPT: scriptPath,
        CHRONICLER_PASSWORD: opts.password ?? "",
      },
    },
  );
  let log = "";
  const exited = new Promise<void>((resolve) => child.once("exit", () => resolve()));
  let addr: string;
  let control: string;
  try {
    addr = await new Promise<string>((resolve, reject) => {
      const timer = setTimeout(
        () => reject(new Error("the engine did not start in time:\n" + log)),
        START_LIMIT_MS,
      );
      const onData = (chunk: Buffer) => {
        log += chunk.toString();
        const found = /msg=serving addr=(\S+)/.exec(log);
        if (found) {
          clearTimeout(timer);
          resolve(found[1]);
        }
      };
      child.stdout.on("data", onData);
      child.stderr.on("data", onData);
      child.once("exit", (code) => {
        clearTimeout(timer);
        reject(new Error(`the engine exited with ${code}:\n${log}`));
      });
    });
    // The engine logs the address of the control listener before it serves.
    control = `http://${/msg="mock control" addr=(\S+)/.exec(log)![1]}`;
  } catch (error) {
    await terminate(child, exited);
    rmSync(dir, { recursive: true, force: true });
    throw error;
  }
  const holds = countHolds(script);
  return {
    url: `http://${addr}`,
    dbPath,
    async release(kind) {
      if (!holds.get(kind)) throw new Error(`the script holds no further ${kind} reply`);
      const answer = await fetch(`${control}/release?kind=${kind}`, { method: "POST" });
      if (!answer.ok) throw new Error(`release of a ${kind} reply: ${(await answer.text()).trim()}`);
      holds.set(kind, holds.get(kind)! - 1);
    },
    async stop() {
      await terminate(child, exited);
      rmSync(dir, { recursive: true, force: true });
      const left = [...holds].filter(([, count]) => count > 0).map(([kind, count]) => `${count} ${kind}`);
      if (left.length > 0) {
        throw new Error(`the test never released these held replies of its script: ${left.join(", ")}`);
      }
    },
  };
}

function countHolds(script: Script): Map<string, number> {
  return new Map(
    Object.entries(script).map(([kind, replies]: [string, Reply[]]) => [kind, replies.filter((r) => r.hold).length]),
  );
}

/** The engine is a throw-away one on temporary data, so it is killed, not drained: a Job held by the script must not slow the test. */
async function terminate(child: ChildProcess, exited: Promise<void>): Promise<void> {
  if (child.exitCode !== null) return;
  child.kill("SIGKILL");
  await exited;
}
