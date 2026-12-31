// Package jobsuite judges a design of the Job and the busy state. Run takes only a
// `Constructor`, so the same scenarios and the same random runs score every design.
//
// A scenario drives one Engine through the doubles in this package inside a `testing/synctest`
// bubble, asserts what a person can see, and keeps the log that the Engine reported to its
// Observer. The suite hands all the logs to TLC at the end of Run: a log that
// `models/d1/Trace.tla` refuses fails the run, whatever the asserts said. A scenario that needs a
// state or a fault that the model does not hold is marked `untraced`, and its log is not checked.
//
// The Store and Memory doubles record plain fields and check when a Job writes. They do not
// apply the Game rules: SaveQuantifierResult fires any queued Trigger event, SetRoom
// copies ExistingRoomID, SaveMemory keeps the chunk entries and Card changes that the Job
// passes, SavePlayerChanges, ResetPlayerField, and SetCardChangeUndone keep player-card edits
// and undo flags, and the other writes keep no Swipe state or lore anchors. A green run here
// does not prove the product's rules; those are tested in internal/application/jobsteps and
// internal/scenarios.
package jobsuite
