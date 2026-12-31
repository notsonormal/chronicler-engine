package objectivecheck

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Question is the <ObjectiveCheck> block that ends the prompt. It names each Objective by key
// with its done_when, rendered with vars, and never with its direction.
func Question(asked []world.Objective, vars preset.Vars) string {
	escaped := prompt.EscapeVars(vars)
	lines := make([]string, len(asked))
	for i, o := range asked {
		lines[i] = "- key: \"" + prompt.EscapeXML(string(o.Key)) + "\"\n  done_when: " + escaped.Render(prompt.EscapeXML(strings.TrimSpace(o.DoneWhen)))
	}
	return "<ObjectiveCheck>\n" +
		"For each Objective below, decide whether the story prose above (especially recent Messages and <LatestMessage>) shows that its `done_when` outcome has already happened.\n" +
		"Something planned, promised, attempted, threatened, guessed, refused, or still under way has NOT happened. Do not use a passing mention from many Messages earlier or an unrelated substitute or side track when an Objective names a concrete target.\n" +
		"For each Objective you mark `true`, quote the exact sentence from the story that shows the outcome happened.\n\n" +
		"Objectives to check:\n" +
		strings.Join(lines, "\n") + "\n\n" +
		"Respond ONLY with a JSON array of objects, one for each listed Objective:\n" +
		"[{\"key\": \"<objective_key>\", \"done\": true|false, \"quote\": \"<exact sentence from the story>\"}]\n" +
		"</ObjectiveCheck>"
}
