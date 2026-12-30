package server_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/browserstorage"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pageaddr"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
)

func TestTheAddressesInThePageFilesNameRoutes(t *testing.T) {
	t.Parallel()
	files, err := pages.Read("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	routes := append([]server.RouteInfo{}, harness.New(t).Handler.Routes...)
	for _, r := range browserstorage.Routes() {
		routes = append(routes, server.RouteInfo{Method: r.Method, Pattern: r.Pattern})
	}
	if problems := pageaddr.New(routes).CheckFiles(files); len(problems) > 0 {
		t.Fatalf("%d problem(s):\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
}
