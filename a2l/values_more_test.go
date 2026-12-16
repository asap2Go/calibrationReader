package a2l

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
)

// A text is written the way it is read: decodeString gives back what
// encodeString wrote, and a byte order mark that the object holds is
// kept and decides the order.
func TestEncodeStrings(t *testing.T) {
	for _, c := range []struct {
		name     string
		text     string
		encoding encodingEnum
		old      []byte
		want     []byte
	}{
		{"8 bits", "Grüße", undefinedEncoding, nil, []byte("Gr\xFC\xDFe")},
		{"UTF-8", "Grüße", UTF8, nil, []byte("Gr\xC3\xBC\xC3\x9Fe")},
		{"UTF-16", "Aä", UTF16, []byte{0, 'x'}, []byte{0, 'A', 0, 0xE4}},
		{"UTF-16 after a mark for lower byte first", "A😀", UTF16, []byte{0xFF, 0xFE, 1, 2}, []byte{0xFF, 0xFE, 'A', 0, 0x3D, 0xD8, 0x00, 0xDE}},
		{"UTF-16 after a mark for upper byte first", "A", UTF16, []byte{0xFE, 0xFF}, []byte{0xFE, 0xFF, 0, 'A'}},
		{"UTF-32", "A😀", UTF32, nil, []byte{0, 0, 0, 'A', 0, 1, 0xF6, 0}},
		{"UTF-32 after a mark for lower byte first", "A", UTF32, []byte{0xFF, 0xFE, 0, 0, 9}, []byte{0xFF, 0xFE, 0, 0, 'A', 0, 0, 0}},
		{"UTF-32 after a mark for upper byte first", "A", UTF32, []byte{0, 0, 0xFE, 0xFF}, []byte{0, 0, 0xFE, 0xFF, 0, 0, 0, 'A'}},
	} {
		got, err := encodeString(c.text, c.encoding, c.old)
		if err != nil || !bytes.Equal(got, c.want) {
			t.Errorf("%s: %X, %v; want %X", c.name, got, err, c.want)
			continue
		}
		if back, _ := decodeString(append(got, 0, 0, 0, 0), c.encoding, MsbLast); back != c.text {
			t.Errorf("%s: read again it is %q", c.name, back)
		}
	}
	if got, err := encodeString("€", undefinedEncoding, nil); err == nil {
		t.Errorf("a character of more than 8 bits without an encoding: %X", got)
	}
}

// A number is stored as the nearest one its data type has; one that
// the type cannot hold is refused.
func TestValueBits(t *testing.T) {
	for _, c := range []struct {
		value    float64
		datatype DataTypeEnum
		want     uint64
	}{
		{254.5, UBYTE, 255}, {-1, SBYTE, 0xFF}, {-32768, SWORD, 0x8000}, {65535.4, UWORD, 0xFFFF}, {-2, SLONG, 0xFFFFFFFE}, {4294967295, ULONG, 0xFFFFFFFF},
		{-1, AInt64, math.MaxUint64}, {math.MaxInt64, AInt64, math.MaxInt64}, {math.MaxUint64, AUint64, math.MaxUint64}, {1 << 63, AUint64, 1 << 63},
		{1.5, Float32Ieee, 0x3FC00000}, {-2, Float64Ieee, 0xC000000000000000},
		// 16 bits: 1, the largest number, the smallest, and what is rounded up to the next power of two
		{1, Float16Ieee, 0x3C00}, {65504, Float16Ieee, 0x7BFF}, {-65504, Float16Ieee, 0xFBFF}, {2047.9999, Float16Ieee, 0x6800}, {1e6, Float16Ieee, 0x7C00}, {0, Float16Ieee, 0},
	} {
		if got, err := valueBits(c.value, c.datatype); err != nil || got != c.want {
			t.Errorf("%v as %s: %#X, %v; want %#X", c.value, c.datatype, got, err, c.want)
		}
	}
	for _, c := range []struct {
		value    float64
		datatype DataTypeEnum
	}{
		{math.NaN(), UBYTE}, {math.Inf(1), Float64Ieee}, {256, UBYTE}, {-1, UBYTE}, {128, SBYTE}, {-32769, SWORD}, {4294967296, ULONG}, {1e20, AInt64}, {-1, AUint64}, {1e39, Float32Ieee},
		{1, DataTypeEnum("OTHER")},
	} {
		if got, err := valueBits(c.value, c.datatype); err == nil {
			t.Errorf("%v as %s: %#X", c.value, c.datatype, got)
		}
	}
}

