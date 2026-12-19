# Grilling: decide whether to port Chronicler to Go

Type: grilling
Status: resolved
Blocked by: —

## Question

From the quick check, the first slice and its fit report, the Go tooling results and the Go-native design, does Chronicler move to Go?

## Context

- The pass numbers and the shape of the measurement are in [the map](../map.md)'s Notes.
- If the answer is yes, the port plan's open questions move from Not yet specified into tickets. Then the Rust repo gets only bug fixes and gameplay tuning (Notes, "The Rust repo during the port").
- If the answer is no, record why, and what the owner wants to do about the build instead.

## Answer

Decided by the owner on 2026-12-19, in one `/lplan` round. **Chronicler moves to Go.**

1. **Port to Go.** The Go version gets the new features. The Rust version stays playable until the Go version does everything the owner uses (3).
2. **The Rust repo during the port.** The owner keeps working on the [new-worlds](../../../wayfinder-maps/new-worlds/map.md) map in Rust, including the engine changes that map needs. All other open work in the Rust repo pauses. The port plan sorts it ([ticket 09](09-task-write-the-port-plan.md)). Bug findings and engine features go into the port as inputs. Work about Rust code only closes when the port is done. The owner said on 2026-12-19 that he works on no other map now. So the coordinator leaves the sort to the plan and adds no notes to about 150 open tickets.
3. **One switch, at full parity.** The owner plays on Rust until the Go version does everything he uses. The list comes from the specs, and the owner approves it in the port plan. A Game cannot move from one version to the other. At the switch, the Go repo becomes the main repo, and this repo becomes the private archive.
4. **Shared files have one owner.** During the port, `data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md` and the dashboard `assets/` belong to this repo. The Go repo copies them at the start of each slice, and a check in the Go repo fails when its copy differs from this repo at the recorded commit. The new-worlds work therefore reaches the Go port through this copy. At the switch, the files move to the Go repo for good.
5. **The stop rule stays, with the numbers of the fit report.** The slice is measured again at about 25 %, 50 % and 75 % of the code, the same way as in [ticket 03](03-prototype-build-the-first-go-slice-and-measure-it.md). The port pauses for the owner if the all-tests median at 3 copies is over 25 s at 25 % or 50 %, if the slowest run after a change to a shared type is over 40 s at 50 %, or if the median is over 30 s at 75 %. The six ways to cut the time in [the fit report](../assets/first-slice-fit-report.md) are used from the start. The port plan sets the size of 100 %.
6. **The text check runs `harper-ls` 3.4.0 as a helper process** ([ticket 08](08-prototype-run-harper-from-go.md)). The pop-up before Send and the dashboard do not change. The next Windows `.exe` for the owner comes with `harper-ls.exe` beside it, so he can try it on Windows.
7. **Next: [ticket 09](09-task-write-the-port-plan.md) writes the port plan.** The coordinator reviews it with `/improve-ai-plan` and `/sharpen` and brings it to the owner before any slice starts.

**Rejected:** staying on Rust; a second slice before the decision; building features in Rust until the plan is ready; freezing the content work; switching area by area; the Go repo owning the shared files now; one shared folder outside both repos; measuring only at the end or after every slice; `harper.js` in the browser; a Rust helper that wraps `harper-core`; starting the clean-room design before the plan.
