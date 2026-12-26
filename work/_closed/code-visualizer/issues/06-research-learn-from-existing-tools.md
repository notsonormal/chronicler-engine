# Learn from tools that draw code

Type: research
Status: resolved

## Question

Which ideas from existing tools are worth trying in our prototypes, and which are known to fail?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Look at how the tools look and work, not only at their feature lists: Sourcetrail, CodeBoarding, Windsurf Codemaps, code-review-graph, Helios, CodeCharta, the call hierarchy of JetBrains and Visual Studio Code, and the tools for reviewing pull requests.
- Read what users say about them, above all why people stopped using them. Look for studies that measured whether such views help.
- Use primary sources. If a tool runs in a few minutes on the Go repo without a paid key, run it and take a screenshot.

## Done when

A report of at most two pages in `assets/`, with screenshots, a list of ideas matched to tickets 07 to 13, and a list of traps with their evidence.

## Answer

Resolved 2026-12-22. The report is [existing-tools-report.md](../assets/existing-tools-report.md), with 7 screenshots. It holds a table of ideas per ticket and a table of traps with their evidence. The coordinator opened four of its sources and they say what the report says.

The findings that change our tickets:

1. **Do not draw the whole call graph** [K]. `go-callvis` on our own Go repo gives a picture that nobody can read. Ticket 08 starts with closed packages and draws lines only for the selection.
2. **A plain call tree saved no time in a study of 33 people** [K]. Callers and callees that are always visible did, and so did one call path with a choice at each step. This is a strong hint for tickets 07 and 09.
3. **Static graphs mislead at interfaces** [K]. Every view must show direct, possible and recorded calls as different things.
4. **For a change, order by connection and keep the diff beside it** [K, small study]. Repeated nodes confuse, and changes outside functions are easy to miss. This is for ticket 11.
5. **Such tools die of friction and rare use** [K]. A prototype starts with one command and opens on the latest branch [I].

No tool or study was found that starts from a click in the running app (ticket 12). The open gap for ticket 13 is a view that joins recorded and possible calls, and task 4 over a week [G].

Not checked: the full texts of the Code Bubbles, Prodet and Reacher studies. Only `go-callvis` was run.
