# Map: Public demo

Labels: wayfinder:map
Status: open

## Destination

Anyone can open a public address and play the Go version of Chronicler. Nothing that belongs to a visitor is written to the server's disk. The owner can also run private instances with Worlds of their own. He can move Worlds and Games between installs as files, and play several Games at once. The map closes when one public demo and two private instances run on their own addresses.

## Notes

- **Origin.** The owner asked for this on 2026-12-26 and accepted the whole plan that day in an lplan. The decisions are below. A ticket does not reopen them. A ticket that finds one wrong stops and asks the owner.
- **Go only (owner).** All work happens in the Go version. Every ticket except the private repo waits for [the switch to Go](../go-port/issues/19-build-close-parity-and-switch.md). The features change the specs, `assets/` and `data/`, and the Rust repo owns those until then.
- **The facts.** [Facts behind the plan](assets/facts.md) holds the measurements, prices, terms and code findings, each with its source and date. Check prices, terms and code paths again when a ticket starts.
- **Each ticket is useful alone.** The order is: Games in tabs, World files, Game files, browser storage, demo.
- **Specs first.** Each build ticket adds its scenarios to `docs/specs/` and its new words to `CONTEXT.md`. "Browser storage mode", "World file" and "Game file" are working names.
- **Common done-when.** The full Go gate passes, `scripts/public_check.sh` has 0 findings, the review of the repo's rules is done, and the owner approved the merge.
- **What the owner does himself.** He creates the GitHub repo, the Fly.io account and the OpenRouter key. No agent reads or stores a key.

## Decisions so far

All by the owner, 2026-12-26.

- **Browser storage mode.** The server holds an open Game in memory only. The saved copy of Games, Worlds, Personas, presets and Connections is in the visitor's browser, in IndexedDB, until the visitor clears it. A "Forget everything" button deletes it. The demo forces the mode on. Any other install can choose it.
- **An optional password encrypts the browser copy.** Without one, stories are saved unencrypted and API keys are forgotten when the tab closes. With one, everything is encrypted, API keys too. The player sets it in the Settings tab, and enters it on an unlock screen when he comes back. A normal install with a database does not encrypt API keys, because the decryption key would sit beside the database.
- **Each browser tab can play its own Game**, in the same World or different ones, on every install.
- **A World and a Game each export to one file, and import from it.** The file is a zip with the layout of `data/`. It holds no API keys and no prompts. An import never overwrites.
- **The demo's model** is DeepSeek V4.1 Flash through OpenRouter, in a locked Connection, with a cap of $1 a day on the key. OpenCode Go is ruled out by its terms. There is no limit per visitor, and no limit from us on a visitor's own key.
- **A setting stops the storage of prompts**, and the LLM Messages tab says when it is on. Browser storage mode forces it on. The list of calls stays, without prompts and replies.
- **One settings file per deployment**, which can list several data folders. Private instances ask for a password.
- **Hosting:** three small apps on Fly.io, on `fly.dev` addresses.
- **A private repo, `chronicler-engine-private`**, holds `work/`, the skills, the private Worlds and the deployment files. This repo becomes private after the switch.

## Not yet specified

- **Which Worlds and which second and third instance** the owner wants to run. The hosting ticket asks him.
- **Rate limits per visitor on the shared key.** Left out on purpose. Add one only if one visitor really uses up the day.
- **The engine inside the browser** (WebAssembly). The server would then never see a Game. It is the ideal end state, and too large now. The in-memory store and the file formats of this map would be reused.

## Out of scope

- Accounts, logins for visitors, and saves that follow a person to another device. The Game file does that by hand.
- Two people in one Game. [The future-states map](../future-states/map.md) holds that idea.
- Import of SillyTavern cards.
