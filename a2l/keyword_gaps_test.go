package a2l

import (
	"testing"
)

// parseSnippet tokenizes a module body and parses it sequentially.
func parseSnippet(t *testing.T, body string) Module {
	t.Helper()
	text := "/begin PROJECT P \"\"\n/begin MODULE M \"\"\n" + body + "\n/end MODULE\n/end PROJECT\n"
	tg, err := buildTokenGeneratorFromString(text)
	if err != nil {
		t.Fatal(err)
	}
	a, err := parseA2l(&tg)
	releaseTokens()
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(a.Project.Modules) != 1 {
		t.Fatalf("%d modules", len(a.Project.Modules))
	}
	return a.Project.Modules[0]
}

// Optional keywords the parser rejected before (keyword audit against the spec).
func TestKeywordAuditGaps(t *testing.T) {
	m := parseSnippet(t, `
/begin AXIS_PTS AP "" 0x1000 NO_INPUT_QUANTITY RL 0 CM 8 0 100
  MAX_REFRESH 3 10
/end AXIS_PTS
/begin MEASUREMENT MP "" UBYTE CM 1 0 0 255
  ADDRESS_TYPE PLONG
/end MEASUREMENT
/begin TYPEDEF_MEASUREMENT TM "" UWORD CM 1 0 0 100
  ADDRESS_TYPE PWORD
/end TYPEDEF_MEASUREMENT
/begin TYPEDEF_CHARACTERISTIC TC "" ASCII RL 0 NO_COMPU_METHOD 0 255
  ENCODING UTF16
  NUMBER 10
/end TYPEDEF_CHARACTERISTIC
/begin INSTANCE I "" TC 0x2000
  LAYOUT COLUMN_DIR
  MATRIX_DIM 2 3
  /begin OVERWRITE THIS 0
    LIMITS 1 2
  /end OVERWRITE
  /begin OVERWRITE THIS 1
    PHYS_UNIT "rpm"
  /end OVERWRITE
/end INSTANCE
`)
	ap := m.AxisPts["AP"]
	if ap.maxRefresh.rate != 10 || ap.maxRefresh.scalingUnit != 3 {
		t.Errorf("AXIS_PTS MAX_REFRESH: %+v", ap.maxRefresh)
	}
	if mp := m.Measurements["MP"]; !mp.addressTypeSet || mp.addressType != PLONG {
		t.Errorf("MEASUREMENT ADDRESS_TYPE: %v", mp.addressType)
	}
	if tm := m.typeDefMeasurements["TM"]; !tm.addressTypeSet || tm.addressType != PWORD {
		t.Errorf("TYPEDEF_MEASUREMENT ADDRESS_TYPE: %v", tm.addressType)
	}
	if tc := m.typeDefCharacteristics["TC"]; tc.encoding != UTF16 || tc.number.number != 10 {
		t.Errorf("TYPEDEF_CHARACTERISTIC ENCODING: %v", tc.encoding)
	}
	in := m.instances["I"]
	if !in.layout.indexModeSet || in.layout.indexMode != ColumnDir {
		t.Errorf("INSTANCE LAYOUT: %+v", in.layout)
	}
	if len(in.overwrite) != 2 || in.overwrite[1].axisNumer != 1 {
		t.Errorf("INSTANCE OVERWRITE: %+v", in.overwrite)
	}
}

// Enum values after a keyword (ADDRESS_TYPE, ENCODING) were read from the
// keyword token itself, so every such file failed to parse.
func TestKeywordEnumValues(t *testing.T) {
	m := parseSnippet(t, `
/begin CHARACTERISTIC C "" ASCII 0x100 RL 0 NO_COMPU_METHOD 0 255
  NUMBER 8
  ENCODING UTF8
/end CHARACTERISTIC
/begin BLOB B "" 0x200 16
  ADDRESS_TYPE PBYTE
/end BLOB
/begin TYPEDEF_BLOB TB "" 16
  ADDRESS_TYPE PLONGLONG
/end TYPEDEF_BLOB
/begin TYPEDEF_STRUCTURE TS "" 8
  ADDRESS_TYPE PWORD
  /begin STRUCTURE_COMPONENT A TB 0
    ADDRESS_TYPE PLONG
  /end STRUCTURE_COMPONENT
/end TYPEDEF_STRUCTURE
/begin INSTANCE I "" TS 0x300
  ADDRESS_TYPE DIRECT
/end INSTANCE
`)
	if c := m.Characteristics["C"]; c.encoding != UTF8 {
		t.Errorf("CHARACTERISTIC ENCODING: %v", c.encoding)
	}
	if b := m.blobs["B"]; b.addressType != PBYTE {
		t.Errorf("BLOB ADDRESS_TYPE: %v", b.addressType)
	}
	if tb := m.typeDefBlobs["TB"]; tb.addressType != PLONGLONG {
		t.Errorf("TYPEDEF_BLOB ADDRESS_TYPE: %v", tb.addressType)
	}
	ts := m.typeDefStructures["TS"]
	if ts.addressType != PWORD || len(ts.structureComponent) != 1 || ts.structureComponent[0].addressType != PLONG {
		t.Errorf("TYPEDEF_STRUCTURE / STRUCTURE_COMPONENT ADDRESS_TYPE: %+v", ts)
	}
	if in := m.instances["I"]; in.addressType != DIRECT {
		t.Errorf("INSTANCE ADDRESS_TYPE: %v", in.addressType)
	}
}
