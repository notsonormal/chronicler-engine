package scenarios_test

import (
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
)

func quickSetupForm() url.Values {
	return url.Values{
		"name":                  {"The Quiet Harbour"},
		"description":           {"A fishing town that has not seen a ship in a year."},
		"room":                  {"Harbour Office"},
		"room_description":      {"Salt on the windows."},
		"character":             {"Mara"},
		"character_description": {"Keeps the harbour book."},
		"persona":               {"Ilan"},
		"persona_description":   {""},
		"opening":               {"The bell on the quay rings once."},
	}
}

func worldPageURI(key ident.WorldKey, extra string) string {
	return "/screen?parts=worlds&world_address=" + url.QueryEscape("world/"+string(key)) + extra
}

// [docs/specs/worlds.md] SCENARIO: 5
func TestTheQuickSetupScreenHoldsTheFieldsThatItPosts(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())

	body := getHTML(t, a, "/screen?parts=worlds&world_address=quick-setup")

	contains(t, body, `data-world-address="quick-setup"`, `hx-post="/quick-setup"`, ">Create World</button>", "Starting scenario")
	for field := range quickSetupForm() {
		contains(t, body, `name="`+field+`"`)
	}
}

// [docs/specs/worlds.md] SCENARIO: 37
func TestTheWorldPageHoldsNoSpoilersUntilTheyAreAskedFor(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) { *s = shipped }))
	hidden := []string{"Octal", "Katryn", "Missing (Chapter 6)", "laurie_is_gone"}

	page := getHTML(t, a, worldPageURI("the_pk_girl", ""))

	contains(t, page, `data-world-address="world/the_pk_girl"`, "Show spoilers", "Starting scenarios", "An Evening of Incident (Chapter 1)")
	for _, name := range hidden {
		if strings.Contains(page, name) {
			t.Errorf("the page without spoilers holds %q", name)
		}
	}
	if strings.Contains(strings.ToLower(page), "octal") || strings.Contains(strings.ToLower(page), "katryn") {
		t.Error("the page without spoilers holds a hidden key")
	}

	contains(t, getHTML(t, a, worldPageURI("the_pk_girl", "&spoilers=1")), "Octal", "Katryn", "Missing (Chapter 6)", "Hide spoilers")
}

// [docs/specs/worlds.md] SCENARIO: 38
func TestQuickSetupMakesAWorldThatAGameCanStartIn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	before := a.Screen("worlds")

	refused := quickSetupForm()
	refused.Set("persona", "  ")
	if rec := a.Post("/quick-setup", refused); rec.Code != http.StatusBadRequest {
		t.Fatalf("Quick setup without a Persona name = %d, want 400", rec.Code)
	}
	if after := a.Screen("worlds"); after != before {
		t.Fatalf("a refused Quick setup changed the list of Worlds:\n%s", after)
	}

	rec := a.Post("/quick-setup", quickSetupForm())

	if rec.Code != http.StatusOK {
		t.Fatalf("Quick setup = %d %s", rec.Code, rec.Body)
	}
	address := rec.Header().Get("X-Chronicler-World-Address")
	key, edits := strings.CutSuffix(strings.TrimPrefix(address, "world/"), "/edit")
	if !edits {
		t.Fatalf("address = %q, want the editor of the made World", address)
	}
	made := storedWorld(t, a, ident.WorldKey(key))
	if made.Name != "The Quiet Harbour" || len(made.Map.Rooms()) != 1 || len(made.Scenarios) != 1 {
		t.Fatalf("made World = %+v", made)
	}
	contains(t, getHTML(t, a, "/fragment/games/new?world="+key), "Ilan")
}

// [docs/specs/worlds.md] SCENARIO: 49
func TestTheWorldPageWithSpoilersShowsEveryWrittenText(t *testing.T) {
	t.Parallel()
	shipped := shippeddata.LoadShipped(t, "../../data")
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) { *s = shipped }))

	for _, w := range shipped.Worlds {
		page := html.UnescapeString(getHTML(t, a, worldPageURI(w.Key, "&spoilers=1")))
		texts := []string{w.Description, w.StoryFrame, w.WritingStyle}
		for _, s := range w.Scenarios {
			texts = append(texts, s.Description, s.Text, s.StartPremise)
		}
		for _, o := range w.Objectives {
			texts = append(texts, o.Direction)
		}
		for _, trigger := range w.Triggers {
			texts = append(texts, trigger.Text())
		}
		for _, room := range w.Map.Rooms() {
			texts = append(texts, room.Description, room.NavigationDescription)
		}
		for _, e := range w.Lorebook.Entries {
			texts = append(texts, e.Text)
		}
		var sheets []world.CardSheet
		for _, c := range shipped.Characters {
			if c.WorldKey == w.Key {
				sheets = append(sheets, c.CardSheet)
			}
		}
		for _, p := range shipped.Personas {
			if p.WorldKey == w.Key {
				sheets = append(sheets, p.CardSheet)
			}
		}
		for _, s := range sheets {
			texts = append(texts, s.Description, s.Personality, s.Scenario, s.ExampleDialogue, s.Secrets)
			for _, r := range s.Relationships {
				texts = append(texts, r.Static)
			}
		}
		player, personas := "the player", 0
		for _, p := range shipped.Personas {
			if p.WorldKey == w.Key {
				player, personas = p.Name, personas+1
			}
		}
		if personas > 1 {
			player = "the player"
		}
		for _, text := range texts {
			text = strings.ReplaceAll(text, "{{user}}", player)
			if !strings.Contains(page, text) {
				t.Errorf("the page of %s does not show %q", w.Key, text)
			}
		}
	}
}

// [docs/specs/worlds.md] SCENARIO: 50
func TestTheListOfVersionsNamesWhatEachVersionChanged(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	made := a.Post("/quick-setup", quickSetupForm())
	if made.Code != http.StatusOK {
		t.Fatalf("Quick setup = %d %s", made.Code, made.Body)
	}
	key := strings.TrimSuffix(strings.TrimPrefix(made.Header().Get("X-Chronicler-World-Address"), "world/"), "/edit")
	if rec := a.Post("/worlds/"+key+"/settings", url.Values{"description": {"A busy town."}}); rec.Code != http.StatusOK {
		t.Fatalf("save = %d %s", rec.Code, rec.Body)
	}

	list := getHTML(t, a, "/fragment/worlds/"+key+"/versions")

	contains(t, list, "Version 2, the current World", "World settings", "The World before its first edit")
}
