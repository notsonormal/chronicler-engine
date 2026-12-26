# Build: one settings file per instance

Type: build
Status: open
Blocked by: the switch to Go

## Question

Can the owner run several instances, each with its own Worlds, from one file each?

## Context

- Today flags set the address, one data folder, the database and the starting World. [Facts](../assets/facts.md), section Code, says how far extra data folders go.
- The word "settings" already means the Settings record in the database, which `data/settings.json` fills once. This file is something else, so give it another name in `CONTEXT.md`, such as "instance file".

## Plan

1. One JSON file, named by a flag. It holds the address, storage mode, database, data folders, starting World and Persona, and whether prompts may be stored. Later tickets add the site password and the demo rules. A flag wins over the file.
2. Several data folders, in order. Together they are the shipped data. Images of each folder work too. The mechanism of `SeedDirs` becomes this list, so there is one.
3. The same World, Persona or preset in two folders stops the start, with both paths in the message. An extra folder may hold only Worlds, without presets or `settings.json`.
4. An unknown field or a wrong path stops the start.
5. Keys and passwords come from the environment only. A key in the file stops the start.

## Done when

1. Two instances run from one program with two files. One shows only the shipped Worlds. The other shows a private World too, with its images, and a Game in it plays.
2. A start without a file behaves as before.
3. An example file is in the repo, and a test loads it.
