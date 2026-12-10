package a2l

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// testMem is a memory image of one contiguous block.
type testMem struct {
	base uint32
	b    []byte
}

func (m testMem) ReadBytes(addr, n uint32) ([]byte, error) {
	if addr < m.base || uint64(addr)+uint64(n) > uint64(m.base)+uint64(len(m.b)) {
		return nil, fmt.Errorf("address 0x%X not contained in data file", addr)
	}
	return m.b[addr-m.base : addr-m.base+n], nil
}

const mapLayouts = `
/begin RECORD_LAYOUT RL_MAP
  NO_AXIS_PTS_X 1 UBYTE
  NO_AXIS_PTS_Y 2 UBYTE
  AXIS_PTS_X 3 UBYTE INDEX_INCR DIRECT
  AXIS_PTS_Y 4 UBYTE INDEX_INCR DIRECT
  FNC_VALUES 5 UBYTE ROW_DIR DIRECT
/end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_MAP_SAO
  NO_AXIS_PTS_X 1 UBYTE
  NO_AXIS_PTS_Y 2 UBYTE
  AXIS_PTS_X 3 UBYTE INDEX_INCR DIRECT
  AXIS_PTS_Y 4 UBYTE INDEX_INCR DIRECT
  FNC_VALUES 5 UBYTE ROW_DIR DIRECT
  IDENTIFICATION 6 UBYTE
  STATIC_ADDRESS_OFFSETS
/end RECORD_LAYOUT
`

func mapChar(name, rl string, addr uint32) string {
	return fmt.Sprintf(`
/begin CHARACTERISTIC %s "" MAP 0x%X %s 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR
/end CHARACTERISTIC`, name, addr, rl)
}

// STATIC_ADDRESS_OFFSETS: axes keep the room of the maximum number of axis
// points, the function values are compact (2x2 of max. 3x3 here).
func TestStaticAddressOffsets(t *testing.T) {
	m := parseSnippet(t, mapLayouts+mapChar("COMPACT", "RL_MAP", 0x1000)+mapChar("SAO", "RL_MAP_SAO", 0x1100))
	mem := make([]byte, 0x200)
	copy(mem[0x000:], []byte{2, 2, 10, 20, 1, 2, 11, 12, 21, 22})
	copy(mem[0x100:], []byte{2, 2, 10, 20, 0xEE, 1, 2, 0xEE, 11, 12, 21, 22, 0xEE, 0xEE, 0xEE, 0xEE, 0xEE, 99})
	tm := testMem{0x1000, mem}
	want, err := m.ReadValues("COMPACT", tm)
	if err != nil {
		t.Fatal(err)
	}
	got, err := m.ReadValues("SAO", tm)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Raw, want.Raw) || !reflect.DeepEqual(got.Axes[0].Raw, want.Axes[0].Raw) ||
		!reflect.DeepEqual(got.Axes[1].Raw, want.Axes[1].Raw) {
		t.Fatalf("STATIC_ADDRESS_OFFSETS: got %v %v %v, want %v %v %v", got.Raw, got.Axes[0].Raw, got.Axes[1].Raw,
			want.Raw, want.Axes[0].Raw, want.Axes[1].Raw)
	}
}

