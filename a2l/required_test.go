package a2l

import (
	"bytes"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

// A description file that lacks a parameter its keyword requires is
// refused, by the sequential parser and by the parallel one, and the
// error names what is missing. A list may be empty.
func TestRequiredParameters(t *testing.T) {
	SetParallelism(4)
	defer SetParallelism(0)
	measurement := `/begin MEASUREMENT m "" UBYTE NO_COMPU_METHOD 0 0 0 255 /end MEASUREMENT`
	for _, c := range []struct {
		name, file string
		want       string // part of the error, "" for a file that is read
	}{
		{"complete", inModule(measurement), ""},
		{"empty lists", inModule(`/begin FUNCTION f "" /begin REF_CHARACTERISTIC /end REF_CHARACTERISTIC /begin SUB_FUNCTION /end SUB_FUNCTION /end FUNCTION`), ""},
		{"no project", "ASAP2_VERSION 1 71\n", "no PROJECT"},
		{"project without name", `/begin PROJECT /begin MODULE m "" /end MODULE /end PROJECT`, "/end PROJECT: Name is missing"},
		{"module without name", `/begin PROJECT p "" /begin MODULE /end MODULE /end PROJECT`, "/end MODULE: Name is missing"},
		{"module without long identifier", `/begin PROJECT p "" /begin MODULE m /begin IF_DATA x /end IF_DATA /end MODULE /end PROJECT`, "/begin IF_DATA of m: LongIdentifier is missing"},
		{"measurement without upper limit", inModule(`/begin MEASUREMENT m "" UBYTE NO_COMPU_METHOD 0 0 0 /end MEASUREMENT`), "/end MEASUREMENT of m: UpperLimit is missing"},
		{"measurement without anything", inModule(`/begin MEASUREMENT /end MEASUREMENT`), "/end MEASUREMENT: Name is missing"},
		{"characteristic without limits", inModule(`/begin CHARACTERISTIC c "" VALUE 0x10 RL 0 NO_COMPU_METHOD /end CHARACTERISTIC`), "/end CHARACTERISTIC of c: LowerLimit is missing"},
		{"axis points without limits", inModule(`/begin AXIS_PTS a "" 0x10 NO_INPUT_QUANTITY RL 0 NO_COMPU_METHOD 8 /end AXIS_PTS`), "/end AXIS_PTS of a: LowerLimit is missing"},
		{"record layout without name", inModule(`/begin RECORD_LAYOUT FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT`), "/end RECORD_LAYOUT: Name is missing"},
		{"group without long identifier", inModule(`/begin GROUP g /begin REF_CHARACTERISTIC c /end REF_CHARACTERISTIC /end GROUP`), "/end GROUP of g: GroupLongIdentifier is missing"},
		{"conversion without unit", inModule(`/begin COMPU_METHOD cm "" IDENTICAL "%6.2" /end COMPU_METHOD`), "/end COMPU_METHOD of cm: Unit is missing"},
		{"table without number of pairs", inModule(`/begin COMPU_VTAB t "" TAB_VERB /end COMPU_VTAB`), "/end COMPU_VTAB of t: NumberValuePairs is missing"},
		{"formula without text", inModule(`/begin COMPU_METHOD cm "" FORM "%6.2" "" /begin FORMULA /end FORMULA /end COMPU_METHOD`), "/end FORMULA: f(x) is missing"},
		{"axis description without limits", inModule(`/begin CHARACTERISTIC c "" CURVE 0x10 RL 0 NO_COMPU_METHOD 0 1 /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 8 /end AXIS_DESCR /end CHARACTERISTIC`), "/end AXIS_DESCR: LowerLimit is missing"},
		{"interface data without name", inModule(`/begin IF_DATA /end IF_DATA`), "/end IF_DATA: Name is missing"},
		{"a keyword that does not belong into a module", inModule(measurement, `/end MEASUREMENT`), "unexpected token /end MEASUREMENT"},
		{"a keyword before the first object", `/begin PROJECT p "" /begin MODULE m "" DISPLAY_IDENTIFIER ` + measurement + ` /end MODULE /end PROJECT`, "unexpected token DISPLAY_IDENTIFIER"},
		{"a keyword between two objects", inModule(measurement, `DISPLAY_IDENTIFIER`, strings.Replace(measurement, " m ", " n ", 1)), "unexpected token DISPLAY_IDENTIFIER"},
		{"a block that is not closed", `/begin PROJECT p "" /begin MODULE m "" /begin IF_DATA x 0 /end MODULE /end PROJECT`, "unexpected end of file"},
		{"blocks of interface data that are not closed in pairs", inModule(`/begin IF_DATA x /end y /begin z 0 /end IF_DATA`, measurement), ""},
		{"a module without objects", `/begin PROJECT p "" /begin MODULE m "" /end MODULE /end PROJECT`, ""},
	} {
		for _, parallel := range []bool{false, true} {
			_, err := parseText(c.file, parallel)
			switch {
			case c.want == "" && err != nil:
				t.Errorf("%s (parallel %v): %v", c.name, parallel, err)
			case c.want != "" && err == nil:
				t.Errorf("%s (parallel %v): read without an error, want %q", c.name, parallel, c.want)
			case c.want != "" && !strings.Contains(err.Error(), c.want):
				t.Errorf("%s (parallel %v): %q, want %q", c.name, parallel, err, c.want)
			}
		}
	}
}

// The parallel parser reads a sound file itself. It hands a module to the
// sequential parser only when the module cannot be shared out; if it did
// that for every file, nothing would be wrong but the speed.
func TestParallelParserKeepsSoundFiles(t *testing.T) {
	// not the allKeywords variant: it has two objects of the same name
	text, err := readFileToString("../testing/ASAP2_Demo_V171.a2l")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	SetLogger(zerolog.New(zerolog.SyncWriter(&out)).Level(zerolog.WarnLevel))
	defer SetLogger(zerolog.Nop())
	SetParallelism(4)
	defer SetParallelism(0)
	if _, err := parseText(text, true); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "sequentially") {
		t.Errorf("the demo file was handed to the sequential parser: %s", out.String())
	}
	out.Reset()
	if _, err := parseText(inModule(`/begin IF_DATA x /end y /begin z 0 /end IF_DATA`), true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "not closed in pairs") {
		t.Errorf("no warning for blocks that are not closed in pairs: %q", out.String())
	}
}
