# Build: play a Game in each browser tab

Type: build
Status: open
Blocked by: the switch to Go

## Question

Can the owner play two Games side by side in two browser tabs, in one World or in two?

## Context

- It takes over one-off issue 01, "Open two Games in two browser tabs", which was written for the Rust version.
- Code today: [Facts](../assets/facts.md), section Code. The Jobs and Autoplay already run per Game. The server has one active Game.

## Plan

1. Write the scenarios first. They change `screen.md`, `changes.md`, `games.md` and their browser specs. Change the screen and Game-life models of `models/` where their rules name the one active Game.
2. Each tab names its Game, and every request and poll carries that name. Choose between a part of the address and the header. Prefer the address if a reload, a bookmark and a second tab then work without extra state.
3. The server acts on the named Game. The stored active Game stays only as the answer to "which Game opens when a tab names none".
4. Settle three cases in the specs. A Game is deleted or reset in one tab while another shows it. One Game is open in two tabs. A tab names a Game that is gone.
5. Settings, Worlds and presets stay shared by all tabs.

## Failure modes

- **A write reaches the wrong Game.** Every route that reads the active Game today is a candidate. Find them from `server.Routes()`, not from memory.
- **A tab shows another tab's story** after a poll, a Job or a delete.

## Done when

1. A browser test plays two Games in two tabs with overlapping Jobs, and each tab shows only its own story.
2. No product code reads the stored active Game except the choice of the first Game. A guardrail holds that.
3. **Outside check:** the owner plays two Games side by side.
