# Editor prototype (throwaway)

**Question** (ticket `issues/05-prototype-place-and-layout-of-the-editor.md`): how does a World's page lay out its Characters, World Personas and Triggers; how does the panel of free Personas look; where does the copy control sit; and how does the Character / Persona editor lay out card text, relationships, inventory, linked Triggers and the two portrait slots?

Three variants answer all of it. Flip between them and pick one, or mix parts.

| Variant | World page | Free Personas | Copy | Editor dialog |
|---|---|---|---|---|
| A — Stacked sections | Worlds list, then a page of stacked sections of short rows | A block in the Worlds list, opens its own page | Row action "Copy…" | One long form of fieldsets |
| B — Master-detail | Rail tree + read-only preview pane | A rail node | Pane header "Copy…" | Tabs: Card · Relationships & Inventory · Portrait · Triggers |
| C — Gallery | Portrait-card grid; Triggers as numbered sentences | "Personas" sub-tab | "⋯" menu on a card | Two columns: portraits left, fields right |

## Run

    python3 work/wayfinder-maps/character-and-persona-editor/assets/editor-prototype/serve.py

It regenerates `data.js` from `data/`, serves the **repo root** on `0.0.0.0:19450`, and prints
`http://localhost:19450/work/wayfinder-maps/character-and-persona-editor/assets/editor-prototype/index.html?variant=A`.
The page links the real `/assets/styles.css` and `/assets/worlds.css`. Switch variants with the yellow PROTOTYPE bar or the ←/→ keys (not while focus is in a field).

## URL parameters

- `variant=A|B|C`
- `view=worlds` (default) | `world:<world_key>` | `free`
- `sel=<kind>:<key>`: variant B only, the selected rail item (`character:gabriella`, `persona:julian`, `trigger:<key>`, or a group `characters|personas|triggers`; `world` = the World itself)
- `open=` opens a dialog: `character:<id>`, `persona:<key>`, `trigger:<key>`, `world:<key>`, `new:character|persona|free-persona|trigger|world`, `delete:character|persona|trigger|world:<id>` (for example `delete:character:gabriella`), `copy:character|persona:<id>`
- `tab=card|relinv|portrait|triggers`: variant B only, the editor tab to open on

## Behaviour

Everything is in memory (a reload resets it). Save closes the dialog and shows "Saved (prototype)". These work: add and remove relationship and inventory rows; Trigger reorder (A and B: arrows; C: drag or arrows); portrait pick and upload (a chosen file previews in the browser, Cancel discards it, PNG/JPEG/WebP up to 10 MB are checked); copy (asks only for the target, refused on a name clash, then opens the copy's editor); deletes (a Character delete really removes it).

## What is invented (tagged `prototype: true` in `data.js`, badge "prototype data" in the UI)

- Game counts and Game names for Redmist Estate and Death Flag.
- The Games that use the Persona Julian (so a Persona delete is refused).
- One flagged relationship: Gabriella → `bernard` (no such Character).
- Three Triggers added after the real one: Carla Checks In, Jezebel and the Ledger, and The Portrait of Bernard (names Character `bernard`, flagged "never fires").
- Two free Personas (Mara Vale, Julian).
- One "uploaded" image in the picker (a stand-in picture).

Real: Worlds, Rooms, Characters, World Personas, the one real Trigger, and the seed images from `data/`.

## Files

`serve.py` (server and data generator) · `index.html` · `proto-core.js` (state, URL, dialog, switcher) · `proto-widgets.js` (portrait slot, card text, rows, Trigger editor, World editor, delete and copy dialogs: shared form parts, no page layout) · `variant-{a,b,c}.js` and `.css` (page layouts and editors of each variant, kept separate) · `proto.css` · `data.js` (generated; do not edit).

**Throwaway: delete this folder after the owner picks.**
