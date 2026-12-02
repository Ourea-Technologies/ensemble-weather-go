// SPDX-License-Identifier: BSD-2-Clause

package ensembleweather

import (
	"os"
	"strings"
	"testing"
)

// TestReadmeQuickstartIsTheExample keeps the README's quickstart identical to
// the examples CI runs (from their package clause on): its first Go block is
// examples/point-forecast/main.go, and its second, the no-key snippet, is
// examples/quickstart/main.go.
func TestReadmeQuickstartIsTheExample(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(readme), "## Quickstart")
	if !ok {
		t.Fatal("README has no Quickstart section")
	}
	for _, example := range []string{"examples/point-forecast/main.go", "examples/quickstart/main.go"} {
		var block string
		_, section, ok = strings.Cut(section, "```go\n")
		if !ok {
			t.Fatalf("README Quickstart has no Go block for %s", example)
		}
		block, section, _ = strings.Cut(section, "```")
		code, err := os.ReadFile(example)
		if err != nil {
			t.Fatal(err)
		}
		i := strings.Index(string(code), "package main")
		if i < 0 {
			t.Fatalf("%s has no package clause", example)
		}
		if block != string(code[i:]) {
			t.Errorf("README quickstart differs from %s:\n--- README\n%s\n--- example\n%s", example, block, code[i:])
		}
	}
}
