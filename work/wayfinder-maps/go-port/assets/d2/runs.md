# D2 Walled Blind Design Runs

Date: 2026-12-20. All three seats received the exact same prompt ([prompt-full.md](prompt-full.md), 90,865 bytes, 11,233 words, 7 Go files from `internal/application/storespec`, leak check `src_paths = 0` in [leakcheck.md](leakcheck.md)) under walled `pi` invocations (`--no-context-files --no-skills --no-extensions --no-prompt-templates --no-mcp --no-approve --no-tools`).

## Canary checks

All three seats passed a walled canary check before the full runs (`canary/`): each confirmed it had zero tools and zero project context. Seat 1 (`opencode-go/glm-5.3`) initially returned `403 permission_error` while disabled in the OpenCode Go console; the owner enabled it and the canary passed.

## Full design runs

| Seat | Blind label | Model & flags | Parts | Wall time | Output size | Extracted files / raw lines (incl. blanks) | Go judge branch |
|---|---|---|---|---|---|---|---|
| Seat 1 (`glm`) | Design A (`designa`) | `opencode-go/glm-5.3` (no `--thinking`; `thinking=no`) | 2 (`design.md` + `design-cont1.md`, cut at output limit in `catalog/worlds.go`) | 933 s + 430 s = **1,363 s** (22m 43s) | 214,479 chars | 24 files, 6,041 lines (`chroniclerstore`) | `go-port/03-d2-judge-glm` |
| Seat 2 (`deepseek`) | Design B (`designb`) | `opencode-go/deepseek-v4.1-flash --thinking max` | 1 (`design.md`, completed in one shot) | **1,942 s** (32m 22s) | 151,582 chars | 16 files, 4,077 lines (`deepseek`) | `go-port/03-d2-judge-deepseek` |
| Seat 3 (`sonnet`) | Design C (`designc`) | `anthropic/claude-sonnet-5-5 --thinking high` | 2 (`design.md` + `design-cont1.md`, cut at output limit in `play/load.go`) | 742 s + 148 s = **890 s** (14m 50s) | 153,102 chars | 20 files, 3,830 lines (`chronicle`) | `go-port/03-d2-judge-sonnet` |

## Extraction notes

- **Seat 1 (`glm`):** `design.md` ended mid-line in `catalog/worlds.go`; `design-cont1.md` restarted that line under a `(continued)` header. Joined cleanly into `designs/glm/combined.md` (0 untagged blocks). Ignored the extra non-storage `// file: go.mod` block.
- **Seat 2 (`deepseek`):** Complete in one file (`designs/deepseek/design.md`, 0 untagged blocks).
- **Seat 3 (`sonnet`):** `design.md` ended mid-line in `play/load.go`; `design-cont1.md` continued from the next character. Joined cleanly into `designs/sonnet/combined.md` (0 untagged blocks). Sonnet's Q7 erratum included a replacement `ledger.go (ListLLMMessages, corrected)` block which was folded into `ledger/ledger.go` during the compile-fix pass.
