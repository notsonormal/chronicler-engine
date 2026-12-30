import { spawn, type ChildProcess } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { binaryPath, dataDir, engineFolderPrefix, smallImagesDir } from "./paths";

/** Matches a scripted answer in internal/adapters/llm/mock (FromFile). */
export interface Reply {
  text?: string;
  hold?: boolean;
  /** Only for calls the test never waits to see end; otherwise use hold. */
  delay_ms?: number;
  status?: number;
  body?: string;
}

/** Calls beyond a list's entries receive the mock's default answer. */
export interface Script {
  narration?: Reply[];
  quantifier?: Reply[];
  options?: Reply[];
  memory?: Reply[];
}

export interface EngineOptions {
  prepareData?: (dataDir: string) => void;
  /** Serves data/images/ themselves instead of the small copies of the run. */
  shippedImages?: boolean;
  storageMode?: "sqlite" | "browser";
  addr?: string;
  env?: Record<string, string>;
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
 * `images/` is symlinked to `smallImagesDir` (or `data/images/` with `shippedImages`), so
 * `prepareData` must not write under `images/` (uploaded pictures go to the SQLite file).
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

  const storageMode = opts.storageMode ?? "sqlite";
  const dbPath = join(dir, "chronicler.sqlite");
  const args = ["-addr", opts.addr ?? "127.0.0.1:0", "-storage-mode", storageMode, "-data", data];
  if (storageMode === "sqlite") {
    args.push("-db", dbPath);
  }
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
        CHRONICLER_ENCRYPTION_KEY: "",
        CHRONICLER_MOCK_SCRIPT: scriptPath,
        ...opts.env,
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
  let stopped = false;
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
      if (stopped) return;
      stopped = true;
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
