# Task: judge the style by counting

Type: task
Status: resolved
Blocked by: —

## Question

Can a script without a model say which style a Narration has, whether a Game keeps it, and whether a prompt reached the style that we asked for?

## Context

The owner played "By scene, few rules" (2026-12-25). It read as snappier, but he could not name its style, and he suspects a mix of styles that nobody chose. He wants a judge that is consistent and does not depend on an agent's opinion.

## Answer

Resolved 2026-12-25. Yes for all three, but the script cannot say whether a style is good. Our Games keep one style, but it is the model's own and not a chosen one. The name of an author hardly changes it, and a concrete description changes it partly. The short paragraphs come from the preset's own rule for danger. The report is [style-by-counting.md](../assets/style-by-counting.md).

In the same work, `saffy_in_the_side_room` got the Objective `away_from_the_grey_building` and `after` 1, because it fired in the middle of the cellar fight. Its direction now also leaves the choice to free her to the player.