// STATUS_STRING_REF texts win over the numeric conversion.
func TestStatusStringRef(t *testing.T) {
	m := parseSnippet(t, `
/begin COMPU_METHOD CM_LIN "" LINEAR "%4.0" "rpm"
  COEFFS_LINEAR 2.0 5.0
  STATUS_STRING_REF CT_STATUS
/end COMPU_METHOD
/begin COMPU_VTAB CT_STATUS "" TAB_VERB 2
  65534 "Sensor not connected"
  65535 "Signal not available"
/end COMPU_VTAB
/begin COMPU_METHOD CM_FORM "" FORM "%6.2" "-"
  /begin FORMULA "sysc(OFFS) + X1 * 2" /end FORMULA
/end COMPU_METHOD
/begin MOD_PAR ""
  SYSTEM_CONSTANT "OFFS" "10"
/end MOD_PAR
`)
	if p, text, isText, err := m.ConvertToPhys("CM_LIN", 100); err != nil || isText || p != 205 || text != "" {
		t.Errorf("numeric: %v %q %v %v", p, text, isText, err)
	}
	if _, text, isText, err := m.ConvertToPhys("CM_LIN", 65535); err != nil || !isText || text != "Signal not available" {
		t.Errorf("status: %q %v %v", text, isText, err)
	}
	if p, _, _, err := m.ConvertToPhys("CM_FORM", 3); err != nil || p != 16 {
		t.Errorf("formula with sysc: %v %v", p, err)
	}
	if m.converters["CM_FORM"] == nil || m.converters["CM_FORM"].formula == nil {
		t.Errorf("formula not compiled at parse time")
	}
}

// BYTE_ORDER at AXIS_DESCR applies to the axis points of that axis only.
func TestAxisDescrByteOrder(t *testing.T) {
	m := parseSnippet(t, `
/begin MOD_COMMON "" BYTE_ORDER MSB_LAST /end MOD_COMMON
/begin RECORD_LAYOUT RL_CURVE_W
  AXIS_PTS_X 1 UWORD INDEX_INCR DIRECT
  FNC_VALUES 2 UWORD ROW_DIR DIRECT
/end RECORD_LAYOUT
/begin CHARACTERISTIC K "" CURVE 0x1000 RL_CURVE_W 0 NO_COMPU_METHOD 0 65535
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 2 0 65535
    BYTE_ORDER MSB_FIRST
  /end AXIS_DESCR
/end CHARACTERISTIC
`)
	mem := testMem{0x1000, []byte{0x01, 0x02, 0x03, 0x04, 0x01, 0x02, 0x03, 0x04}}
	v, err := m.ReadValues("K", mem)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v.Axes[0].Raw, []float64{0x0102, 0x0304}) || !reflect.DeepEqual(v.Raw, []float64{0x0201, 0x0403}) {
		t.Fatalf("axis %v (want Motorola), values %v (want Intel)", v.Axes[0].Raw, v.Raw)
	}
}

// INSTANCE of TYPEDEF_STRUCTURE with arrays, LAYOUT, pointers and OVERWRITE.
func TestInstanceExpansion(t *testing.T) {
	m := parseSnippet(t, `
/begin RECORD_LAYOUT RL_W FNC_VALUES 1 UWORD ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_AX AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin COMPU_METHOD CM_X2 "" LINEAR "%5.1" "V" COEFFS_LINEAR 2 0 /end COMPU_METHOD
/begin TYPEDEF_CHARACTERISTIC T_W "" VALUE RL_W 0 NO_COMPU_METHOD 0 65535 /end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_AXIS T_AX "" NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 3 0 255 /end TYPEDEF_AXIS
/begin TYPEDEF_STRUCTURE T_S "" 10
  /begin STRUCTURE_COMPONENT a T_W 0 /end STRUCTURE_COMPONENT
  /begin STRUCTURE_COMPONENT m T_W 2
    MATRIX_DIM 2 2
    LAYOUT COLUMN_DIR
  /end STRUCTURE_COMPONENT
  /begin STRUCTURE_COMPONENT ax T_AX 7 /end STRUCTURE_COMPONENT
/end TYPEDEF_STRUCTURE
/begin INSTANCE S "" T_S 0x100
  MATRIX_DIM 2
  /begin OVERWRITE THIS[1].a 0
    CONVERSION CM_X2
  /end OVERWRITE
/end INSTANCE
/begin INSTANCE P "" T_W 0x200
  ADDRESS_TYPE PWORD
/end INSTANCE
`)
	// S[i] at 0x100 + 10*i: a (UWORD), m[2][2] column major from +2, ax (3 UBYTE) at +7
	mem := make([]byte, 0x120)
	w := func(off int, v uint16) { mem[off], mem[off+1] = byte(v), byte(v>>8) }
	for i := 0; i < 2; i++ {
		base := 0x100 + 10*i - 0x100
		w(base, uint16(100+i))
		w(base+2, uint16(10*i+0)) // m[0][0]
		w(base+4, uint16(10*i+1)) // m[1][0] (column major)
		w(base+6, 0)
		mem[base+7], mem[base+8], mem[base+9] = byte(1+i), byte(2+i), byte(3+i)
	}
	// P: pointer at 0x200 (Intel) to 0x118, which holds 0x4321
	mem[0x100], mem[0x101] = 0x18, 0x01
	w(0x18, 0x4321)
	tm := testMem{0x100, mem}
	check := func(name string, raw, phys []float64) {
		t.Helper()
		v, err := m.ReadValues(name, tm)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(v.Raw, raw) || phys != nil && !reflect.DeepEqual(v.Phys, phys) {
			t.Errorf("%s: raw %v phys %v, want %v %v", name, v.Raw, v.Phys, raw, phys)
		}
	}
	check("S[0].a", []float64{100}, []float64{100})
	check("S[1].a", []float64{101}, []float64{202}) // OVERWRITE CONVERSION
	check("S[1].m[1][0]", []float64{11}, nil)       // COLUMN_DIR: m[1][0] is the 2nd cell
	check("S[1].ax", []float64{2, 3, 4}, nil)
	check("P", []float64{0x4321}, nil) // ADDRESS_TYPE PWORD
	if in, ok := m.InstanceOf("S[1].ax"); !ok || in != "S" {
		t.Errorf("InstanceOf: %q %v", in, ok)
	}
	if errs := m.InstanceErrors(); len(errs) != 0 {
		t.Errorf("instance errors: %v", errs)
	}
}

