//go:build ignore

// Command gated_tests prints gated test filters for scripts/gate.py and scripts/tla_verify.py
// so no list of test names is kept by hand: line 1 is `-run`, then one package per line.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run scripts/gated_tests.go tlc|rapid|rapid-norace")
		os.Exit(2)
	}
	var gate guardrails.Gate
	switch os.Args[1] {
	case "tlc":
		gate = guardrails.GateTLC
	case "rapid", "rapid-norace":
		gate = guardrails.GateRapid
	default:
		fmt.Fprintf(os.Stderr, "gated_tests: unknown gate %q\n", os.Args[1])
		os.Exit(2)
	}
	repo, err := guardrails.FindRepo()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gated_tests:", err)
		os.Exit(1)
	}
	files, err := repo.GoFiles()
	if err != nil {
		fmt.Fprintln(os.Stderr, "gated_tests:", err)
		os.Exit(1)
	}
	found, err := guardrails.FindGated(files)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gated_tests:", err)
		os.Exit(1)
	}
	tests := found[gate]
	switch os.Args[1] {
	case "rapid":
		tests = guardrails.WithoutNoRace(tests)
	case "rapid-norace":
		tests = guardrails.OnlyNoRace(tests)
	}
	if len(tests) == 0 {
		fmt.Fprintf(os.Stderr, "gated_tests: no test is gated by %s: the step would run nothing\n", os.Args[1])
		os.Exit(1)
	}
	fmt.Printf("^(%s)$\n", strings.Join(guardrails.GatedNames(tests), "|"))
	for _, pkg := range guardrails.GatedPackages(tests) {
		fmt.Println("./" + pkg)
	}
}
