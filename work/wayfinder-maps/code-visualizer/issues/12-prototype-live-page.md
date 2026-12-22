# Prototype: live page

Type: prototype
Status: claimed
Blocked by: 03, 04, 05

## Question

Is the running dashboard itself the best place to start: click a control and see the code behind it?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Run a clone of the app with the mock model, and show the dashboard beside the code view. Do not change the app: add what is needed from outside, such as a proxy or an injected script.
- In inspect mode, a click on a control opens its request and its code path and does not send the request. In normal mode, the click works, and the view shows the path that the request took.
- Some controls are plain JavaScript and send nothing through HTMX. Show them as unknown instead of guessing.

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.