// VARIANT_CODING example of the standard: 3 x 2 combinations, one forbidden.
func TestVariantCoding(t *testing.T) {
	m := parseSnippet(t, `
/begin RECORD_LAYOUT RL_B FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin CHARACTERISTIC NLLM "" VALUE 0x10 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin VARIANT_CODING
  VAR_SEPARATOR "."
  VAR_NAMING NUMERIC
  /begin VAR_CRITERION Car "Car body" Limousine Kombi Cabrio /end VAR_CRITERION
  /begin VAR_CRITERION Gear "Type of gear box" Manual Automatic /end VAR_CRITERION
  /begin VAR_FORBIDDEN_COMB Car Limousine Gear Manual /end VAR_FORBIDDEN_COMB
  /begin VAR_FORBIDDEN_COMB Car Cabrio Gear Automatic /end VAR_FORBIDDEN_COMB
  /begin VAR_CHARACTERISTIC NLLM Gear Car
    /begin VAR_ADDRESS 0x11 0x12 0x13 0x14 /end VAR_ADDRESS
  /end VAR_CHARACTERISTIC
/end VARIANT_CODING
`)
	vs := m.Variants("NLLM")
	if len(vs) != 4 || len(m.VariantErrors()) != 0 {
		t.Fatalf("variants %+v, errors %v", vs, m.VariantErrors())
	}
	// Gear first (lowest priority), Car fastest; forbidden: Manual/Limousine, Automatic/Cabrio
	want := []map[string]string{
		{"Gear": "Manual", "Car": "Kombi"}, {"Gear": "Manual", "Car": "Cabrio"},
		{"Gear": "Automatic", "Car": "Limousine"}, {"Gear": "Automatic", "Car": "Kombi"},
	}
	for i, v := range vs {
		if !reflect.DeepEqual(v.Criteria, want[i]) || v.Name != fmt.Sprintf("NLLM.%d", i) || v.Address != uint32(0x11+i) {
			t.Errorf("variant %d: %+v", i, v)
		}
	}
	n, err := m.VariantName("NLLM", map[string]string{"Car": "Limousine", "Gear": "Automatic"})
	if err != nil || n != "NLLM.2" {
		t.Fatalf("VariantName: %q %v", n, err)
	}
	mem := testMem{0x10, []byte{9, 1, 2, 3, 4}}
	if v, err := m.ReadValues(n, mem); err != nil || v.Raw[0] != 3 {
		t.Errorf("read %s: %v %v", n, v.Raw, err)
	}
	if v, err := m.ReadValues("NLLM", mem); err != nil || v.Raw[0] != 9 {
		t.Errorf("read NLLM: %v %v", v.Raw, err)
	}
}

