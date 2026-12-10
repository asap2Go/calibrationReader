package a2l

import (
	"reflect"
	"testing"
)

// An object that is defined more than once is read: the last definition
// is used and the module says so, whichever parser read it.
func TestDuplicateObjectsAreWarnings(t *testing.T) {
	SetParallelism(4)
	defer SetParallelism(0)
	first := `/begin MEASUREMENT n "first" UBYTE NO_COMPU_METHOD 0 0 0 255 /end MEASUREMENT`
	second := `/begin MEASUREMENT n "second" UWORD NO_COMPU_METHOD 0 0 0 65535 /end MEASUREMENT`
	other := `/begin MEASUREMENT other "" UBYTE NO_COMPU_METHOD 0 0 0 255 /end MEASUREMENT`
	layout := `/begin RECORD_LAYOUT rl FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT`
	text := inModule(first, layout, other, second, layout)
	want := []string{
		"MEASUREMENT n: defined more than once, the last definition is used",
		"RECORD_LAYOUT rl: defined more than once, the last definition is used",
	}
	for _, parallel := range []bool{false, true} {
		a, err := parseText(text, parallel)
		if err != nil {
			t.Fatalf("parallel %v: %v", parallel, err)
		}
		m := &a.Project.Modules[0]
		if got := m.Warnings(); !reflect.DeepEqual(got, want) {
			t.Errorf("parallel %v: warnings %q, want %q", parallel, got, want)
		}
		if got := a.Warnings(); !reflect.DeepEqual(got, want) {
			t.Errorf("parallel %v: warnings of the file %q, want %q", parallel, got, want)
		}
		if d := unquote(m.Measurements["n"].longIdentifier); d != "second" {
			t.Errorf("parallel %v: the measurement that is used is %q, want the second", parallel, d)
		}
		clean, err := parseText(inModule(first, layout, other), parallel)
		if err != nil {
			t.Fatal(err)
		}
		if w := clean.Warnings(); w != nil {
			t.Errorf("parallel %v: warnings of a file without duplicates: %q", parallel, w)
		}
	}
}

// With several modules a warning names its module.
func TestWarningsNameTheModule(t *testing.T) {
	unit := `/begin UNIT u "" "" DERIVED /end UNIT `
	text := `/begin PROJECT p "" /begin MODULE one "" ` + unit + ` /end MODULE /begin MODULE two "" ` + unit + unit + ` /end MODULE /end PROJECT`
	a, err := parseText(text, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"MODULE two: UNIT u: defined more than once, the last definition is used"}
	if got := a.Warnings(); !reflect.DeepEqual(got, want) {
		t.Errorf("warnings %q, want %q", got, want)
	}
}

// The allKeywords variant of the demo defines one instance twice.
func TestWarningsOfDemo(t *testing.T) {
	for file, want := range map[string][]string{
		"../testing/ASAP2_Demo_V171.a2l":             nil,
		"../testing/ASAP2_Demo_V171_allKeywords.a2l": {"INSTANCE MyInstance: defined more than once, the last definition is used"},
	} {
		a, err := ParseFromFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Warnings(); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: warnings %q, want %q", file, got, want)
		}
	}
}
