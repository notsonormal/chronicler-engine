# Decide HTTP: absent values, refusals, HTML and the Game-bound routes

Type: grilling (HITL)
Status: resolved
Blocked by: 01

## Question

What does the owner intend at these four HTTP sites?

1. **A value that is absent or does not parse: use a default, or refuse (N01).** The narrator mode is defaulted in the World handler and refused in the Games handler. An absent checkbox has three meanings. Pilot Q3 and Q8.
2. **A refusal or an error: which type, which conversion, which answer helper (N03).** Two error types, six conversions, seven answer helpers. Pilot Q4.
3. **New HTML: a template or a `format!` string, and how to escape (N09).** 24 Askama templates against `format!` builders with hand escaping and `SafeHtml::new`. Pilot Q6.
4. **A handler for the active Game: which route group (N11).** A route outside `game_bound_routes` skips the stale-Game check. A test pins the routes inside the group, but not a route that stays outside. Pilot Q7.

## Context

- For each site: read its entry in [the sites](../assets/sites-2.md): the readings, the evidence, the options. Re-check each cited line against the current tree first, because the evidence cites the tree at `dad238e1`.
- The answer for each site is its intended reading and its disposition: delete the other forms, enforce one form with a type or a guardrail, or write one rule sentence. Prefer the first two.
- For each site that touches another map, record whether this map or the other map makes the change (map Notes, "Other maps").
- The answer graduates one task ticket per site (or per group of sites that one change closes). Each task blocks [Run the closing repeat probe](08-task-closing-repeat-probe.md).
- Four sites may not fit one session. If the session runs long, resolve N01 and N03 (they share the refusal question) and split N09 and N11 into a new grilling ticket.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. World forms refuse a bad or absent value, one helper package writes each refusal, templates escape the HTML, and a test fails when a route has no declared scope. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.

## Comments

- 2026-12-20 (go-port S2, Go `main` `a11c359`): Addressed in Go shell routes via explicit `ScopeGameBound`/`ScopeGlobal` registration (`server.Routes()`), uniform `httpkit` refusal/405/415 helpers, and `html/template` escaping. Form-level 400 enforcement continues in S4/S10/S13. Left open here for the Rust repo until the switch.