// The errors of the variant coding come in the same order at every parse:
// by the name of the object. They came in the order of a map before, which
// FuzzParseA2L found.
func TestVariantErrorsInOrder(t *testing.T) {
	m := parseSnippet(t, `
/begin VARIANT_CODING
  /begin VAR_CRITERION Gear "" Manual Automatic /end VAR_CRITERION
  /begin VAR_CHARACTERISTIC F Gear /begin VAR_ADDRESS 0x1 0x2 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC B Gear /begin VAR_ADDRESS 0x1 0x2 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC E Gear /begin VAR_ADDRESS 0x1 0x2 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC A Gear /begin VAR_ADDRESS 0x1 0x2 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC D Gear /begin VAR_ADDRESS 0x1 0x2 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC C Gear /begin VAR_ADDRESS 0x1 0x2 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
/end VARIANT_CODING
`)
	var got []string
	for _, err := range m.VariantErrors() {
		got = append(got, strings.Fields(err.Error())[1])
	}
	if want := []string{"A:", "B:", "C:", "D:", "E:", "F:"}; !reflect.DeepEqual(got, want) {
		t.Errorf("errors about %v, want %v", got, want)
	}
}

func TestUnresolvedReferences(t *testing.T) {
	m := parseSnippet(t, `
/begin RECORD_LAYOUT RL_B FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin CHARACTERISTIC OK "" VALUE 0x10 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC BAD "" CURVE 0x10 RL_MISSING 0 CM_MISSING 0 255
  /begin AXIS_DESCR COM_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 4 0 255
    AXIS_PTS_REF AX_MISSING
  /end AXIS_DESCR
/end CHARACTERISTIC
`)
	errs := m.UnresolvedReferences()
	if len(errs) != 3 {
		t.Fatalf("got %d: %v", len(errs), errs)
	}
}

// ECU_CALIBRATION_OFFSET is added to near pointers inside records.
func TestEcuCalibrationOffset(t *testing.T) {
	m := parseSnippet(t, `
/begin MOD_PAR "" ECU_CALIBRATION_OFFSET 0x1000 /end MOD_PAR
/begin MOD_COMMON "" BYTE_ORDER MSB_LAST /end MOD_COMMON
/begin RECORD_LAYOUT RL_P FNC_VALUES 1 UBYTE ROW_DIR PWORD /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_D FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin CHARACTERISTIC K "" VALUE 0x0 RL_P 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC D "" VALUE 0x4 RL_D 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
`)
	// K: object at 0x0 + 0x1000, near pointer 0x0005 -> 0x1005; D: 0x4 + 0x1000
	mem := testMem{0x1000, []byte{0x05, 0x00, 0, 0, 7, 42}}
	if v, err := m.ReadValues("K", mem); err != nil || v.Raw[0] != 42 {
		t.Fatalf("near pointer: %v %v", v.Raw, err)
	}
	if v, err := m.ReadValues("D", mem); err != nil || v.Raw[0] != 7 {
		t.Fatalf("object address: %v %v", v.Raw, err)
	}
}

// BIT_MASK keeps the data type: no sign extension of a masked field.
func TestBitMaskSigned(t *testing.T) {
	check := func(dt DataTypeEnum, mask string, in, want float64) {
		t.Helper()
		raw := []float64{in}
		if err := applyBitMask(raw, mask, dt); err != nil || raw[0] != want {
			t.Errorf("%s mask %s on %v: got %v, want %v (%v)", dt, mask, in, raw[0], want, err)
		}
	}
	check(SWORD, "0xFFFF", -1, -1)      // full-width mask keeps the sign
	check(SWORD, "0x0FF0", 0x0FF0, 255) // field with top bit set stays positive
	check(SWORD, "0xFF00", -256, 255)   // 0xFF00 -> shifted field 0xFF
	check(SBYTE, "0x80", -128, 1)
	check(UWORD, "0xFFFF", 65535, 65535)
	check(SLONG, "0xFFFFFFFF", -2, -2)
	check(AInt64, "0xFFFFFFFFFFFFFFFF", -3, -3)
	check(UBYTE, "0x0C", 0xBA, 2)
}

