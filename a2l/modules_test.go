package a2l

import (
	"reflect"
	"strings"
	"testing"
)

// A project with several modules is read by one goroutine. Every module
// holds what it would hold as the only module of a file, and nothing of
// its neighbours.
func TestSeveralModules(t *testing.T) {
	text, err := readFileToString("../testing/ASAP2_Demo_V171.a2l")
	if err != nil {
		t.Fatal(err)
	}
	blocks, err := moduleBlocks(text)
	if err != nil {
		t.Fatal(err)
	}
	module := func(name string, blocks []string) string {
		return "/begin MODULE " + name + " \"\"\n" + strings.Join(blocks, "\n") + "\n/end MODULE\n"
	}
	project := func(modules ...string) string {
		return "ASAP2_VERSION 1 71\n/begin PROJECT p \"\"\n" + strings.Join(modules, "") + "/end PROJECT\n"
	}
	half := len(blocks) / 2
	parts := [][]string{blocks, blocks[:half], blocks[half:]}
	names := []string{"whole", "first_half", "second_half"}
	var modules []string
	for i := range parts {
		modules = append(modules, module(names[i], parts[i]))
	}
	for _, parallel := range []bool{false, true} {
		all, err := parseText(project(modules...), parallel)
		if err != nil {
			t.Fatal(err)
		}
		if len(all.Project.Modules) != len(parts) {
			t.Fatalf("%d modules, want %d", len(all.Project.Modules), len(parts))
		}
		for i := range parts {
			alone, err := parseText(project(modules[i]), parallel)
			if err != nil {
				t.Fatal(err)
			}
			got, want := all.Project.Modules[i], alone.Project.Modules[0]
			if got.Name != names[i] {
				t.Errorf("module %d is named %q, want %q", i, got.Name, names[i])
			}
			if where := unlike(reflect.ValueOf(got), reflect.ValueOf(want), "MODULE"); where != "" {
				t.Errorf("parallel %v: module %s among others differs from the module alone in %s", parallel, names[i], where)
			}
		}
		whole, first, second := &all.Project.Modules[0], &all.Project.Modules[1], &all.Project.Modules[2]
		// counted are objects that stand in the file: characteristics can
		// come from an instance, whose type stands in the other half
		if n := len(whole.CompuMethods); n < 10 || len(first.CompuMethods)+len(second.CompuMethods) != n {
			t.Errorf("conversions: %d in the whole module, %d and %d in its halves", n, len(first.CompuMethods), len(second.CompuMethods))
		}
		if n := len(whole.RecordLayouts); n < 10 || len(first.RecordLayouts)+len(second.RecordLayouts) != n {
			t.Errorf("record layouts: %d in the whole module, %d and %d in its halves", n, len(first.RecordLayouts), len(second.RecordLayouts))
		}
	}
}
