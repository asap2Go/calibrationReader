package a2l

import (
	"reflect"
	"strings"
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

// The allKeywords variant of the demo defines one instance twice and marks
// a CHARACTERISTIC with READ_WRITE, a keyword of other blocks.
func TestWarningsOfDemo(t *testing.T) {
	for file, want := range map[string][]string{
		"../testing/ASAP2_Demo_V171.a2l": nil,
		"../testing/ASAP2_Demo_V171_allKeywords.a2l": {
			"INSTANCE MyInstance: defined more than once, the last definition is used",
			"CHARACTERISTIC KI2: READ_WRITE is a keyword of MEASUREMENT and INSTANCE, it is ignored here",
		},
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

// READ_ONLY, READ_WRITE and RESERVED are keywords like the others: where a
// block expects a value and one of them stands there, the value is missing,
// and the keyword is not taken for it. RESERVED is a program type of a
// MEMORY_SEGMENT as well and stays one. READ_WRITE in a CHARACTERISTIC, where
// the standard does not have it, is read and noted, by both parsers.
func TestKeywordsAreNotTakenForValues(t *testing.T) {
	silent(t)
	const layout = `/begin RECORD_LAYOUT rl FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT `
	const head = `/begin CHARACTERISTIC c "" VALUE 0x10 rl 0 NO_COMPU_METHOD 0 255 `
	for what, c := range map[string]struct{ body, refused string }{
		"READ_ONLY for a display name":        {layout + head + `DISPLAY_IDENTIFIER READ_ONLY /end CHARACTERISTIC`, "unexpected token READ_ONLY"},
		"READ_ONLY for a memory segment":      {layout + head + `REF_MEMORY_SEGMENT READ_ONLY /end CHARACTERISTIC`, "unexpected token READ_ONLY"},
		"READ_WRITE for a display name":       {`/begin MEASUREMENT m "" UBYTE NO_COMPU_METHOD 0 0 0 255 DISPLAY_IDENTIFIER READ_WRITE /end MEASUREMENT`, "unexpected token READ_WRITE"},
		"READ_ONLY for the name of the users": {`/begin USER_RIGHTS READ_ONLY /end USER_RIGHTS`, "UserLevelId is missing"},
		"RESERVED for the name of a layout":   {`/begin RECORD_LAYOUT RESERVED 1 BYTE /end RECORD_LAYOUT`, "Name is missing"},
		"RESERVED for a display name":         {layout + head + `DISPLAY_IDENTIFIER RESERVED /end CHARACTERISTIC`, "unexpected token RESERVED"},
		"RESERVED for the name of a segment": {`/begin MOD_PAR "" /begin MEMORY_SEGMENT RESERVED "" DATA FLASH INTERN 0 16 -1 -1 -1 -1 -1 /end MEMORY_SEGMENT /end MOD_PAR`,
			"unexpected token RESERVED"},
		"READ_ONLY where it belongs":  {layout + head + `DISPLAY_IDENTIFIER d READ_ONLY /end CHARACTERISTIC`, ""},
		"READ_WRITE where it belongs": {`/begin MEASUREMENT m "" UBYTE NO_COMPU_METHOD 0 0 0 255 DISPLAY_IDENTIFIER d READ_WRITE /end MEASUREMENT`, ""},
		"RESERVED where it belongs":   {`/begin RECORD_LAYOUT rl FNC_VALUES 1 UBYTE ROW_DIR DIRECT RESERVED 2 BYTE /end RECORD_LAYOUT`, ""},
		"RESERVED as a program type": {`/begin MOD_PAR "" /begin MEMORY_SEGMENT seg "" RESERVED FLASH INTERN 0 16 -1 -1 -1 -1 -1 /end MEMORY_SEGMENT /end MOD_PAR`,
			""},
	} {
		for _, parallel := range []bool{false, true} {
			a, err := parseText(inModule(c.body), parallel)
			switch {
			case c.refused == "" && err != nil:
				t.Errorf("%s (parallel %v): %v", what, parallel, err)
			case c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)):
				t.Errorf("%s (parallel %v): %v, want an error with %q", what, parallel, err, c.refused)
			case c.refused == "" && a.Warnings() != nil:
				t.Errorf("%s (parallel %v): warnings %q", what, parallel, a.Warnings())
			}
		}
	}
	text := inModule(layout, head+`READ_WRITE /end CHARACTERISTIC`, `/begin CHARACTERISTIC b "" VALUE 0x11 rl 0 NO_COMPU_METHOD 0 255 READ_WRITE READ_ONLY /end CHARACTERISTIC`,
		`/begin CHARACTERISTIC a "" VALUE 0x12 rl 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC`)
	want := []string{
		"CHARACTERISTIC b: READ_WRITE is a keyword of MEASUREMENT and INSTANCE, it is ignored here",
		"CHARACTERISTIC c: READ_WRITE is a keyword of MEASUREMENT and INSTANCE, it is ignored here",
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
		if b := m.Characteristics["b"]; !b.readOnly.value {
			t.Errorf("parallel %v: READ_ONLY behind the READ_WRITE that is ignored is not read", parallel)
		}
		if seg := parseSnippet(t, `/begin MOD_PAR "" /begin MEMORY_SEGMENT seg "" RESERVED FLASH INTERN 0 16 -1 -1 -1 -1 -1 /end MEMORY_SEGMENT /end MOD_PAR`).ModPar.memorySegment; len(seg) != 1 || seg[0].prgType != reserved2 {
			t.Errorf("the segment with the program type RESERVED: %+v", seg)
		}
	}
}
