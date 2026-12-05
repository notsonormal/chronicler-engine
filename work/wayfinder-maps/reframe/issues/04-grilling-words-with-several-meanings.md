# Grilling: one meaning for each code word that has several

Type: grilling
Status: open

## Question

For each word below, which meaning keeps the word, and what do the other meanings become?

The words, from [the reframe report](../assets/reframe-report.md), sections 6.2, 6.3 and 9.5 (all known):

| Word | Meanings today |
|---|---|
| part | A part of a generation. A part of the screen. A prompt part. A part of the program, in the "Who Owns What" table. `CONTEXT.md` also defines Step as "one named part of a Job". |
| guard | The registry lock. The write guard of storage. A "wiring guard" test. A test guard that restores a setting. |
| hold, holder | One lock hold of the registry. The holder that makes a Game busy. The run hold. The hold of a model call in a test. |
| gate | `GameWriter` and its registry. The build gate. |
| persistence boundary | The set of files that may call `Storage`. No file lists the set. |
| seam | A port trait. A closure. A tagged test. The place of an interface, in the `codebase-design` skill. |
| scene | The Characters present, in the code (`SceneState`). A stretch of Messages, in the story memory. `CONTEXT.md` lists it as a word to avoid, twice. |
| mock | `MockBackend` answers any call. `ScriptedModel` checks its calls. |
| the verb of the Quantifier | Detect, extract, analyse, quantify and read. |

Before the questions, count the uses of each meaning in `src/`, `tests/` and `docs/`, so that each option shows its cost. Then ask the owner, word by word: keep the word for one meaning and rename the others, or leave it. Use `/domain-modeling` for a word that needs an entry in `CONTEXT.md`.

## Done when

Each word has a ruling: the meaning that keeps it, the new word for each other meaning, or "leave" with the reason. The renames are hand-off issues, one for each word, each with its count of sites.
