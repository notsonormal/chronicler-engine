# The walled design runs of D1

## The canary (2026-12-19, tested)

Each seat ran from a `mktemp -d` folder with `pi --no-session --no-context-files --no-skills --no-extensions --no-prompt-templates --no-mcp --no-approve --no-tools --model <model>`, with no provider extension: pi now has both providers built in. Each model reported no callable tool and no line that names a project or a skill. The only paths are pi's own documentation and the temp folder. The answers are in `canary/`.

## The runs

- **The prompt:** `prompt-full.md` (142,247 bytes, 23,560 words): `designer-prompt.md`, then `spec.md`, `model/JobBusy.tla`, and the Go interface package at commit `85dda3d` of the Go repo branch `go-port/02-d1-interface` (`internal/application/observe/observe.go` and `internal/application/jobspec/*.go`). The leak check finds 0 Rust paths; its one flagged name is the spec file name `story_memory`.
- **The command:** the canary flags, with `--session-dir <seat>/sessions` in place of `--no-session`, so that a cut answer can be continued in the same walled session. The prompt goes in as `@task.md` with the message "Do the task in task.md.", because one shell argument holds at most 128 KiB and the prompt is larger.
- **The seats:** `opencode-go/glm-5.3-flash --thinking max`, `opencode-go/deepseek-v4.1-flash --thinking max`, `anthropic/claude-opus-5-5 --thinking xhigh`. Started together at 23:47.

## What came back

| Seat | Time | Answer | Go files | Note |
|---|---|---|---|---|
| GLM, thinking max | 18 min 44 s | 133,532 bytes | 7 (12 blocks, later blocks correct earlier ones) | complete |
| DeepSeek, thinking max | 42 min 52 s | 105,265 bytes | 5 | complete |
| Opus, thinking xhigh | 18 min 33 s | none | 0 | cut: its thinking used the whole output limit of 128,000 tokens and it wrote no text |
| Opus, thinking high | 17 min 52 s + 2 min 50 s | 50,991 + 42,659 bytes | 7 | cut once mid-file; continued in the same walled session with `cont.sh` ("Continue exactly where it stopped, with no repeat and no preamble.") |

The Opus seat ran at thinking `high` instead of `xhigh`, because at `xhigh` it spent the whole output limit on thinking. The answers are in `designs/`. `run.sh` and `cont.sh` are the scripts that ran them. `extract_design.py` writes an answer's Go files into a scratch worktree of the Go repo.
