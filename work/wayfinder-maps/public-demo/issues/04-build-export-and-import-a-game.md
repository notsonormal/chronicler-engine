# Build: export and import a Game

Type: build
Status: open
Blocked by: 03

## Question

Can a player save a Game as one file, and go on with it on another install?

## Context

- The file holds the story with all Swipes, the memory entries, card changes, dock and Rewrite chats. It also holds the Game settings, the presets the Game uses, its Persona, and its World as in [the World file](03-build-export-and-import-a-world.md).
- It holds no LLM messages, no Connections and no API keys.
- [Facts](../assets/facts.md): the export for the trial tools is another format. It leaves things out, and it holds the prompts.

## Plan

1. Put the World's part in with the code of the World file.
2. Export from the Games tab. Refuse, or wait, while a Job of that Game runs. The specs say which.
3. Import makes a new Game with new IDs. Links between Messages, Swipes, memory entries and card changes must follow.
4. If the same World, Persona or preset is already there with the same content, use it. If the content differs, add a copy. Never change what is there.
5. Say in the Answer whether the trial tools could read this file later, so that one format goes away. Do not change them here.

## Failure modes

- The cases of the World file.
- **A Game that opens but plays differently.** A lost memory entry or Trigger state does not show on the screen.

## Done when

1. A long Game with Swipes, edits, fired Triggers, memory entries and an uploaded image goes out and back in on a fresh install.
2. **Outside check:** the next Action in the original and in the import sends the same prompt, byte for byte.
3. The file of a Game with stored API keys and prompts holds neither. A test searches the bytes.
4. A test fails when a new stored field of a Game is missing in the file.
