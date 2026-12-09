package a2l

import (
	"bytes"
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

func TestFileEncoding(t *testing.T) {
	latin1 := []byte("UNIT \"\xb0C\" \"\xe4\xf6\xfc\"")
	if got := string(toUTF8(latin1)); got != "UNIT \"°C\" \"äöü\"" {
		t.Errorf("latin-1: %q", got)
	}
	utf := []byte("UNIT \"°C\"")
	if got := string(toUTF8(utf)); got != "UNIT \"°C\"" {
		t.Errorf("utf-8: %q", got)
	}
	if got := string(toUTF8(append([]byte{0xEF, 0xBB, 0xBF}, utf...))); got != "UNIT \"°C\"" {
		t.Errorf("utf-8 bom: %q", got)
	}
	u16 := []byte{0xFF, 0xFE, 'A', 0, 0xB0, 0}
	if got := string(toUTF8(u16)); got != "A°" {
		t.Errorf("utf-16le: %q", got)
	}
	u32 := []byte{0, 0, 0xFE, 0xFF, 0, 0, 0, 'A', 0, 0, 0, 0xB0}
	if got := string(toUTF8(u32)); got != "A°" {
		t.Errorf("utf-32be: %q", got)
	}
	// large input: parallel parts give the same result
	big := bytes.Repeat([]byte("ab \xb0 cd\n"), 300000)
	want := bytes.ReplaceAll(big, []byte{0xb0}, []byte("°"))
	if got := toUTF8(append([]byte(nil), big...)); !bytes.Equal(got, want) {
		t.Errorf("parallel latin-1 conversion differs")
	}
}

func TestDecodeStringEncodings(t *testing.T) {
	if s, _ := decodeString([]byte("ab\xb0\x00zz"), undefinedEncoding, MsbLast); s != "ab°" {
		t.Errorf("8 bit: %q", s)
	}
	// UTF-16/32 without BOM are big-endian regardless of the ECU byte order
	// (as in the ASAM CDF 2.1 demo); a BOM selects the order explicitly.
	if s, _ := decodeString([]byte{0, 'a', 0, 0xb0, 0, 0, 0, 'x'}, UTF16, MsbLast); s != "a°" {
		t.Errorf("utf16 default: %q", s)
	}
	if s, _ := decodeString([]byte{0xFF, 0xFE, 'a', 0, 0xb0, 0, 0, 0}, UTF16, MsbFirst); s != "a°" {
		t.Errorf("utf16 LE BOM: %q", s)
	}
	if s, _ := decodeString([]byte{0, 0, 0, 'a', 0, 0, 0x20, 0xAC}, UTF32, MsbLast); s != "a€" {
		t.Errorf("utf32 default: %q", s)
	}
	if s, _ := decodeString([]byte{0xFF, 0xFE, 0, 0, 'a', 0, 0, 0, 0xAC, 0x20, 0, 0}, UTF32, MsbFirst); s != "a€" {
		t.Errorf("utf32 LE BOM: %q", s)
	}
	if s, _ := decodeString([]byte("h\xc3\xa4\x00"), UTF8, MsbLast); s != "hä" {
		t.Errorf("utf8: %q", s)
	}
}

// Positional parameters whose Set flag was never set, so every following
// token overwrote them (MEASUREMENT conversion ended up as the upper limit).
func TestPositionalSetFlags(t *testing.T) {
	m := parseSnippet(t, `
/begin MEASUREMENT M1 "desc" UWORD CM_X 2 0.5 -10 300 /end MEASUREMENT
/begin TYPEDEF_MEASUREMENT TM "" UBYTE CM_Y 1 0 0 100 /end TYPEDEF_MEASUREMENT
/begin UNIT U1 "unit desc" "km/h" DERIVED /end UNIT
/begin FRAME F1 "frame desc" 3 100 FRAME_MEASUREMENT M1 /end FRAME
`)
	ms := m.Measurements["M1"]
	if ms.conversion != "CM_X" || ms.resolution != 2 || ms.accuracy != 0.5 || ms.lowerLimit != -10 || ms.upperLimit != 300 {
		t.Errorf("MEASUREMENT: %+v", ms)
	}
	if tm := m.typeDefMeasurements["TM"]; tm.conversion != "CM_Y" || tm.upperLimit != 100 {
		t.Errorf("TYPEDEF_MEASUREMENT: conversion %q upper %v", tm.conversion, tm.upperLimit)
	}
	if u := m.Units["U1"]; u.display != `"km/h"` || u.Type != Derived {
		t.Errorf("UNIT: %+v", u)
	}
	if f := m.frame; f.name != "F1" || f.longIdentifier != `"frame desc"` || f.scalingUnit != 3 || f.rate != 100 {
		t.Errorf("FRAME: %+v", f)
	}
}
