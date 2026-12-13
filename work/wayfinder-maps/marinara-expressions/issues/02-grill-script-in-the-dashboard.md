# May the dashboard load a WebGL script library?

Type: grilling (HITL)
Status: open

## Question

`PRODUCT.md` says the dashboard has no JavaScript framework. May it load one vendored script library, such as the `mesh-avatar` WebGL runtime, for the Portrait? Under which rules (vendored or not, size limit, a fallback to the still picture without WebGL2, browser tests)?

## Context

- The mesh avatar needs WebGL2 and a script (known, [survey](../assets/marinara-survey/findings.md)). A blink-and-talk picture swap can run in CSS alone (inferred).
- Read `PRODUCT.md` and `docs/diataxis/reference/frontend/dashboard.md` first.
- Use `/grilling`. If a rule changes, record it in the place that holds the frontend rules.
