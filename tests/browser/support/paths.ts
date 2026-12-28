import { fileURLToPath } from "node:url";
import { dirname, join } from "node:path";

export const repoRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..");
export const binaryPath = join(repoRoot, "tmp", "chronicler-browser");
export const dataDir = join(repoRoot, "data");
/** The start of the name of the temporary folder of each test engine. */
export const engineFolderPrefix = "chronicler-browser-";
/** One-colour copies of data/images/ with the same names and pixel sizes, made by the global setup. */
export const smallImagesDir = join(repoRoot, "tmp", "browser-images");
