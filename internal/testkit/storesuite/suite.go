package storesuite

import (
	"os"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func Run(t *testing.T, design memstore.Design) {
	t.Helper()
	only := os.Getenv("STORESUITE_ONLY")
	groups := allGroups()
	t.Run("Scenarios", func(t *testing.T) {
		for _, g := range groups {
			t.Run(g.Name, func(t *testing.T) {
				t.Parallel()
				for _, sc := range g.Scenarios {
					if only != "" && !strings.Contains(g.Name+"/"+sc.Name, only) {
						continue
					}
					label := sc.Name
					if sc.Covers != "" {
						label += "_" + strings.ReplaceAll(sc.Covers, ",", "_")
					}
					t.Run(label, func(t *testing.T) {
						t.Parallel()
						defer func() {
							if r := recover(); r != nil {
								t.Errorf("panic in scenario or store: %v\n%s", r, debug.Stack())
							}
						}()
						sc.Run(t, design)
					})
				}
			})
		}
	})
}

func allGroups() []group {
	overlay := overlayGroup()
	overlay.Scenarios = append(overlay.Scenarios, bootSettingsScenario())

	games := gamesGroup()
	games.Scenarios = append(games.Scenarios, danglingActiveScenario())

	return []group{
		migrationsGroup(),
		lockGroup(),
		txGroup(),
		overlay,
		settingsGroup(),
		games,
		storyGroup(),
		recordsGroup(),
		recordsOfAGameGroup(),
	}
}
