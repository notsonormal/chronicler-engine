# Hexagonal package map

Type: prototype
Status: resolved

## Question

Does a real Go package-and-import map organized by Chronicler's hexagonal architecture — with zero dropped edges, a separate interface-bindings overlay, a package/edge symbol inspector, and an open Claude chat sidebar — help the owner check whether the codebase structure matches his mental model?

## Answer

- **Commit:** `/workspace/code-map@bc25c3b` (`prototypes/package-map/`, indexed on `chronicler-engine-go@ad4735d`).
- **Start command & URL:** `PORT=19446 node prototypes/package-map/start.mjs` (`http://localhost:19446/`).
- **Screenshots:** [01-overview.png](../assets/package-map/01-overview.png), [02-server-selected.png](../assets/package-map/02-server-selected.png), [03-ports-and-bindings.png](../assets/package-map/03-ports-and-bindings.png).
- **What worked:**
  - Shows all 40 production packages (34k LOC, 204 real `package.imports`, 0 upward violations, 17 cross-package interface bindings) without transitive reduction (`implied()` removed) and without raw call-stack noise.
  - Hexagonal spatial layout: `Entry & Wiring` across the top, `Driving` (`adapters/http/*`) on the left, `Driven` (`sqlite`, `llm`, `llm/mock`, `harper`, `datafiles`) on the right, `Application` (4×4 grid ordered by real import affinity) + docked teal `Driven Ports` (`observe`, `ports`) + nested `Domain` (`Shared Inner Core`) in the center.
  - Default `Edges: Focus` keeps the overview calm; clicking any package scales the map to fit cleanly above the bottom Inspector drawer; clicking any edge lists exact symbol uses (`calls`, `typeUses`, `vars`) with `file:line`.
  - **Immediately surfaced two real structural smells in `chronicler-engine-go@ad4735d`:** (1) `internal/application/` is flat with 18 packages mixing tiny 100–300 LOC wrappers alongside 2.4–4.0k LOC subsystems (with the Job/Narration pipeline spread across 8 sibling packages); (2) `server` and `render` import driven `internal/application/ports` solely for 7 shared sentinel errors and `ports.TextCheckResult`, not for any driven interface.
- **Limits:**
  - Purely structural (module boundaries, coupling, fan-out, and seams); cannot show runtime behavior, state transitions, or database effects.
  - Owner decided to **keep `package-map` as it stands** as View 1 (Structure) and move on to separate views rather than trying to coalesce everything into one page.
