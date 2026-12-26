# Build: a setting that stops storing prompts

Type: build
Status: open
Blocked by: the switch to Go

## Question

Can a player keep his Games in a normal database, but no history of prompts?

## Context

- [Facts](../assets/facts.md): two code paths store a call. The failure banner reads the newest call of each Role, so the record stays.

## Plan

1. A setting in the Settings tab, off by default. A later ticket lets the server force it on.
2. When it is on, a new record holds the time, Role, model, Connection and result, but no request, no reply and no parsed text. Both paths go through one place.
3. Decide in the specs what an error text may hold. A provider can repeat a part of the prompt in its error.
4. Turning it on asks whether to delete the prompts that are already stored, and does so if the player agrees.
5. The LLM Messages tab shows a notice while the setting is on: prompts and replies are not stored. It must not claim that nothing is stored, because the story itself is.

## Done when

1. With the setting on, a test plays each kind of call, a failed one too, and finds no text of a prompt or reply in `llm_messages`.
2. After the delete, the old text is gone from the bytes of the database file and its side files too, not only from the table.
3. The failure banner works as before.
4. The notice shows when the setting is on, and only then.
