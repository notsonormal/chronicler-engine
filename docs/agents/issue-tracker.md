# Issue tracker: Local Markdown

The work records of this repo are markdown files in `work/`. They are maps, tickets, one-off issues, plans and the wiki.

Upstream skills and older records say `.scratch/`. In this repo, that means `work/`. The [path table of the move](../../work/_closed/work-records/assets/path-moves.md) gives the new path of each old `.scratch/` and `docs/plans/` path.

## Names

```
work/
├── wiki/                  the one wiki: index.md, work-streams/ and reports/
│   ├── work-streams/      consolidations of maps, issues and research per stream
│   └── reports/           standalone investigations, audits and decision records
├── plans/                 plan mode writes plans here
├── wayfinder-maps/<map>/  the open maps: map.md, other .md files, issues/, assets/
├── issues/                one-off issues, in four status folders
│   ├── pending/
│   ├── ready/
│   ├── in-progress/
│   ├── closed/
│   └── assets/            files that one-off issues link
└── _closed/<map>/         the closed maps, and the closed maps of the old layout
```

- **Map**: the plan of one piece of work, in `work/wayfinder-maps/<map>/map.md`. Its Destination is the end of that piece of work. Here, a map means a wayfinder map, not a World's map of Rooms.
- **Standing map**: a map that stays `open` until the owner retires it. Its Destination says what it keeps and what ends one pass through it. A direction it finds that needs many steps graduates into a map of its own.
- **Ticket**: one step of a map, in `work/wayfinder-maps/<map>/issues/NN-<slug>.md`, numbered from `01` in each map.
- **One-off issue**: an issue that belongs to no map, in `work/issues/<status>/NN-<slug>.md`.
- **Wiki**: indexed in `work/wiki/index.md`. Pages follow the Remember section of `.agents/skills/chief-of-staff/SKILL.md`.
- **Plan**: a file that plan mode writes in `work/plans/`. A plan that is implemented at once moves to `old-docs/archived-plans/`. A plan that must wait becomes a one-off issue in `work/issues/pending/`.
- **Closed map**: a map in `work/_closed/`. Its text is history. A later move does not change it.
- **Closed map of the old layout**: a map that closed before the move to `work/`. Its text keeps the paths of the old layout, and it can have no `Status:` line.

## Status

| Record | Path | Status |
|---|---|---|
| Map | `work/wayfinder-maps/<map>/map.md` | a `Status:` line: `open` |
| Closed map | `work/_closed/<map>/map.md` | a `Status:` line: `closed`. A closed map of the old layout can have no `Status:` line. |
| Ticket | `work/wayfinder-maps/<map>/issues/NN-<slug>.md` | a `Status:` line: `open`, `claimed` or `resolved` |
| One-off issue | `work/issues/<status>/NN-<slug>.md` | its folder: `pending/`, `ready/`, `in-progress/` or `closed/` |

A one-off issue has no `Status:` line. `triage-labels.md` maps each triage role to a folder.

## Conventions

- A map's `Status:` line is under its `Labels:` line, or under its title when it has no `Labels:` line.
- Assets that a map or a ticket links are in `work/wayfinder-maps/<map>/assets/`. Assets that a one-off issue links are in `work/issues/assets/`.
- Evidence is a file that is not committed, such as raw data or large trial output. A map keeps its evidence in `~/.local/share/chronicler-evidence/<map>/`, and a one-off issue in `~/.local/share/chronicler-evidence/issues/<NN>/`. A wiki page that needs evidence names the map or one-off issue that keeps it. Cite each file by its path from `~`, such as `~/.local/share/chronicler-evidence/<map>/summary.json`. The home folder differs between machines, and the path from `~` is the same on each.
- Evidence expires 30 days after its owner closes. A gate run then removes it, from the main checkout only. `python scripts/evidence.py` lists each evidence folder with its owner and how many days remain before it expires. A folder with no owner stays until someone gives it an owner or deletes it.
- Comments go at the bottom, under a `## Comments` heading. A ticket's resolution goes under `## Answer`, and a map's resolution goes under `## Decisions so far`.
- The gate step `validate-work-records` checks links, backticked `work/` and `old-docs/` paths, and record fields. Assets and `work/_closed/` are history, and their links are not checked.

## One-off issues

A follow-up that comes from the build of a map ticket is not a one-off issue. It goes on that map, and it blocks the next ticket that it touches (owner, 2026-11-22).

The number of a one-off issue is unique across all of `work/issues/`. A new issue takes one more than the highest number in `work/issues/`. The number stays with the issue when it moves, so `work/issues/*/NN-*` finds it.

A change of status is a move to another folder. Move the file with the script, which also rewrites the links to it:

```
python scripts/move_issue.py <NN> <pending|ready|in-progress|closed>
```

An issue built on a branch moves on that branch, so `main` and the branch never hold it in two folders.

## Closing a map

A map that closes moves to `work/_closed/`. Close it with the script:

```
python scripts/close_map.py <map> [<map> ...]
```

The script sets `Status: closed` and moves the map folder. It rewrites the links and `work/` paths to the map in the live records, `docs/`, the root `*.md` files and `.agents/skills/`. It also rewrites the links of the moved map, so that they resolve from `work/_closed/`. Close maps that link to each other in one run. The other closed maps do not change.

Open tickets can stay in a closed map.

## When a skill says "publish to the issue tracker"

Create a new one-off issue in `work/issues/pending/`, with the next free number. For a ticket of a map, create the file in `work/wayfinder-maps/<map>/issues/`.

## When a skill says "fetch the relevant ticket"

Look up a bare issue number `NN` in `work/issues/*/NN-*.md`.

## Wayfinding operations

Used by `/wayfinder`. The **map** is a file with one **child** file per ticket.

- **Map**: `work/wayfinder-maps/<map>/map.md`, with the sections Destination, Notes, Decisions so far, Not yet specified and Out of scope.
- **Child ticket**: `work/wayfinder-maps/<map>/issues/NN-<slug>.md`, numbered from `01`. A `Type:` line records the ticket type (`research`, `prototype`, `grilling`, `task` or `build`). A `Status:` line records `open`, `claimed` or `resolved`.
- **Blocking**: a `Blocked by: NN, NN` line near the top of the child body. A ticket is unblocked when every listed blocker is `resolved`.
- **Frontier**: scan `work/wayfinder-maps/<map>/issues/` for files that are open, unblocked and unclaimed. The first by number wins.
- **Claim**: set `Status: claimed` and save before any work.
- **Resolve**: append the answer under `## Answer` and set `Status: resolved`. Then add the context pointer (gist and link) to the Decisions so far of `map.md`. In parallel runs, the coordinator owns that edit.
