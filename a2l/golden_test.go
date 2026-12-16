package a2l_test

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/ihex32"
	"github.com/asap2Go/calibrationReader/v2/memory"
)

// update rewrites the golden files instead of comparing with them:
//
//	go test ./a2l -run TestGolden -update
var update = flag.Bool("update", false, "rewrite the golden files of TestGolden")

// TestGolden keeps what a program that shows a description file sees of it:
// the properties of the file, the list of objects with their descriptions,
// every object as its tree of properties, who refers to whom, and the texts
// of the findings and of the errors of reading values. The names of the
// properties are taken from the names of the Go types and fields, so a
// renamed field changes what such a program shows; this test makes that
// visible. A change that is meant is taken over with -update and named in
// the commit.
func TestGolden(t *testing.T) {
	cases := []struct {
		golden, a2lPath, dataPath string
		writes                    bool
	}{
		{"ASAP2_Demo_V171.txt", "../testing/ASAP2_Demo_V171.a2l", "../testing/ASAP2_Demo_V171.hex", true},
		{"ASAP2_Demo_V171_allKeywords.txt", "../testing/ASAP2_Demo_V171_allKeywords.a2l", "../testing/ASAP2_Demo_V171.hex", false},
		{"every_parameter.txt", "testdata/every_parameter.a2l", "", false},
	}
	for _, c := range cases {
		t.Run(c.golden, func(t *testing.T) {
			got := describe(t, c.a2lPath, c.dataPath, c.writes)
			path := filepath.Join("testdata", "golden", c.golden)
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run with -update to write it)", err)
			}
			// the file may have been checked out with other line ends
			want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
			if !bytes.Equal(got, want) {
				t.Errorf("%s differs from what the description shows now:\n%s", path, firstDifference(want, got))
			}
		})
	}
}

// describe writes everything TestGolden keeps about a description file,
// and with a data file the errors of reading the values of its objects
// and, with writes, of writing values that are refused.
func describe(t *testing.T, a2lPath, dataPath string, writes bool) []byte {
	t.Helper()
	a, err := a2l.ParseFromFile(a2lPath)
	if err != nil {
		t.Fatal(err)
	}
	var image *memory.Image
	if dataPath != "" {
		if image, err = ihex32.ParseFromFile(dataPath); err != nil {
			t.Fatal(err)
		}
	}
	var b bytes.Buffer
	b.WriteString("# FILE\n")
	writeProperties(&b, a.Properties(), 1)
	for _, w := range a.Warnings() {
		fmt.Fprintf(&b, "# WARNING %s\n", w)
	}
	for i := range a.Project.Modules {
		m := &a.Project.Modules[i]
		fmt.Fprintf(&b, "# MODULE %s\n", m.Name)
		for _, info := range m.Elements() {
			e, ok := m.Element(info.Kind, info.Name)
			if !ok {
				t.Errorf("%s %s is listed but not found", info.Kind, info.Name)
				continue
			}
			if e.Description != info.Description {
				t.Errorf("%s %s: the list says %q, the element %q", info.Kind, info.Name, info.Description, e.Description)
			}
			fmt.Fprintf(&b, "%s %s", info.Kind, info.Name)
			if info.Description != "" {
				fmt.Fprintf(&b, " %q", info.Description)
			}
			b.WriteByte('\n')
			writeProperties(&b, e.Properties, 1)
		}
		b.WriteString("# REFERENCED BY\n")
		refs := m.References()
		targets := make([]a2l.ElementRef, 0, len(refs))
		for r := range refs {
			targets = append(targets, r)
		}
		sort.Slice(targets, func(i, j int) bool {
			if targets[i].Kind != targets[j].Kind {
				return targets[i].Kind < targets[j].Kind
			}
			return targets[i].Name < targets[j].Name
		})
		for _, r := range targets {
			fmt.Fprintf(&b, "%s %s\n", r.Kind, r.Name)
			for _, from := range refs[r] {
				fmt.Fprintf(&b, "\t%s %s\n", from.Kind, from.Name)
			}
		}
		b.WriteString("# UNRESOLVED\n")
		for _, err := range m.UnresolvedReferences() {
			fmt.Fprintf(&b, "%v\n", err)
		}
		for _, w := range m.Warnings() {
			fmt.Fprintf(&b, "# WARNING %s\n", w)
		}
		if image == nil {
			continue
		}
		b.WriteString("# ERRORS OF READING VALUES\n")
		for _, name := range m.CalibrationObjectNames() {
			if _, err := m.ReadValues(name, image); err != nil {
				fmt.Fprintf(&b, "%v\n", err)
			}
		}
		if writes {
			writeErrors(t, &b, m, image)
		}
	}
	return b.Bytes()
}

