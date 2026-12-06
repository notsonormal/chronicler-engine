---
diataxis: reference
title: Narrator Mode
---

# Narrator Mode

## Overview

A Game plays in one of two narrator modes:

| Mode | Who writes the player character | Player input shape |
|---|---|---|
| Novel | The player writes the protagonist in prose. The narrator world-builds around it | Rich prose |
| Interactive Fiction | The player directs with terse commands. The narrator elaborates them | Terse commands ("take vase", "go north") |

Each Game owns its mode, its posture and its presets. A create takes them from the World and the mode preset registry. A reset takes them from the Game it replaces. A Game can switch mode later.

The system preset of each mode has its own role, instructions and output format. Steering and Options are the same in both modes.

## Posture

Posture is the per-game narration stance: narrative perspective and narrative tense. Posture lives on the World template. A create without Game settings copies it into the Game. One Save of the Game settings writes the Narrator Mode, the Perspective, the Tense and the presets together.

## Preset Selection

Two mechanisms decide which prompt presets a mode uses:

| Mechanism | Question it answers | Where it lives |
|---|---|---|
| Mode preset registry | Which preset is the *default* for a mode. A create without Game settings and the render of the Game settings form read it. | Settings (one JSON list of per-mode bundles) |
| Allowed modes | Which modes may *select* a preset at all | Each preset carries its own `allowed_modes` list |

The preset selects of the Game settings form hide the presets that the Mode does not allow. A create or a Save refuses a preset that the Mode does not allow. The narrate path uses the preset ids a Game already stores as they are.
