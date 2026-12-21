---
diataxis: reference
title: HTTP Routes
---

## Overview

Generated from `src/adapters/driving/http/builders/router.rs` — re-run `python scripts/extract_http_routes.py` after any `router.rs` change. Covers `.route()` calls only. `.nest_service` (assets, data, and relative `--seed-dir` image folders) and `fallback_service` live in `router.rs` but aren't enumerated.

## Core

| Method | Path | Handler |
|--------|------|---------|
| POST | `/swipe/new` | `retry_handler` |
| POST | `/message/:id/swipe/:index` | `switch_swipe_handler` |
| POST | `/message/:id/room` | `set_room_handler` |
| POST | `/retrigger` | `retrigger_handler` |
| POST | `/reset` | `reset_handler` |
| GET | `/debug/is_busy` | `debug_is_busy_handler` |
| GET | `/` | `index_handler` |
| GET | `/debug/state` | `debug_state_handler` |
| GET | `/debug/backend` | `debug_backend_handler` |
| GET | `/fragment/message/:id/room` | `room_form_handler` |

## Action

| Method | Path | Handler |
|--------|------|---------|
| POST | `/action` | `action_handler` |
| POST | `/action/check` | `action_check_handler` |

## Autoplay

| Method | Path | Handler |
|--------|------|---------|
| POST | `/autoplay` | `start_autoplay_handler` |

## History

| Method | Path | Handler |
|--------|------|---------|
| POST | `/history/:id` | `edit_history_handler` |
| POST | `/history/delete` | `delete_history_handler` |

## Layout fragments

| Method | Path | Handler |
|--------|------|---------|
| POST | `/status/reset-busy` | `reset_busy_handler` |
| GET | `/changes` | `changes_handler` |
| GET | `/fragment/llm-messages/:id` | `llm_message_record_fragment` |

## Games

| Method | Path | Handler |
|--------|------|---------|
| POST | `/games` | `create_game_handler` |
| POST | `/games/:id/switch` | `switch_game_handler` |
| POST | `/games/:id/delete` | `delete_game_handler` |
| POST | `/games/:id/settings` | `save_game_settings_handler` |
| GET | `/fragment/games/new` | `new_game_form_handler` |
| GET | `/fragment/games/:id/settings` | `game_settings_form_handler` |

## Worlds

| Method | Path | Handler |
|--------|------|---------|
| POST | `/worlds` | `create_world_handler` |
| POST | `/worlds/:key` | `update_world_handler` |
| GET | `/fragment/worlds/new` | `new_world_form_handler` |
| GET | `/worlds/:key/edit` | `edit_world_form_handler` |
| POST | `/worlds/:key/delete` | `delete_world_handler` |

## Triggers

| Method | Path | Handler |
|--------|------|---------|
| GET | `/fragment/worlds/:key/triggers/new` | `new_trigger_form_handler` |
| GET | `/fragment/worlds/:key/triggers/:trigger_key/edit` | `edit_trigger_form_handler` |
| POST | `/worlds/:key/triggers` | `create_trigger_handler` |
| POST | `/worlds/:key/triggers/:trigger_key` | `update_trigger_handler` |
| POST | `/worlds/:key/triggers/:trigger_key/delete` | `delete_trigger_handler` |
| POST | `/worlds/:key/triggers/:trigger_key/move` | `move_trigger_handler` |

## Characters

| Method | Path | Handler |
|--------|------|---------|
| GET | `/fragment/worlds/:world_key/characters/new` | `new_character_form_handler` |
| POST | `/worlds/:world_key/characters` | `create_character_handler` |
| GET | `/fragment/worlds/:world_key/characters/:key/edit` | `edit_character_form_handler` |
| POST | `/worlds/:world_key/characters/:key` | `update_character_handler` |
| GET | `/fragment/worlds/:world_key/characters/:key/delete` | `delete_character_confirm_handler` |
| POST | `/worlds/:world_key/characters/:key/delete` | `delete_character_handler` |
| GET | `/fragment/worlds/:world_key/characters/:key/copy` | `copy_character_form_handler` |
| POST | `/worlds/:world_key/characters/:key/copy` | `copy_character_handler` |

## Personas

| Method | Path | Handler |
|--------|------|---------|
| GET | `/fragment/worlds/:world_key/personas/new` | `new_world_persona_form_handler` |
| POST | `/worlds/:world_key/personas` | `create_world_persona_handler` |
| GET | `/fragment/worlds/:world_key/personas/:key/edit` | `edit_world_persona_form_handler` |
| POST | `/worlds/:world_key/personas/:key` | `update_world_persona_handler` |
| POST | `/worlds/:world_key/personas/:key/delete` | `delete_world_persona_handler` |
| GET | `/fragment/personas/new` | `new_free_persona_form_handler` |
| POST | `/personas` | `create_free_persona_handler` |
| GET | `/fragment/worlds/:world_key/personas/:key/copy` | `copy_world_persona_form_handler` |
| GET | `/fragment/personas/:key/copy` | `copy_free_persona_form_handler` |
| POST | `/worlds/:world_key/personas/:key/copy` | `copy_world_persona_handler` |
| POST | `/personas/:key/copy` | `copy_free_persona_handler` |
| GET | `/fragment/personas/:key/edit` | `edit_free_persona_form_handler` |
| POST | `/personas/:key` | `update_free_persona_handler` |
| POST | `/personas/:key/delete` | `delete_free_persona_handler` |

## Images

| Method | Path | Handler |
|--------|------|---------|
| GET | `/images/:hash` | `image_handler` |

## Rewrite

| Method | Path | Handler |
|--------|------|---------|
| POST | `/rewrite` | `rewrite_handler` |
| POST | `/rewrite/new-draft` | `new_draft_handler` |
| POST | `/rewrite/show` | `show_draft_handler` |
| POST | `/rewrite/use` | `use_draft_handler` |

## Screen

| Method | Path | Handler |
|--------|------|---------|
| GET | `/screen` | `screen_handler` |

## Settings & connections

| Method | Path | Handler |
|--------|------|---------|
| POST | `/connections/add` | `add_connection_handler` |
| POST | `/connections/test` | `test_form_connection_handler` |
| POST | `/connections/:id/test` | `test_saved_connection_handler` |
| GET | `/fragment/connections/new` | `new_connection_form` |
| GET | `/fragment/connections/:id/edit` | `edit_connection_form` |
| POST | `/connections/:id/edit` | `edit_connection_handler` |
| POST | `/connections/:id/delete` | `delete_connection_handler` |
| POST | `/connections/set-narrator` | `set_narrator_handler` |
| POST | `/connections/set-quantifier` | `set_quantifier_handler` |
| POST | `/connections/set-objective-check` | `set_objective_check_handler` |
| POST | `/settings/text-check` | `save_text_check_handler` |

## Prompt presets

| Method | Path | Handler |
|--------|------|---------|
| POST | `/prompt-presets` | `save_preset_handler` |
| GET | `/fragment/prompt-presets/new` | `new_preset_form_handler` |
| GET | `/fragment/prompt-presets/:id/edit` | `edit_preset_form_handler` |
| GET | `/fragment/prompt-presets/:id/view` | `view_preset_form_handler` |
| POST | `/prompt-presets/:id` | `update_preset_handler` |
| POST | `/prompt-presets/:id/delete` | `delete_preset_handler` |
| POST | `/prompt-presets/:id/duplicate` | `duplicate_preset_handler` |
| POST | `/prompt-presets/:id/mode-default` | `set_mode_default_handler` |
