package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

const mod = guardrails.Module + "/"

func importProblems(path string, imports ...string) []string {
	return guardrails.CheckImports([]guardrails.ImportFile{{
		Path: path, Imports: imports, IsTest: strings.HasSuffix(path, "_test.go"),
	}})
}

func TestImportRules(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, file string
		imports    []string
		bad        bool
	}{
		{"domain imports domain", "internal/domain/story/a.go", []string{mod + "internal/domain/ident", "fmt"}, false},
		{"domain imports application", "internal/domain/story/a.go", []string{mod + "internal/application/ports"}, true},
		{"domain does no I/O", "internal/domain/story/a.go", []string{"net/http"}, true},
		{"domain imports a library", "internal/domain/story/a.go", []string{"github.com/yuin/goldmark"}, true},
		{"application imports domain", "internal/application/games/a.go", []string{mod + "internal/domain/story", mod + "internal/application/ports"}, false},
		{"an application test imports the mock model", "internal/application/jobs/a_test.go", []string{mod + "internal/adapters/llm/mock"}, false},
		{"an application file imports the mock model", "internal/application/jobs/a.go", []string{mod + "internal/adapters/llm/mock"}, true},
		{"application imports an adapter", "internal/application/games/a.go", []string{mod + "internal/adapters/datafiles"}, true},
		{"application test uses testkit", "internal/application/games/a_test.go", []string{mod + "internal/testkit/storetest"}, false},
		{"application code uses testkit", "internal/application/games/a.go", []string{mod + "internal/testkit/storetest"}, true},
		{"domain test uses testkit", "internal/domain/story/a_test.go", []string{mod + "internal/testkit/storetest"}, true},
		{"an application test imports memstore", "internal/application/games/a_test.go", []string{mod + "internal/adapters/storage/memstore"}, false},
		{"an application file imports memstore", "internal/application/games/a.go", []string{mod + "internal/adapters/storage/memstore"}, true},
		{"a domain test imports memstore", "internal/domain/story/a_test.go", []string{mod + "internal/adapters/storage/memstore"}, true},
		{"an adapter test imports memstore", "internal/adapters/storage/sqlite/a_test.go", []string{mod + "internal/adapters/storage/memstore"}, false},
		{"an adapter file imports memstore", "internal/adapters/storage/sqlite/a.go", []string{mod + "internal/adapters/storage/memstore"}, true},
		{"adapter imports application", "internal/adapters/http/server/a.go", []string{mod + "internal/application/views"}, false},
		{"http server prod cannot import ports", "internal/adapters/http/server/a.go", []string{mod + "internal/application/ports"}, true},
		{"http render prod cannot import ports", "internal/adapters/http/render/a.go", []string{mod + "internal/application/ports"}, true},
		{"http server test can import ports", "internal/adapters/http/server/a_test.go", []string{mod + "internal/application/ports"}, false},
		{"non-http adapter prod can import ports", "internal/adapters/storage/sqlite/a.go", []string{mod + "internal/application/ports"}, false},
		{"adapter imports bootstrap", "internal/adapters/http/server/a.go", []string{mod + "internal/bootstrap"}, true},
		{"http adapters import each other", "internal/adapters/http/server/a.go", []string{mod + "internal/adapters/http/render"}, false},
		{"storage imports another adapter", "internal/adapters/storage/sqlite/a.go", []string{mod + "internal/adapters/http/render"}, true},
		{"a server imports sqlite", "internal/adapters/http/server/a.go", []string{mod + "internal/adapters/storage/sqlite"}, true},
		{"an application imports sqlite", "internal/application/games/a.go", []string{mod + "internal/adapters/storage/sqlite"}, true},
		{"a test reads the shipped data", "internal/adapters/http/markdown/a_test.go", []string{mod + "internal/adapters/datafiles"}, false},
		{"code reads the shipped data", "internal/adapters/http/markdown/a.go", []string{mod + "internal/adapters/datafiles"}, true},
		{"sqlite opener names the driver", "internal/adapters/storage/sqlite/sqlite.go", []string{"modernc.org/sqlite"}, false},
		{"sqlite subpackage cannot name the driver", "internal/adapters/storage/sqlite/catalog/a.go", []string{"modernc.org/sqlite"}, true},
		{"sqlite opener cannot import a subpackage", "internal/adapters/storage/sqlite/sqlite.go", []string{mod + "internal/adapters/storage/sqlite/catalog"}, true},
		{"sqlite subpackages cannot import each other", "internal/adapters/storage/sqlite/play/a.go", []string{mod + "internal/adapters/storage/sqlite/catalog", mod + "internal/adapters/storage/sqlite/dbx"}, true},
		{"http server cannot import sqlite subpackage", "internal/adapters/http/server/a.go", []string{mod + "internal/adapters/storage/sqlite/catalog"}, true},
		{"legacy sqlitedb cannot name the driver", "internal/adapters/storage/sqlitedb/a.go", []string{"modernc.org/sqlite"}, true},
		{"markdown names goldmark", "internal/adapters/http/markdown/a.go", []string{"github.com/yuin/goldmark/ast"}, false},
		{"render names goldmark", "internal/adapters/http/render/a.go", []string{"github.com/yuin/goldmark"}, true},
		{"an unlisted library", "internal/adapters/http/render/a.go", []string{"github.com/some/library"}, true},
		{"bootstrap imports everything", "internal/bootstrap/a.go", []string{mod + "internal/adapters/http/server", mod + "internal/adapters/storage/sqlite", mod + "internal/wiring", mod + "assets"}, false},
		{"wiring imports domain application and non-sqlite adapters", "internal/wiring/a.go", []string{mod + "internal/domain/ident", mod + "internal/application/games", mod + "internal/adapters/http/server", mod + "internal/adapters/http/render"}, false},
		{"wiring cannot import sqlite", "internal/wiring/a.go", []string{mod + "internal/adapters/storage/sqlite"}, true},
		{"wiring cannot import bootstrap", "internal/wiring/a.go", []string{mod + "internal/bootstrap"}, true},
		{"wiring cannot import cmd", "internal/wiring/a.go", []string{mod + "cmd/chronicler"}, true},
		{"adapter cannot import wiring", "internal/adapters/http/server/a.go", []string{mod + "internal/wiring"}, true},
		{"application cannot import wiring", "internal/application/games/a.go", []string{mod + "internal/wiring"}, true},
		{"cmd imports bootstrap", "cmd/chronicler/main.go", []string{mod + "internal/bootstrap"}, false},
		{"cmd imports more", "cmd/chronicler/main.go", []string{mod + "internal/domain/ident"}, true},
		{"domain reads files", "internal/domain/story/a.go", []string{"os"}, true},
		{"domain reads an fs", "internal/domain/story/a.go", []string{"io/fs"}, true},
		{"domain opens a socket", "internal/domain/story/a.go", []string{"net"}, true},
		{"domain uses a net package", "internal/domain/story/a.go", []string{"net/url"}, true},
		{"domain uses an os package", "internal/domain/story/a.go", []string{"os/signal"}, true},
		{"domain uses a net/http package", "internal/domain/story/a.go", []string{"net/http/httptest"}, true},
		{"domain makes a syscall", "internal/domain/story/a.go", []string{"syscall"}, true},
		{"domain uses a database package", "internal/domain/story/a.go", []string{"database/sql/driver"}, true},
		{"domain walks a path", "internal/domain/story/a.go", []string{"path/filepath"}, true},
		{"application reads files", "internal/application/games/a.go", []string{"os"}, true},
		{"application uses io/fs", "internal/application/games/a.go", []string{"io/fs"}, true},
		{"application uses net/url", "internal/application/games/a.go", []string{"net/url"}, true},
		{"application test reads files", "internal/application/games/a_test.go", []string{"os"}, true},
		{"application uses the pure stdlib", "internal/application/games/a.go", []string{"time", "crypto/rand", "encoding/json", "embed", "log/slog", "io", "path"}, false},
		{"an adapter reads files", "internal/adapters/datafiles/a.go", []string{"os", "io/fs", "net/http"}, false},
		{"testkit imports anything", "internal/testkit/storetest/a.go", []string{mod + "internal/application/ports", mod + "internal/domain/story"}, false},
		{"application test cannot import harness", "internal/application/games/a_test.go", []string{mod + "internal/testkit/harness"}, true},
		{"promptproof cannot import harness", "internal/promptproof/a_test.go", []string{mod + "internal/testkit/harness"}, true},
		{"render test cannot import harness", "internal/adapters/http/render/a_test.go", []string{mod + "internal/testkit/harness"}, true},
		{"bootstrap test cannot import harness", "internal/bootstrap/a_test.go", []string{mod + "internal/testkit/harness"}, true},
		{"other testkit cannot import harness", "internal/testkit/storetest/a_test.go", []string{mod + "internal/testkit/harness"}, true},
		{"server test can import harness", "internal/adapters/http/server/a_test.go", []string{mod + "internal/testkit/harness"}, false},
		{"scenarios can import harness", "internal/scenarios/a_test.go", []string{mod + "internal/testkit/harness"}, false},
		{"harness can import harness", "internal/testkit/harness/a_test.go", []string{mod + "internal/testkit/harness"}, false},
		{"server test can import rapid", "internal/adapters/http/server/a_test.go", []string{"pgregory.net/rapid"}, false},
		{"domain test can import rapid", "internal/domain/story/a_test.go", []string{"pgregory.net/rapid"}, false},
		{"testkit non-test can import rapid", "internal/testkit/jobsuite/a.go", []string{"pgregory.net/rapid"}, false},
		{"application non-test cannot import rapid", "internal/application/games/a.go", []string{"pgregory.net/rapid"}, true},
		{"domain non-test cannot import rapid", "internal/domain/story/a.go", []string{"pgregory.net/rapid"}, true},
		{"adapter non-test cannot import rapid", "internal/adapters/http/server/a.go", []string{"pgregory.net/rapid"}, true},
		{"scenarios can import rapid", "internal/scenarios/a_test.go", []string{"pgregory.net/rapid"}, false},
		{"scenarios cannot import sqlite", "internal/scenarios/a_test.go", []string{mod + "internal/adapters/storage/sqlite"}, true},
		{"bootstrap tests can import bootstrap", "internal/bootstrap/a_test.go", []string{mod + "internal/bootstrap"}, false},
		{"guardrails cannot import adapters", "internal/guardrails/a.go", []string{mod + "internal/adapters/http/render"}, true},
		{"guardrails test cannot import adapters", "internal/guardrails/a_test.go", []string{mod + "internal/adapters/http/server"}, true},
		{"server test cannot import guardrails", "internal/adapters/http/server/routes_guard_test.go", []string{mod + "internal/guardrails"}, true},
		{"production code cannot import guardrails", "internal/adapters/http/server/routes.go", []string{mod + "internal/guardrails"}, true},
		{"another adapter test cannot import guardrails", "internal/adapters/llm/a_test.go", []string{mod + "internal/guardrails"}, true},
		{"tlc cannot import guardrails", "internal/testkit/tlc/a_test.go", []string{mod + "internal/guardrails"}, true},
		{"tlc cannot import adapters/http", "internal/testkit/tlc/a.go", []string{mod + "internal/adapters/http/server"}, true},
	}
	for _, c := range cases {
		if got := importProblems(c.file, c.imports...); (len(got) > 0) != c.bad {
			t.Errorf("%s: problems %v", c.name, got)
		}
	}
}

