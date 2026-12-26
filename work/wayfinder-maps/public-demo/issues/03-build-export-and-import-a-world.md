# Build: export and import a World

Type: build
Status: open
Blocked by: the switch to Go

## Question

Can a player save a World as one file, and open that file on another install?

## Context

- The owner called Worlds the most important part of import and export.
- [Facts](../assets/facts.md), section Code: the reader of the data folder works on any `fs.FS`, so on a zip too. No writer exists.

## Plan

1. The file is a zip with the layout of `data/`: `worlds/<key>/`, `characters/<key>/`, `personas/<key>/` and the images they use, plus a small file with the format version. It holds the map, Characters, the World's own Personas, Lorebook, Triggers, Objectives and Scenarios.
2. **Export:** a button in the Worlds tab. It exports what the player sees, so his edits of a shipped World are in it. An uploaded image goes in as a file, and the cards name it by its path in the zip.
3. **Import:** a button in the Worlds tab. Read with the existing loader, check everything, then write in one step. A half import never stays.
4. **A World with the same key** becomes a copy with a new key and a name that says so. Its Characters and Personas follow the new key.
5. Unpacked into a data folder, the file is a shipped World without any edit.

## Failure modes

An import comes from a stranger. Each case below gets a clear message and changes nothing:

- a file that is no zip, a damaged zip, a newer format version, or a missing part
- a zip that is too large, or that grows too large when opened. Limit both sizes and the number of files.
- an image that is no image. Use the checks of the portrait upload.
- a path that leaves the folder. Read in memory, and never write a name from the zip to disk.

## Done when

1. Each shipped World goes out and back in, and the result equals the original in every field and image. A `rapid` test does the same for made-up Worlds.
2. A guardrail or test fails when someone adds a field to a World and the export forgets it.
3. The unpacked file loads as a data folder.
4. **Outside check:** The PK Girl is imported on a second, fresh install, and a Game in it starts and plays.
