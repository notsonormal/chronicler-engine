package server_test

import (
	"strings"
	"testing"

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
	if problems := pageaddr.New(harness.New(t).Handler.Routes).CheckFiles(files); len(problems) > 0 {
		t.Fatalf("%d problem(s):\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
}
