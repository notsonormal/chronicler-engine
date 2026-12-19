| package | prod lines | test lines | test time (s) |
|---|--:|--:|--:|
| assets | 11 | 0 |  |
| cmd/chronicler | 140 | 78 | 0.02 |
| internal/adapters/datafiles | 190 | 61 | 0.01 |
| internal/adapters/http/httpkit | 129 | 133 | 0.01 |
| internal/adapters/http/markdown | 221 | 102 | 0.01 |
| internal/adapters/http/render | 266 | 284 | 0.03 |
| internal/adapters/http/server | 438 | 239 | 0.07 |
| internal/adapters/llm | 173 | 186 | 0.06 |
| internal/adapters/llm/mock | 196 | 99 | 0.01 |
| internal/adapters/storage/catalogue | 379 | 28 | 0.08 |
| internal/adapters/storage/sqlitedb | 168 | 176 | 0.05 |
| internal/adapters/storage/stories | 379 | 44 | 0.09 |
| internal/application/busy | 315 | 219 | 0.00 |
| internal/application/calls | 306 | 251 | 0.01 |
| internal/application/games | 238 | 128 | 0.01 |
| internal/application/job | 420 | 423 | 0.02 |
| internal/application/ports | 212 | 0 |  |
| internal/application/prompt | 518 | 168 | 0.01 |
| internal/application/quantifier | 292 | 105 | 0.01 |
| internal/application/revision | 35 | 44 | 0.01 |
| internal/application/views | 511 | 152 | 0.01 |
| internal/bootstrap | 194 | 150 | 0.12 |
| internal/domain/failure | 158 | 52 | 0.00 |
| internal/domain/ident | 23 | 0 |  |
| internal/domain/preset | 175 | 22 | 0.00 |
| internal/domain/rules | 211 | 152 | 0.01 |
| internal/domain/settings | 182 | 30 | 0.01 |
| internal/domain/story | 407 | 102 | 0.01 |
| internal/domain/world | 165 | 53 | 0.01 |
| internal/guardrails | 1024 | 429 | 0.11 |
| internal/ordering | 0 | 82 | 0.01 |
| internal/promptproof | 0 | 127 | 0.05 |
| internal/scenarios/actions | 0 | 598 | 0.08 |
| internal/scenarios/changes | 0 | 135 | 0.04 |
| internal/scenarios/dashboard | 0 | 404 | 0.09 |
| internal/scenarios/failure_display | 0 | 641 | 0.09 |
| internal/scenarios/games | 0 | 548 | 0.05 |
| internal/scenarios/screen | 0 | 118 | 0.01 |
| internal/scenarios/story_log | 0 | 288 | 0.05 |
| internal/scenarios/visual_sidebar | 0 | 94 | 0.02 |
| internal/testkit/harness | 883 | 0 |  |
| internal/testkit/memstore | 393 | 24 | 0.01 |
| internal/testkit/storecontract | 484 | 0 |  |
| **total Go** | **9836** | **6969** | sum 1.26 |

Template lines (not in the counts): 124