// The identifier of the software in the description is looked for in
// the data: a data file that has another one belongs to another
// description.
func TestCheckEPK(t *testing.T) {
	module := func(epk string) Module {
		return parseSnippet(t, `/begin MOD_PAR "" `+epk+` /end MOD_PAR`)
	}
	data := make([]byte, 0x40)
	copy(data[0x10:], "SW 1.0\x00\x01")
	copy(data[0x20:], "SW 2.0")
	mem := testMem{0, data}
	for _, c := range []struct {
		name, epk string
		want      EPKCheck
	}{
		{"none", "", EPKCheck{}},
		{"an identifier without an address", `EPK "SW 2.0"`, EPKCheck{Expected: "SW 2.0"}},
		{"an address without an identifier", `ADDR_EPK 0x20`, EPKCheck{Address: []uint32{0x20}}},
		{"the identifier of the data", `EPK "SW 2.0" ADDR_EPK 0x20`, EPKCheck{Declared: true, Expected: "SW 2.0", Address: []uint32{0x20}, Found: "SW 2.0", Match: true}},
		{"another identifier", `EPK "SW 1.1" ADDR_EPK 0x10`, EPKCheck{Declared: true, Expected: "SW 1.1", Address: []uint32{0x10}, Found: "SW 1.0"}},
		{"an identifier longer than what the data has, with bytes that are no characters", `EPK "SW 1.0.1" ADDR_EPK 0x10`,
			EPKCheck{Declared: true, Expected: "SW 1.0.1", Address: []uint32{0x10}, Found: "SW 1.0.."}},
		{"at the second of two addresses", `EPK "SW 2.0" ADDR_EPK 0x10 ADDR_EPK 0x20`, EPKCheck{Declared: true, Expected: "SW 2.0", Address: []uint32{0x10, 0x20}, Found: "SW 2.0", Match: true}},
		{"at an address outside the data, and at none", `EPK "SW 2.0" ADDR_EPK 0x100 ADDR_EPK 0x10`, EPKCheck{Declared: true, Expected: "SW 2.0", Address: []uint32{0x100, 0x10}, Found: "SW 1.0"}},
		{"outside the data", `EPK "SW 2.0" ADDR_EPK 0x100`, EPKCheck{Declared: true, Expected: "SW 2.0", Address: []uint32{0x100}}},
	} {
		m := module(c.epk)
		if got := m.CheckEPK(mem); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// What a description names and does not have is listed, object by
// object, before anything is read.
func TestUnresolvedReferencesOfEveryKind(t *testing.T) {
	m := parseSnippet(t, `
/begin RECORD_LAYOUT RL_B FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_TWICE FNC_VALUES 1 UBYTE ROW_DIR DIRECT IDENTIFICATION 1 UBYTE /end RECORD_LAYOUT
/begin COMPU_METHOD NoFormula "" FORM "%5.1" "u" /end COMPU_METHOD
/begin CHARACTERISTIC Fine "" VALUE 0x10 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC A_Conversion "" VALUE 0x10 RL_B 0 NoFormula 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC B_Layout "" VALUE 0x10 RL_TWICE 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC C_Virtual "" VALUE 0x10 RL_B 0 CM_Gone 0 255
  /begin VIRTUAL_CHARACTERISTIC "X1 +" Fine V_Gone /end VIRTUAL_CHARACTERISTIC
/end CHARACTERISTIC
/begin CHARACTERISTIC D_Dependent "" VALUE 0x10 RL_B 0 NO_COMPU_METHOD 0 255
  /begin DEPENDENT_CHARACTERISTIC "X1 *" Fine D_Gone /end DEPENDENT_CHARACTERISTIC
/end CHARACTERISTIC
/begin CHARACTERISTIC E_Axes "" MAP 0x10 RL_B 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR CURVE_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 4 0 255 CURVE_AXIS_REF Curve_Gone /end AXIS_DESCR
  /begin AXIS_DESCR RES_AXIS NO_INPUT_QUANTITY CM_Gone 4 0 255 AXIS_PTS_REF Res_Gone /end AXIS_DESCR
/end CHARACTERISTIC
/begin CHARACTERISTIC F_Short "" CUBOID 0x10 RL_B 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR FIX_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 4 0 255 FIX_AXIS_PAR_DIST 0 1 4 /end AXIS_DESCR
/end CHARACTERISTIC
/begin AXIS_PTS G_Points "" 0x10 NO_INPUT_QUANTITY RL_Gone 0 CM_Gone 4 0 255 /end AXIS_PTS
`)
	var got []string
	for _, err := range m.UnresolvedReferences() {
		got = append(got, err.Error())
	}
	want := []string{
		`CHARACTERISTIC A_Conversion: compu method "NoFormula": FORMULA missing`,
		"CHARACTERISTIC B_Layout: RECORD_LAYOUT RL_TWICE: record layout RL_TWICE: position 1 used twice (FNC_VALUES, IDENTIFICATION)",
		`CHARACTERISTIC C_Virtual: VIRTUAL_CHARACTERISTIC: formula "X1 +": unexpected "" at position 4`,
		`CHARACTERISTIC C_Virtual: VIRTUAL_CHARACTERISTIC input "V_Gone" not found`,
		`CHARACTERISTIC C_Virtual: COMPU_METHOD "CM_Gone" not found`,
		`CHARACTERISTIC D_Dependent: DEPENDENT_CHARACTERISTIC: formula "X1 *": unexpected "" at position 4`,
		`CHARACTERISTIC D_Dependent: DEPENDENT_CHARACTERISTIC input "D_Gone" not found`,
		`CHARACTERISTIC E_Axes axis 1: CURVE_AXIS "Curve_Gone" not found`,
		`CHARACTERISTIC E_Axes axis 2: COMPU_METHOD "CM_Gone" not found`,
		`CHARACTERISTIC E_Axes axis 2: RES_AXIS "Res_Gone" not found`,
		"CHARACTERISTIC F_Short: 1 AXIS_DESCR for type CUBOID",
		`AXIS_PTS G_Points: RECORD_LAYOUT "RL_Gone" not found`,
		`AXIS_PTS G_Points: COMPU_METHOD "CM_Gone" not found`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("what the description names and does not have:\n%s", strings.Join(got, "\n"))
	}
}

// A curve and the axis points it shares, both in variants by the same
// criterion: the variant of the curve uses the axis points of its own
// variant. Variants that cannot be made are reported.
func TestVariantsOfCurvesAndAxes(t *testing.T) {
	m := parseSnippet(t, `
/begin RECORD_LAYOUT RL_B FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_AX AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin AXIS_PTS Points "" 0x10 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 2 0 255 /end AXIS_PTS
/begin CHARACTERISTIC Curve "" CURVE 0x20 RL_B 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR COM_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 2 0 255 AXIS_PTS_REF Points /end AXIS_DESCR
/end CHARACTERISTIC
/begin CHARACTERISTIC Other "" CURVE 0x30 RL_B 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR COM_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 2 0 255 AXIS_PTS_REF Points /end AXIS_DESCR
/end CHARACTERISTIC
/begin CHARACTERISTIC Taken "" VALUE 0x40 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC Taken_0 "" VALUE 0x41 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin AXIS_PTS TakenPoints "" 0x50 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 2 0 255 /end AXIS_PTS
/begin AXIS_PTS TakenPoints_1 "" 0x52 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 2 0 255 /end AXIS_PTS
/begin CHARACTERISTIC Few "" VALUE 0x60 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC Unknown "" VALUE 0x61 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin VARIANT_CODING
  VAR_SEPARATOR "_"
  /begin VAR_CRITERION Gear "" Manual Automatic /end VAR_CRITERION
  /begin VAR_CRITERION Car "" Limousine Kombi /end VAR_CRITERION
  /begin VAR_CHARACTERISTIC Points Gear /begin VAR_ADDRESS 0x12 0x14 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC Curve Gear /begin VAR_ADDRESS 0x22 0x24 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC Other Car /begin VAR_ADDRESS 0x32 0x34 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC Taken Gear /begin VAR_ADDRESS 0x42 0x43 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC TakenPoints Gear /begin VAR_ADDRESS 0x54 0x56 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC Few Gear /begin VAR_ADDRESS 0x62 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
  /begin VAR_CHARACTERISTIC Unknown Colour /begin VAR_ADDRESS 0x62 /end VAR_ADDRESS /end VAR_CHARACTERISTIC
/end VARIANT_CODING
`)
	var problems []string
	for _, err := range m.VariantErrors() {
		problems = append(problems, err.Error())
	}
	if want := []string{
		"VAR_CHARACTERISTIC Few: 1 addresses for 2 valid criterion combinations",
		`VAR_CHARACTERISTIC Unknown: criterion "Colour" not defined`,
		"VAR_CHARACTERISTIC Taken: variant name Taken_0 already used",
		"VAR_CHARACTERISTIC TakenPoints: variant name TakenPoints_1 already used",
	}; !reflect.DeepEqual(problems, want) {
		t.Errorf("the problems of the variants:\n%s", strings.Join(problems, "\n"))
	}
	b := make([]byte, 0x70)
	copy(b[0x10:], []byte{1, 2, 11, 12, 21, 22})       // the points, and those of the two gears
	copy(b[0x20:], []byte{3, 4, 13, 14, 23, 24})       // the curve, and that of the two gears
	copy(b[0x30:], []byte{5, 6, 15, 16, 25, 26})       // the other curve, and that of the two cars
	copy(b[0x40:], []byte{7, 8, 17, 18})               // Taken, the object Taken_0, and the two variants
	copy(b[0x50:], []byte{1, 2, 3, 4, 31, 32, 41, 42}) // TakenPoints, TakenPoints_1, and the two variants
	copy(b[0x60:], []byte{9, 9, 19})
	mem := testMem{0, b}
	for name, want := range map[string]struct{ axis, values []float64 }{
		"Curve":   {[]float64{1, 2}, []float64{3, 4}},
		"Curve_0": {[]float64{11, 12}, []float64{13, 14}},
		"Curve_1": {[]float64{21, 22}, []float64{23, 24}},
		// the other curve varies by another criterion than its axis points, so all its variants share the points
		"Other_1": {[]float64{1, 2}, []float64{25, 26}},
	} {
		v, err := m.ReadValues(name, mem)
		if err != nil || !reflect.DeepEqual(v.Axes[0].Raw, want.axis) || !reflect.DeepEqual(v.Raw, want.values) {
			t.Errorf("%s: %+v, %v; want axis %v and values %v", name, v, err, want.axis, want.values)
		}
	}
	for name, want := range map[string][]float64{"Points_1": {21, 22}, "Taken_0": {8}, "Taken_1": {18}, "TakenPoints_0": {31, 32}, "TakenPoints_1": {3, 4}, "Few_0": {19}} {
		if v, err := m.ReadValues(name, mem); err != nil || !reflect.DeepEqual(v.Raw, want) {
			t.Errorf("%s: %v, %v; want %v", name, v.Raw, err, want)
		}
	}
	if _, err := m.ReadValues("Few_1", mem); err == nil {
		t.Error("a variant without an address is there")
	}
	if name, err := m.VariantName("Curve", map[string]string{"Gear": "Automatic"}); err != nil || name != "Curve_1" {
		t.Errorf("the variant of the curve for an automatic gear: %q, %v", name, err)
	}
	if name, err := m.VariantName("Curve", map[string]string{"Gear": "None"}); err == nil || !strings.Contains(err.Error(), "Curve: no variant for map[Gear:None] (criteria [Gear])") {
		t.Errorf("the variant of the curve for a gear that is none: %q, %v", name, err)
	}
	if name, err := m.VariantName("Unknown", nil); err == nil || !strings.Contains(err.Error(), "Unknown is not variant coded") {
		t.Errorf("the variant of an object without variants: %q, %v", name, err)
	}
	if m.Variants("Unknown") != nil || len(m.Variants("Points")) != 2 {
		t.Errorf("the variants of an object without and of the points: %v, %v", m.Variants("Unknown"), m.Variants("Points"))
	}
}