// writeErrors writes the errors of writes that are refused: a value far
// outside the limits, one value too many, axis points in the wrong order,
// a text where a number belongs, and objects that do not exist. Every
// write goes to a copy of the image, so one cannot change what the next
// one finds.
func writeErrors(t *testing.T, b *bytes.Buffer, m *a2l.Module, image *memory.Image) {
	t.Helper()
	b.WriteString("# ERRORS OF WRITING VALUES\n")
	note := func(err error) {
		if err != nil {
			fmt.Fprintf(b, "%v\n", err)
		}
	}
	for _, name := range m.CalibrationObjectNames() {
		v, err := m.ReadValues(name, image)
		if err != nil {
			continue
		}
		if len(v.Phys) > 0 {
			far := append([]float64(nil), v.Phys...)
			far[len(far)-1] = 1e30
			note(m.WritePhys(name, copyOf(image), far, a2l.WriteOptions{}))
			note(m.WriteRaw(name, copyOf(image), append(append([]float64(nil), v.Raw...), 0), a2l.WriteOptions{}))
		}
		if len(v.Text) > 0 {
			texts := append([]string(nil), v.Text...)
			texts[0] = "no such text"
			note(m.WriteText(name, copyOf(image), texts, a2l.WriteOptions{}))
		}
		note(m.WriteString(name, copyOf(image), strings.Repeat("x", 1000), a2l.WriteOptions{}))
		for axis, ax := range v.Axes {
			if len(ax.Phys) < 2 {
				continue
			}
			reversed := make([]float64, len(ax.Phys))
			for i := range ax.Phys {
				reversed[i] = ax.Phys[len(ax.Phys)-1-i]
			}
			note(m.WriteAxisPhys(name, axis, copyOf(image), reversed, a2l.WriteOptions{}))
		}
	}
	note(m.WritePhys("NO.SUCH.OBJECT", copyOf(image), []float64{1}, a2l.WriteOptions{}))
	note(m.WriteAxisPhys("NO.SUCH.OBJECT", 0, copyOf(image), []float64{1}, a2l.WriteOptions{}))
	note(m.WriteString("NO.SUCH.OBJECT", copyOf(image), "x", a2l.WriteOptions{}))
	_, err := m.ReadValues("NO.SUCH.OBJECT", image)
	note(err)
	_, err = m.UpdateDependents(copyOf(image), []string{"NO.SUCH.OBJECT"}, a2l.WriteOptions{})
	note(err)
}

// copyOf returns a copy of a memory image that can be written.
func copyOf(image *memory.Image) *memory.Image {
	c := &memory.Image{Segments: make([]memory.Segment, len(image.Segments))}
	for i, s := range image.Segments {
		c.Segments[i] = memory.Segment{Start: s.Start, Data: append([]byte(nil), s.Data...)}
	}
	return c
}

// writeProperties writes a tree of properties, one per line, indented by
// its depth. A reference is written behind the value.
func writeProperties(b *bytes.Buffer, props []a2l.Property, depth int) {
	for _, p := range props {
		b.WriteString(strings.Repeat("\t", depth))
		b.WriteString(p.Name)
		if p.Value != "" {
			fmt.Fprintf(b, " = %q", p.Value)
		}
		if p.Ref != nil {
			fmt.Fprintf(b, " -> %s %s", p.Ref.Kind, p.Ref.Name)
		}
		b.WriteByte('\n')
		writeProperties(b, p.Children, depth+1)
	}
}

// firstDifference shows the first line in which two texts differ.
func firstDifference(want, got []byte) string {
	w, g := strings.Split(string(want), "\n"), strings.Split(string(got), "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var lw, lg string
		if i < len(w) {
			lw = w[i]
		}
		if i < len(g) {
			lg = g[i]
		}
		if lw != lg {
			return fmt.Sprintf("line %d\nwant: %s\ngot:  %s", i+1, lw, lg)
		}
	}
	return "same lines"
}
