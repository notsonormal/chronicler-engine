# Build: the rules of the public demo

Type: build
Status: open
Blocked by: 07, 09

## Question

Can strangers play the demo on the owner's key without raising his cost or misusing his server?

## Context

- The owner decided: DeepSeek V4.1 Flash through OpenRouter, with $1 a day on the key. There is no limit per visitor, and no limit on a visitor's own key.
- [Facts](../assets/facts.md), sections Model and Code. Read OpenRouter's terms again first. That a demo is allowed is inferred.

## Plan

1. The instance file has a demo mode. It forces browser storage mode and the prompt setting on.
2. **The locked Connection** comes from the instance file, and its key from the environment. The visitor sees its name and model, and cannot edit, copy or delete it.
3. **The demo key works for that Connection only.** A visitor's own Connection never falls back to a key of the server, not even at the default address.
4. **A visitor's own Connection** works only with OpenRouter or OpenCode Go at their standard addresses, and only with his own key. The server refuses any other address, on save, on test, on import and on each call. It follows no redirect to another host.
5. **When the $1 is used up,** the screen says so, and offers two ways: add your own key, or come back tomorrow. Find out which status OpenRouter answers. The message must not appear for a visitor's own key.
6. **A privacy notice** before the first Action, in plain words. The saves are in this browser. The server holds the open Game in memory. The model provider receives each prompt, and the notice names it. Link what OpenRouter's terms ask for.
7. Debug routes, the mock provider and Ollama are off in the demo. The text check is off too, and its setting is hidden.

## Done when

1. Tests show that the demo key goes out only with the locked model and address, whatever a visitor saves, imports or posts by hand.
2. Tests try private, local and redirecting addresses, and no request leaves the server.
3. The demo key is in no answer, save, export or log.
4. With a key whose limit is set very low, a live check shows the message for a used-up day.
5. **Outside check:** a `strong-reviewer` attacks the finished demo as a stranger would, before it goes public.
