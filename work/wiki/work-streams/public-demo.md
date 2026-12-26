# Work stream: public demo

Goal: let anyone play the Go version at a public address without the server saving what is theirs. Also let the owner run private instances with Worlds of their own.

## Where the work lives

- Open map: [Public demo](../../wayfinder-maps/public-demo/map.md) (12 tickets, planned with the owner on 2026-12-26).
- Facts, with sources and dates: [Facts behind the plan](../../wayfinder-maps/public-demo/assets/facts.md).
- It waits for: [the switch to Go](../../wayfinder-maps/go-port/issues/19-build-close-parity-and-switch.md). Only the private repo can start earlier.

## Key context

- **OpenCode Go cannot power a public demo.** Its terms forbid use for third parties, so the demo uses OpenRouter.
- **The saves live in the browser, not on the server (owner, 2026-12-26).** An earlier design with a temporary database per visitor on the server was rejected.
