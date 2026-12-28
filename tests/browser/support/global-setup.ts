import { execFileSync } from "node:child_process";
import { mkdirSync, readdirSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { binaryPath, dataDir, engineFolderPrefix, repoRoot, smallImagesDir } from "./paths";

const DAY_MS = 24 * 60 * 60 * 1000;

/** A killed worker leaves the folder of its engine. One of the last day can be in use. */
function removeOldEngineFolders(): void {
  for (const name of readdirSync(tmpdir()).filter((n) => n.startsWith(engineFolderPrefix))) {
    const folder = join(tmpdir(), name);
    try {
      if (Date.now() - statSync(folder).mtimeMs > DAY_MS) rmSync(folder, { recursive: true, force: true });
    } catch {
      // Another user's folder, or one that another run just removed.
    }
  }
}

// Removes old engine folders, and builds the real binary and the small pictures once for the
// whole run.
export default function globalSetup(): void {
  removeOldEngineFolders();
  mkdirSync(repoRoot + "/tmp", { recursive: true });
  execFileSync("go", ["build", "-o", binaryPath, "./cmd/chronicler"], {
    cwd: repoRoot,
    stdio: "inherit",
  });
  execFileSync("go", ["run", "scripts/small_images.go", join(dataDir, "images"), smallImagesDir], {
    cwd: repoRoot,
    stdio: "inherit",
  });
}