// PHYS_UNIT at the object wins over the COMPU_METHOD; REF_UNIT is used when
// the COMPU_METHOD has no unit string; MOD_COMMON DEPOSIT is the default.
func TestUnitsAndDefaultDeposit(t *testing.T) {
	m := parseSnippet(t, `
/begin MOD_COMMON "" DEPOSIT DIFFERENCE /end MOD_COMMON
/begin UNIT U_KMH "" "km/h" DERIVED /end UNIT
/begin COMPU_METHOD CM_REF "" IDENTICAL "%4.1" "" REF_UNIT U_KMH /end COMPU_METHOD
/begin COMPU_METHOD CM_DEG "" IDENTICAL "%4.1" "degC" /end COMPU_METHOD
/begin RECORD_LAYOUT RL_C
  AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT
  FNC_VALUES 2 UBYTE ROW_DIR DIRECT
/end RECORD_LAYOUT
/begin CHARACTERISTIC K "" CURVE 0x10 RL_C 0 CM_DEG 0 255
  PHYS_UNIT "K"
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY CM_REF 3 0 255 /end AXIS_DESCR
/end CHARACTERISTIC
`)
	v, err := m.ReadValues("K", testMem{0x10, []byte{10, 5, 5, 1, 2, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if v.Unit != "K" || v.Axes[0].Unit != "km/h" {
		t.Errorf("units: %q %q", v.Unit, v.Axes[0].Unit)
	}
	if !reflect.DeepEqual(v.Axes[0].Raw, []float64{10, 15, 20}) {
		t.Errorf("DEPOSIT DIFFERENCE from MOD_COMMON: %v", v.Axes[0].Raw)
	}
}

func TestMeasurementInfo(t *testing.T) {
	m := parseSnippet(t, `
/begin MEASUREMENT M_ID "identical" UBYTE CM_ID 1 0 0 255 ECU_ADDRESS 0x1000 /end MEASUREMENT
/begin MEASUREMENT M_LIN "linear" UWORD CM_LIN 1 0 0 100 FORMAT "%6.3" PHYS_UNIT "bar" BIT_MASK 0x0FF0 /end MEASUREMENT
/begin MEASUREMENT M_RAT "rat" SWORD CM_RAT 1 0 -50 150 /end MEASUREMENT
/begin MEASUREMENT M_SQ "non linear" SWORD CM_SQ 1 0 0 1 /end MEASUREMENT
/begin MEASUREMENT M_NO "none" UBYTE NO_COMPU_METHOD 1 0 0 255 /end MEASUREMENT
/begin COMPU_METHOD CM_ID "" IDENTICAL "%3.0" "-" /end COMPU_METHOD
/begin COMPU_METHOD CM_LIN "" LINEAR "%8.2" "V" COEFFS_LINEAR 0.5 -10 /end COMPU_METHOD
/begin COMPU_METHOD CM_RAT "" RAT_FUNC "%8.4" "degC" COEFFS 0 2 100 0 0 1 /end COMPU_METHOD
/begin COMPU_METHOD CM_SQ "" RAT_FUNC "%8.4" "" COEFFS 1 0 0 0 0 1 /end COMPU_METHOD
`)
	if got := m.MeasurementNames(); len(got) != 5 || got[0] != "M_ID" {
		t.Fatalf("names: %v", got)
	}
	check := func(name string, linear bool, factor, offset float64, unit string, dec int) {
		t.Helper()
		mi, err := m.MeasurementInfo(name)
		if err != nil {
			t.Fatal(err)
		}
		if mi.Linear != linear || mi.Factor != factor || mi.Offset != offset || mi.Unit != unit || mi.Decimals != dec {
			t.Errorf("%s: %+v", name, mi)
		}
	}
	check("M_ID", true, 1, 0, "-", 0)
	check("M_LIN", true, 0.5, -10, "bar", 3)  // FORMAT and PHYS_UNIT of the object win
	check("M_RAT", true, 0.5, -50, "degC", 4) // raw = 2*phys + 100
	check("M_SQ", false, 0, 0, "", 4)
	check("M_NO", true, 1, 0, "", -1)
	if mi, _ := m.MeasurementInfo("M_ID"); !mi.AddressSet || mi.Address != 0x1000 {
		t.Errorf("address: %+v", mi)
	}
	if mi, _ := m.MeasurementInfo("M_LIN"); mi.BitMask != 0x0FF0 {
		t.Errorf("bit mask: %+v", mi)
	}
	if _, err := m.MeasurementInfo("NOPE"); err == nil {
		t.Error("missing measurement not reported")
	}
}

// Cases from the List of Known Issues of MCD-2 MC 1.7.1: the standard's own
// examples use keyword-like names (COMPU_METHOD BYTE / WORD, issue 3956), and
// interp() positions may be written without decimal point (issue 3973).
func TestKnownIssues(t *testing.T) {
	m := parseSnippet(t, `
/begin MOD_COMMON "" BYTE_ORDER MSB_LAST /end MOD_COMMON
/begin COMPU_METHOD BYTE "Conversion method for BYTE" RAT_FUNC "%4.1" "V" COEFFS 0 2 0 0 0 1 /end COMPU_METHOD
/begin COMPU_METHOD WORD "Conversion method for WORD" LINEAR "%4.1" "A" COEFFS_LINEAR 3 1 /end COMPU_METHOD
/begin RECORD_LAYOUT UBYTE FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_C AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT FNC_VALUES 2 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin CHARACTERISTIC A "" VALUE 0x10 UBYTE 0 BYTE 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC CURVE "" VALUE 0x10 UBYTE 0 WORD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC CU "" CURVE 0x20 RL_C 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR
/end CHARACTERISTIC
/begin CHARACTERISTIC DEP "" VALUE 0x11 UBYTE 0 NO_COMPU_METHOD 0 255
  /begin DEPENDENT_CHARACTERISTIC "interp(X1, 5, 5)" CU /end DEPENDENT_CHARACTERISTIC
/end CHARACTERISTIC
`)
	mem := testMem{0x10, []byte{10, 77, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 3, 10, 20, 30}}
	if v, err := m.ReadValues("A", mem); err != nil || v.Phys[0] != 5 || v.Unit != "V" {
		t.Errorf("COMPU_METHOD BYTE: %v %q %v", v.Phys, v.Unit, err)
	}
	if v, err := m.ReadValues("CURVE", mem); err != nil || v.Phys[0] != 31 || v.Unit != "A" {
		t.Errorf("COMPU_METHOD WORD: %v %q %v", v.Phys, v.Unit, err)
	}
	// the dependent value is read from memory; its formula is accepted
	if v, err := m.ReadValues("DEP", mem); err != nil || v.Raw[0] != 77 {
		t.Errorf("dependent: %v %v", v.Raw, err)
	}
	if errs := m.UnresolvedReferences(); len(errs) != 0 {
		t.Errorf("unresolved: %v", errs)
	}
	for _, f := range []string{"interp(X1, 3.5)", "interp(X1, 3.5, 8)", "interp(X1, 1, 2, 3, 4, 5)"} {
		if _, err := CompileFormula(f, nil); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	for _, f := range []string{"interp(X1)", "interp(3, 4)", "interp(X1, 1, 2, 3, 4, 5, 6)"} {
		if _, err := CompileFormula(f, nil); err == nil {
			t.Errorf("%s accepted", f)
		}
	}
}