func TestAdapterProblemMessages(t *testing.T) {
	t.Parallel()
	got := importProblems("internal/adapters/storage/sqlite/a.go", mod+"internal/adapters/http/render")
	if len(got) == 0 {
		t.Fatal("expected adapter import violation")
	}
	for _, want := range []string{"domain", "application", "internal/adapters/http/", "internal/adapters/datafiles", "internal/adapters/llm/mock", "internal/adapters/storage/memstore"} {
		if !strings.Contains(got[0], want) {
			t.Errorf("adapter refusal %q missing %q", got[0], want)
		}
	}

	cmdGot := importProblems("internal/adapters/http/render/a.go", mod+"cmd/chronicler")
	if len(cmdGot) == 0 || !strings.Contains(cmdGot[0], "internal/adapters/datafiles") {
		t.Errorf("adapter->cmd refusal %v should state full allowlist", cmdGot)
	}
}

func TestSQLiteReachability(t *testing.T) {
	t.Parallel()

	t.Run("allowed_packages_pass", func(t *testing.T) {
		t.Parallel()
		files := []guardrails.ImportFile{
			{Path: "internal/adapters/storage/sqlite/sqlite.go", Imports: []string{"modernc.org/sqlite"}},
			{Path: "internal/testkit/storesuite/suite.go", Imports: []string{"modernc.org/sqlite"}},
			{Path: "internal/bootstrap/bootstrap.go", Imports: []string{mod + "internal/adapters/storage/sqlite"}},
			{Path: "internal/bootstrap/bootstrap_test.go", Imports: []string{mod + "internal/adapters/storage/sqlite"}, IsTest: true},
			{Path: "cmd/chronicler/main.go", Imports: []string{mod + "internal/bootstrap"}},
			{Path: "cmd/chronicler/main_test.go", Imports: []string{mod + "internal/bootstrap"}, IsTest: true},
		}
		if got := guardrails.CheckImports(files); len(got) != 0 {
			t.Fatalf("allowed packages failed: %v", got)
		}
	})

	t.Run("transitive_test_closure_fails", func(t *testing.T) {
		t.Parallel()
		files := []guardrails.ImportFile{
			{Path: "internal/adapters/storage/sqlite/sqlite.go", Imports: []string{"modernc.org/sqlite"}},
			{Path: "internal/helper/helper.go", Imports: []string{mod + "internal/adapters/storage/sqlite"}},
			{Path: "internal/scenarios/foo_test.go", Imports: []string{mod + "internal/helper"}, IsTest: true},
		}
		got := guardrails.CheckImports(files)
		if len(got) != 2 {
			t.Fatalf("expected 2 SQLite reachability problems (helper + scenarios), got %v", got)
		}
		if !strings.Contains(got[0], "internal/helper production closure reaches SQLite") {
			t.Errorf("got[0] = %q", got[0])
		}
		if !strings.Contains(got[1], "internal/scenarios test closure reaches SQLite") {
			t.Errorf("got[1] = %q", got[1])
		}
	})

	t.Run("transitive_storesuite_and_bootstrap_fail", func(t *testing.T) {
		t.Parallel()
		files := []guardrails.ImportFile{
			{Path: "internal/adapters/storage/sqlite/sqlite.go", Imports: []string{"modernc.org/sqlite"}},
			{Path: "internal/testkit/storesuite/suite.go", Imports: []string{"modernc.org/sqlite"}},
			{Path: "internal/bootstrap/bootstrap.go", Imports: []string{mod + "internal/adapters/storage/sqlite"}},
			{Path: "internal/scenarios/a_test.go", Imports: []string{mod + "internal/testkit/storesuite"}, IsTest: true},
			{Path: "internal/other/b_test.go", Imports: []string{mod + "internal/bootstrap"}, IsTest: true},
		}
		got := guardrails.CheckImports(files)
		if len(got) != 2 {
			t.Fatalf("expected 2 violations, got %v", got)
		}
		if !strings.Contains(got[0], "internal/other test closure reaches SQLite") {
			t.Errorf("got[0] = %q", got[0])
		}
		if !strings.Contains(got[1], "internal/scenarios test closure reaches SQLite") {
			t.Errorf("got[1] = %q", got[1])
		}
	})

	t.Run("wiring_reaching_sqlite_fails", func(t *testing.T) {
		t.Parallel()
		files := []guardrails.ImportFile{
			{Path: "internal/adapters/storage/sqlite/sqlite.go", Imports: []string{"modernc.org/sqlite"}},
			{Path: "internal/helper/helper.go", Imports: []string{mod + "internal/adapters/storage/sqlite"}},
			{Path: "internal/wiring/wiring.go", Imports: []string{mod + "internal/helper"}},
		}
		got := guardrails.CheckImports(files)
		found := false
		for _, v := range got {
			if strings.Contains(v, "internal/wiring production closure reaches SQLite") {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected wiring SQLite reachability violation, got %v", got)
		}
	})

	t.Run("test_only_dep_does_not_taint_importers", func(t *testing.T) {
		t.Parallel()
		files := []guardrails.ImportFile{
			{Path: "internal/adapters/storage/sqlite/sqlite.go", Imports: []string{"modernc.org/sqlite"}},
			{Path: "internal/helper/helper.go", Imports: []string{}},
			{Path: "internal/helper/helper_test.go", Imports: []string{mod + "internal/adapters/storage/sqlite"}, IsTest: true},
			{Path: "internal/scenarios/foo_test.go", Imports: []string{mod + "internal/helper"}, IsTest: true},
		}
		got := guardrails.CheckImports(files)
		if len(got) != 1 || !strings.Contains(got[0], "internal/helper test closure reaches SQLite") {
			t.Fatalf("expected only helper test-closure violation, got %v", got)
		}
	})
}

func TestStructTagRules(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, path, src string
		want            int
	}{
		{"db tag in domain fails", "internal/domain/story/a.go", "package story\ntype X struct { ID int `db:\"id\"` }\n", 1},
		{"sql tag in application fails", "internal/application/ports/a.go", "package ports\ntype X struct { Name string `sql:\"name\"` }\n", 1},
		{"both tags in domain fail", "internal/domain/world/a.go", "package world\ntype X struct { ID int `db:\"id\" sql:\"id\"` }\n", 2},
		{"json tag in domain passes", "internal/domain/story/a.go", "package story\ntype X struct { ID int `json:\"id\"` }\n", 0},
		{"db tag in storage adapter passes", "internal/adapters/storage/sqlite/a.go", "package sqlite\ntype row struct { ID int `db:\"id\"` }\n", 0},
	}
	for _, c := range cases {
		got, err := guardrails.CheckStructTags(c.path, []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(got) != c.want {
			t.Errorf("%s: got %d problems (%v), want %d", c.name, len(got), got, c.want)
		}
	}
}

func TestBudgetFailsAFileOverTheLimitAndNamesIt(t *testing.T) {
	t.Parallel()
	files := []guardrails.SourceFile{
		{Path: "internal/big/b_test.go", Lines: 2001, IsTest: true},
		{Path: "internal/big/a.go", Lines: 2001},
		{Path: "internal/many/a.go", Lines: 1500},
		{Path: "internal/many/b.go", Lines: 1500},
		{Path: "internal/many/a_test.go", Lines: 2000, IsTest: true},
		{Path: "internal/many/b_test.go", Lines: 2000, IsTest: true},
		{Path: "internal/ok/a.go", Lines: 2000},
	}
	got := guardrails.CheckBudget(files)
	if len(got) != 2 ||
		!strings.Contains(got[0], "internal/big/a.go: 2001 lines, the limit is 2000") ||
		!strings.Contains(got[1], "internal/big/b_test.go: 2001 lines, the limit is 2000") {
		t.Fatalf("%v", got)
	}
}

func hygiene(t *testing.T, path, source string) []string {
	t.Helper()
	got, err := guardrails.CheckHygiene(path, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestHygieneRules(t *testing.T) {
	t.Parallel()
	const head = "package x\nimport (\n\"testing\"\n\"time\"\n\"os\"\n)\nvar _ = os.Getenv\nvar _ = time.Now\n"
	if got := hygiene(t, "internal/x/a_test.go", head+"func TestA(t *testing.T) {\n\tt.Parallel()\n}\n"); len(got) != 0 {
		t.Errorf("a good test: %v", got)
	}
	if got := hygiene(t, "internal/x/a_test.go", head+"func TestA(t *testing.T) {\n\tx := 1\n\t_ = x\n\tt.Parallel()\n}\n"); len(got) != 1 || !strings.Contains(got[0], "t.Parallel() first") {
		t.Errorf("late Parallel: %v", got)
	}
	if got := hygiene(t, "internal/x/a_test.go", head+"func TestA(t *testing.T) {\n}\n"); len(got) != 1 {
		t.Errorf("no Parallel: %v", got)
	}
	if got := hygiene(t, "internal/x/a_test.go", head+"func TestMain(m *testing.M) {}\nfunc helper(t *testing.T) {}\n"); len(got) != 0 {
		t.Errorf("not tests: %v", got)
	}
	sleeper := head + "func TestA(t *testing.T) {\n\tt.Parallel()\n\ttime.Sleep(1)\n}\n"
	if got := hygiene(t, "internal/x/a_test.go", sleeper); len(got) != 1 || !strings.Contains(got[0], "time.Sleep") {
		t.Errorf("sleep: %v", got)
	}
	synced := "package x\nimport (\n\"testing\"\n\"testing/synctest\"\n\"time\"\n)\nfunc TestA(t *testing.T) {\n\tsynctest.Test(t, func(t *testing.T) {\n\t\ttime.Sleep(1)\n\t})\n}\n"
	if got := hygiene(t, "internal/x/a_test.go", synced); len(got) != 0 {
		t.Errorf("sleep under synctest: %v", got)
	}
	env := "package x\nimport \"os\"\nfunc f() string { return os.Getenv(\"A\") }\n"
	if got := hygiene(t, "internal/domain/x/a.go", env); len(got) != 1 {
		t.Errorf("env in domain: %v", got)
	}
	if got := hygiene(t, "internal/application/x/a.go", env); len(got) != 1 {
		t.Errorf("env in application: %v", got)
	}
	if got := hygiene(t, "internal/bootstrap/a.go", env); len(got) != 0 {
		t.Errorf("env in bootstrap: %v", got)
	}
}

func TestHygieneResolvesTheNameOfAnImport(t *testing.T) {
	t.Parallel()
	const head = "package x\nimport (\n\"testing\"\n%s\n)\n"
	with := func(imports, body string) string { return strings.Replace(head, "%s", imports, 1) + body }
	cases := []struct {
		name, imports, body string
		want                int
	}{
		{"an aliased time.Sleep", `clock "time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\tclock.Sleep(1)\n}\n", 1},
		{"time.After", `"time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\t<-time.After(1)\n}\n", 1},
		{"time.NewTimer", `"time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\t_ = time.NewTimer(1)\n}\n", 1},
		{"time.NewTicker", `"time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\t_ = time.NewTicker(1)\n}\n", 1},
		{"time.Tick", `"time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\t_ = time.Tick(1)\n}\n", 1},
		{"time.AfterFunc", `"time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\ttime.AfterFunc(1, nil)\n}\n", 1},
		{"a timer function as a value", `"time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\tf := time.Sleep\n\t_ = f\n}\n", 1},
		{"a helper that sleeps", `"time"`, "func wait() { time.Sleep(1) }\nfunc TestA(t *testing.T) {\n\tt.Parallel()\n}\n", 1},
		{"a dot import of time", `. "time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n}\n", 1},
		{"time.Now and time.Since are clocks, not timers", `"time"`, "func TestA(t *testing.T) {\n\tt.Parallel()\n\t_ = time.Since(time.Now())\n}\n", 0},
		{"a timer inside synctest.Test", "\"time\"\n\"testing/synctest\"", "func TestA(t *testing.T) {\n\tsynctest.Test(t, func(t *testing.T) {\n\t\t<-time.After(1)\n\t})\n}\n", 0},
		{"a timer inside an aliased synctest.Test", "\"time\"\nst \"testing/synctest\"", "func TestA(t *testing.T) {\n\tst.Test(t, func(t *testing.T) {\n\t\ttime.Sleep(1)\n\t})\n}\n", 0},
		{"a timer beside synctest.Test in the same function", "\"time\"\n\"testing/synctest\"", "func TestA(t *testing.T) {\n\ttime.Sleep(1)\n\tsynctest.Test(t, func(t *testing.T) {})\n}\n", 1},
		{"a timer in a helper of a file that uses synctest", "\"time\"\n\"testing/synctest\"", "func wait() { time.Sleep(1) }\nfunc TestA(t *testing.T) {\n\tsynctest.Test(t, func(t *testing.T) { wait() })\n}\n", 1},
		{"a test without Parallel in a file that uses synctest elsewhere", "\"testing/synctest\"", "func TestA(t *testing.T) {\n\tsynctest.Test(t, func(t *testing.T) {})\n}\nfunc TestB(t *testing.T) {\n}\n", 1},
		{"a synctest test needs no Parallel", "\"testing/synctest\"", "func TestA(t *testing.T) {\n\tsynctest.Test(t, func(t *testing.T) {})\n}\n", 0},
	}
	for _, c := range cases {
		if got := hygiene(t, "internal/x/a_test.go", with(c.imports, c.body)); len(got) != c.want {
			t.Errorf("%s: %d problems, want %d: %v", c.name, len(got), c.want, got)
		}
	}
	timer := "package x\nimport \"time\"\nfunc f() { <-time.After(1) }\n"
	if got := hygiene(t, "internal/testkit/harness/a.go", timer); len(got) != 1 {
		t.Errorf("a timer in testkit: %v", got)
	}
	if got := hygiene(t, "internal/adapters/llm/mock/a.go", timer); len(got) != 0 {
		t.Errorf("a timer in production code: %v", got)
	}
	env := "package x\nimport o \"os\"\nfunc f() string { return o.Getenv(\"A\") }\n"
	if got := hygiene(t, "internal/domain/x/a.go", env); len(got) != 1 {
		t.Errorf("an aliased os.Getenv in domain: %v", got)
	}
	now := "package x\nimport \"time\"\nfunc f() time.Time { return time.Now() }\n"
	if got := hygiene(t, "internal/domain/x/a.go", now); len(got) != 1 || !strings.Contains(got[0], "time.Now in domain") {
		t.Errorf("time.Now in domain: %v", got)
	}
	aliasedNow := "package x\nimport clock \"time\"\nfunc f() clock.Time { return clock.Now() }\n"
	if got := hygiene(t, "internal/domain/x/a.go", aliasedNow); len(got) != 1 || !strings.Contains(got[0], "time.Now in domain") {
		t.Errorf("aliased time.Now in domain: %v", got)
	}
	if got := hygiene(t, "internal/domain/x/a_test.go", "package x\nimport (\n\"testing\"\n\"time\"\n)\nfunc TestA(t *testing.T) {\n\tt.Parallel()\n\t_ = time.Now()\n}\n"); len(got) != 0 {
		t.Errorf("time.Now in domain test: %v", got)
	}
	if got := hygiene(t, "internal/application/x/a.go", now); len(got) != 0 {
		t.Errorf("time.Now in application: %v", got)
	}
}
