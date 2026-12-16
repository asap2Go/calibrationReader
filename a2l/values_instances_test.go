package a2l

import (
	"encoding/binary"
	"reflect"
	"strings"
	"testing"
)

// instanceTypes are record layouts and type definitions of every kind,
// to make instances of.
const instanceTypes = `
/begin RECORD_LAYOUT RL_B FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_W FNC_VALUES 1 UWORD ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_AX AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_CURVE NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT FNC_VALUES 3 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_FIX FIX_NO_AXIS_PTS_X 5 AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT RESERVED 2 WORD FNC_VALUES 3 UWORD ROW_DIR PLONG /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_ALIGNED NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UWORD INDEX_INCR DIRECT FNC_VALUES 3 UBYTE ROW_DIR DIRECT RESERVED 4 BYTE /end RECORD_LAYOUT
/begin COMPU_METHOD CM_X2 "" LINEAR "%5.1" "V" COEFFS_LINEAR 2 0 /end COMPU_METHOD
/begin COMPU_METHOD CM_X3 "" LINEAR "%5.1" "A" COEFFS_LINEAR 3 0 /end COMPU_METHOD
/begin MEASUREMENT Speed "" UBYTE NO_COMPU_METHOD 0 0 0 255 /end MEASUREMENT
/begin TYPEDEF_CHARACTERISTIC T_B "" VALUE RL_B 0 NO_COMPU_METHOD 0 255 /end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_CHARACTERISTIC T_W "" VALUE RL_W 0 NO_COMPU_METHOD 0 65535 /end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_CHARACTERISTIC T_CURVE "" CURVE RL_CURVE 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR
/end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_CHARACTERISTIC T_FIX "" CURVE RL_FIX 0 NO_COMPU_METHOD 0 65535
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR
/end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_CHARACTERISTIC T_ALIGNED "" CURVE RL_ALIGNED 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 65535 /end AXIS_DESCR
/end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_CHARACTERISTIC T_TEXT "" ASCII RL_B 0 NO_COMPU_METHOD 0 255 NUMBER 6 /end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_CHARACTERISTIC T_BLK "" VAL_BLK RL_W 0 NO_COMPU_METHOD 0 65535 MATRIX_DIM 2 3 /end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_CHARACTERISTIC T_NUM "" VAL_BLK RL_W 0 NO_COMPU_METHOD 0 65535 NUMBER 5 /end TYPEDEF_CHARACTERISTIC
/begin TYPEDEF_AXIS T_AX "" NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 3 0 255 /end TYPEDEF_AXIS
/begin TYPEDEF_MEASUREMENT T_M "" UWORD NO_COMPU_METHOD 0 0 0 65535 /end TYPEDEF_MEASUREMENT
/begin TYPEDEF_MEASUREMENT T_M3 "" ULONG NO_COMPU_METHOD 0 0 0 65535 MATRIX_DIM 3 /end TYPEDEF_MEASUREMENT
/begin TYPEDEF_MEASUREMENT T_MP "" UWORD NO_COMPU_METHOD 0 0 0 65535 ADDRESS_TYPE PLONG /end TYPEDEF_MEASUREMENT
/begin TYPEDEF_BLOB T_BLOB "" 12 /end TYPEDEF_BLOB
/begin TYPEDEF_BLOB T_BLOBP "" 12 ADDRESS_TYPE PBYTE /end TYPEDEF_BLOB
/begin TYPEDEF_STRUCTURE T_S "" 9
  /begin STRUCTURE_COMPONENT b T_B 1 /end STRUCTURE_COMPONENT
/end TYPEDEF_STRUCTURE
/begin TYPEDEF_STRUCTURE T_SP "" 9 ADDRESS_TYPE PLONGLONG
  /begin STRUCTURE_COMPONENT b T_B 1 /end STRUCTURE_COMPONENT
  /begin STRUCTURE_COMPONENT w T_W 2 ADDRESS_TYPE PWORD /end STRUCTURE_COMPONENT
/end TYPEDEF_STRUCTURE
`

// An array of a type holds its elements one after the other: where the
// second one is says how large the type was taken to be, whatever kind
// of type it is. An element that is reached by a pointer takes the
// room of the pointer.
func TestInstanceArrays(t *testing.T) {
	m := parseSnippet(t, instanceTypes+`
/begin INSTANCE VB "" T_B 0x10 MATRIX_DIM 3 /end INSTANCE
/begin INSTANCE WW "" T_W 0x20 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE CC "" T_CURVE 0x30 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE AA "" T_AX 0x40 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE MM "" T_M 0x50 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE M3 "" T_M3 0x60 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE BB "" T_BLOB 0x70 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE TT "" T_TEXT 0x140 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE KK "" T_BLK 0x90 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE NN "" T_NUM 0xA0 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE SS "" T_S 0xB0 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE PM "" T_MP 0xC0 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE PB "" T_BLOBP 0xD0 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE PS "" T_SP 0xE0 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE FX "" T_FIX 0xF0 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE AL "" T_ALIGNED 0x120 MATRIX_DIM 2 /end INSTANCE
`)
	if errs := m.InstanceErrors(); len(errs) != 0 {
		t.Fatalf("the instances: %v", errs)
	}
	b := make([]byte, 0x200)
	mem := testMem{0, b}
	put := func(at int, values ...byte) { copy(b[at:], values) }
	word := func(at int, values ...uint16) {
		for i, v := range values {
			binary.LittleEndian.PutUint16(b[at+2*i:], v)
		}
	}
	// the second element of each array, and what its pointers lead to
	put(0x12, 7)                                     // VB[2]: three bytes from 0x10
	word(0x22, 0x1234)                               // WW[1]: a word after a word
	put(0x37, 2, 10, 20, 5, 6)                       // CC[1]: a number, room for 3 points and 3 values before it
	put(0x43, 1, 2, 3)                               // AA[1]: three points before it
	put(0x7C, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12) // BB[1]: twelve bytes before it
	put(0x146, 'a', 'b', 'c', 'd', 'e', 'f')         // TT[1]: six characters before it
	word(0x9C, 1, 2, 3, 4, 5, 6)                     // KK[1]: two by three words before it
	word(0xAA, 11, 12, 13, 14, 15)                   // NN[1]: five words before it
	put(0xBA, 0x3C)                                  // SS[1].b: a structure of nine bytes before it, the part at 1
	binary.LittleEndian.PutUint32(b[0xC4:], 0x1B0)   // PM[1]: a pointer of four bytes after one
	put(0xD0, 0x14, 0x04)                            // PB[0] and PB[1]: pointers of one byte
	put(0x04, 0xB0, 0xB1, 0xB2, 0xB3, 0xB4, 0xB5, 0xB6, 0xB7, 0xB8, 0xB9, 0xBA, 0xBB)
	binary.LittleEndian.PutUint64(b[0xE0:], 0x190) // PS[0] and PS[1]: pointers of eight bytes
	binary.LittleEndian.PutUint64(b[0xE8:], 0x180)
	put(0x181, 0x5A)   // PS[1].b
	word(0x182, 0x1A0) // PS[1].w is a pointer of two bytes itself
	word(0x1A0, 0x4321)
	put(0x191, 0x4B)
	word(0x192, 0x1A4)
	word(0x1A4, 0x8765)
	// FX[1]: five points and two reserved bytes before the pointer to the values, which lies on a border of four
	put(0xFC, 1, 2, 3, 4, 5)
	binary.LittleEndian.PutUint32(b[0x104:], 0x1C0)
	word(0x1C0, 100, 200, 300, 400, 500)
	// AL[1]: a number, a gap so that the words lie on even addresses, three words, three values and a
	// reserved byte before it: twelve bytes
	put(0x12C, 3)
	word(0x12E, 1000, 2000, 3000)
	put(0x134, 7, 8, 9)

	for name, want := range map[string]string{"VB[2]": "0x12", "WW[1]": "0x22", "CC[1]": "0x37", "KK[1]": "0x9c", "NN[1]": "0xaa", "TT[1]": "0x146", "SS[1].b": "0xba", "FX[1]": "0xfc", "AL[1]": "0x12c"} {
		if c, ok := m.Characteristics[name]; !ok || c.Address != want {
			t.Errorf("%s is at %q, want %s", name, c.Address, want)
		}
	}
	if a := m.AxisPts["AA[1]"]; a.address != "0x43" {
		t.Errorf("AA[1] is at %q", a.address)
	}
	if b := m.blobs["BB[1]"]; b.address != "0x7c" {
		t.Errorf("BB[1] is at %q", b.address)
	}
	for name, want := range map[string]uint32{"MM[1]": 0x52, "M3[1]": 0x6C} {
		if info, err := m.MeasurementInfo(name); err != nil || !info.AddressSet || info.Address != want {
			t.Errorf("%s: %+v, %v", name, info, err)
		}
	}
	if a, err := m.objectAddress("PM[1]", "", mem); err != nil || a != 0x1B0 {
		t.Errorf("PM[1] is at 0x%X, %v", a, err)
	}
	read := func(name string) CalibrationValues {
		t.Helper()
		v, err := m.ReadValues(name, mem)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return v
	}
	for name, want := range map[string][]float64{"VB[2]": {7}, "WW[1]": {0x1234}, "CC[1]": {5, 6}, "AA[1]": {1, 2, 3}, "KK[1]": {1, 2, 3, 4, 5, 6}, "NN[1]": {11, 12, 13, 14, 15}, "SS[1].b": {0x3C},
		"PS[1].b": {0x5A}, "PS[1].w": {0x4321}, "PS[0].b": {0x4B}, "PS[0].w": {0x8765}, "FX[1]": {100, 200, 300, 400, 500}} {
		if got := read(name).Raw; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
	if v := read("CC[1]"); !reflect.DeepEqual(v.Axes[0].Raw, []float64{10, 20}) {
		t.Errorf("the axis of CC[1]: %v", v.Axes[0].Raw)
	}
	if v := read("FX[1]"); !reflect.DeepEqual(v.Axes[0].Raw, []float64{1, 2, 3, 4, 5}) {
		t.Errorf("the axis of FX[1]: %v", v.Axes[0].Raw)
	}
	if v := read("AL[1]"); !reflect.DeepEqual(v.Axes[0].Raw, []float64{1000, 2000, 3000}) || !reflect.DeepEqual(v.Raw, []float64{7, 8, 9}) {
		t.Errorf("AL[1]: axis %v, values %v", v.Axes[0].Raw, v.Raw)
	}
	if v := read("KK[1]"); !reflect.DeepEqual(v.Dims, []int{2, 3}) {
		t.Errorf("the size of KK[1]: %v", v.Dims)
	}
	if v := read("TT[1]"); v.String != "abcdef" {
		t.Errorf("TT[1]: %q", v.String)
	}
	if v := read("BB[1]"); !reflect.DeepEqual(v.Bytes, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}) {
		t.Errorf("BB[1]: %v", v.Bytes)
	}
	if v := read("PB[1]"); len(v.Bytes) != 12 || v.Bytes[0] != 0xB0 || v.Bytes[11] != 0xBB {
		t.Errorf("PB[1]: %X", v.Bytes)
	}
	// a pointer that is not in the data
	if _, err := m.ReadValues("PS[1].b", testMem{0, b[:0xEA]}); err == nil || !strings.Contains(err.Error(), "pointer at 0xE8") {
		t.Errorf("a pointer that is cut off: %v", err)
	}
}

// What an instance says of itself and what it overwrites of its type
// reaches the object it becomes: a value, the axis of a curve, axis
// points and a measurement each take what is meant for them.
func TestInstanceOverwrites(t *testing.T) {
	m := parseSnippet(t, instanceTypes+`
/begin INSTANCE V "a value of its own" T_B 0x10
  CALIBRATION_ACCESS NO_CALIBRATION
  DISPLAY_IDENTIFIER V_Shown
  ECU_ADDRESS_EXTENSION 3
  MAX_REFRESH 4 5
  MODEL_LINK "model/v"
  SYMBOL_LINK "symbol_v" 6
  /begin OVERWRITE THIS 0
    CONVERSION CM_X2
    EXTENDED_LIMITS -1 101
    FORMAT "%7.3"
    LIMITS 1 99
    PHYS_UNIT "bar"
  /end OVERWRITE
/end INSTANCE
/begin INSTANCE C "" T_CURVE 0x20
  /begin OVERWRITE THIS 1
    CONVERSION CM_X3
    EXTENDED_LIMITS -2 102
    FORMAT "%8.4"
    INPUT_QUANTITY Speed
    LIMITS 2 98
    MONOTONY STRICT_INCREASE
    PHYS_UNIT "rpm"
  /end OVERWRITE
/end INSTANCE
/begin INSTANCE A "" T_AX 0x30
  /begin OVERWRITE THIS 0
    CONVERSION CM_X2
    EXTENDED_LIMITS -3 103
    FORMAT "%9.5"
    INPUT_QUANTITY Speed
    LIMITS 3 97
    MONOTONY MON_DECREASE
    PHYS_UNIT "km"
  /end OVERWRITE
/end INSTANCE
/begin INSTANCE M "" T_M 0x40
  /begin OVERWRITE THIS 0
    CONVERSION CM_X2
    FORMAT "%6.2"
    LIMITS 4 96
    PHYS_UNIT "Nm"
  /end OVERWRITE
/end INSTANCE
/begin INSTANCE NoAxis "" T_B 0x50
  /begin OVERWRITE THIS 2 LIMITS 0 1 /end OVERWRITE
/end INSTANCE
/begin INSTANCE AxisOfAxis "" T_AX 0x60
  /begin OVERWRITE THIS 1 LIMITS 0 1 /end OVERWRITE
/end INSTANCE
`)
	var problems []string
	for _, err := range m.InstanceErrors() {
		problems = append(problems, err.Error())
	}
	if want := []string{"INSTANCE AxisOfAxis: AxisOfAxis: OVERWRITE with axis number 1 for an axis", "INSTANCE NoAxis: NoAxis: OVERWRITE for axis 2, the type has 0"}; !reflect.DeepEqual(problems, want) {
		t.Errorf("the problems of the instances: %q", problems)
	}
	b := make([]byte, 0x80)
	mem := testMem{0, b}
	b[0x10] = 21
	copy(b[0x20:], []byte{2, 10, 20, 5, 6})
	copy(b[0x30:], []byte{30, 20, 10})

	v, err := m.ReadValues("V", mem)
	if err != nil {
		t.Fatal(err)
	}
	// the limits of a value that was read are the extended ones where there are any
	if !reflect.DeepEqual(v.Phys, []float64{42}) || v.LowerLimit != -1 || v.UpperLimit != 101 || !v.LimitsSet || v.Format != "%7.3" || v.Unit != "bar" {
		t.Errorf("the value: %+v", v)
	}
	c := m.Characteristics["V"]
	if c.LongIdentifier != `"a value of its own"` || c.calibrationAccess != noCalibration || c.displayIdentifier.displayName != "V_Shown" || c.ecuAddressExtension.extension != 3 ||
		c.maxRefresh.scalingUnit != 4 || c.maxRefresh.rate != 5 || c.modelLink.modelName != `"model/v"` || c.symbolLink.symbolName != `"symbol_v"` || c.symbolLink.offset != 6 ||
		c.lowerLimit != 1 || c.upperLimit != 99 || c.extendedLimits.lowerLimit != -1 || c.extendedLimits.upperLimit != 101 {
		t.Errorf("what the instance says of the value: %+v", c)
	}

	curve, err := m.ReadValues("C", mem)
	if err != nil {
		t.Fatal(err)
	}
	// the values keep the conversion of the type, the axis has the one of the overwrite
	if !reflect.DeepEqual(curve.Phys, []float64{5, 6}) || !reflect.DeepEqual(curve.Axes[0].Phys, []float64{30, 60}) || curve.Axes[0].Format != "%8.4" || curve.Axes[0].Unit != "rpm" || curve.LowerLimit != 0 || curve.UpperLimit != 255 {
		t.Errorf("the curve: %+v", curve)
	}
	if ad := m.Characteristics["C"].axisDescr[0]; ad.inputQuantity != "Speed" || ad.lowerLimit != 2 || ad.upperLimit != 98 || ad.extendedLimits.lowerLimit != -2 || ad.extendedLimits.upperLimit != 102 ||
		ad.monotony.monotony != strictIncrease {
		t.Errorf("the axis of the curve: %+v", ad)
	}

	axis, err := m.ReadValues("A", mem)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(axis.Phys, []float64{60, 40, 20}) || axis.LowerLimit != -3 || axis.UpperLimit != 103 || axis.Format != "%9.5" || axis.Unit != "km" {
		t.Errorf("the axis points: %+v", axis)
	}
	if ap := m.AxisPts["A"]; ap.inputQuantity != "Speed" || ap.lowerLimit != 3 || ap.upperLimit != 97 || ap.extendedLimits.lowerLimit != -3 || ap.extendedLimits.upperLimit != 103 || ap.monotony.monotony != monDecrease {
		t.Errorf("the axis points: %+v", ap)
	}

	info, err := m.MeasurementInfo("M")
	if err != nil {
		t.Fatal(err)
	}
	if info.Conversion != "CM_X2" || info.Factor != 2 || info.Unit != "Nm" || info.Format != "%6.2" || info.Decimals != 2 || info.LowerLimit != 4 || info.UpperLimit != 96 || info.Address != 0x40 {
		t.Errorf("the measurement: %+v", info)
	}
}

// Instances that cannot become objects are reported and leave the rest
// as it is.
func TestInstanceProblems(t *testing.T) {
	m := parseSnippet(t, instanceTypes+`
/begin TYPEDEF_STRUCTURE T_LOOP "" 4
  /begin STRUCTURE_COMPONENT again T_LOOP 0 /end STRUCTURE_COMPONENT
/end TYPEDEF_STRUCTURE
/begin INSTANCE Loop "" T_LOOP 0x10 /end INSTANCE
/begin CHARACTERISTIC Taken "" VALUE 0x20 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin INSTANCE Taken "" T_B 0x30 /end INSTANCE
/begin TYPEDEF_AXIS T_NOLAYOUT "" NO_INPUT_QUANTITY RL_GONE 0 NO_COMPU_METHOD 3 0 255 /end TYPEDEF_AXIS
/begin INSTANCE Gone "" T_NOLAYOUT 0x40 MATRIX_DIM 2 /end INSTANCE
/begin INSTANCE NoType "" T_NONE 0x50 /end INSTANCE
/begin INSTANCE Fine "" T_B 0x60 /end INSTANCE
`)
	var problems []string
	for _, err := range m.InstanceErrors() {
		problems = append(problems, err.Error())
	}
	want := []string{
		`INSTANCE Gone: Gone: element size of "T_NOLAYOUT": record layout "RL_GONE" not found`,
		"INSTANCE Loop: Loop" + strings.Repeat(".again", 33) + ": type definitions nested too deeply (circular?)",
		`INSTANCE NoType: NoType: type definition "T_NONE" not found`,
		"INSTANCE Taken: Taken: name already used by another object",
	}
	if !reflect.DeepEqual(problems, want) {
		t.Errorf("the problems of the instances:\n%s", strings.Join(problems, "\n"))
	}
	if c := m.Characteristics["Taken"]; c.Address != "0x20" {
		t.Errorf("the object whose name an instance has too is at %s now", c.Address)
	}
	if v, err := m.ReadValues("Fine", testMem{0x60, []byte{9}}); err != nil || v.Raw[0] != 9 {
		t.Errorf("the instance beside those with problems: %v, %v", v.Raw, err)
	}
}

// The elements of an array of records lie one record apart. How large a
// record is has to agree with where the reader finds its values: every value
// on the alignment border of its data type, and the record as a whole ending
// on the largest of these borders, so that the next one starts with the same
// gaps. For each layout the distance is given, and the places of all values
// of three elements are compared: those of an element are those of the one
// before it, moved by that distance, and no two values share a byte.
func TestRecordsOfAnArrayDoNotOverlap(t *testing.T) {
	const curve = `/begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 65535 /end AXIS_DESCR`
	const twoAxes = curve + "\n" + `/begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 2 0 65535 /end AXIS_DESCR`
	for _, c := range []struct {
		name   string
		layout string // the content of the record layout
		kind   string // VALUE, CURVE, MAP, or AXIS for a TYPEDEF_AXIS
		common string // MOD_COMMON
		size   uint32
		values int // of one element
	}{
		{"bytes only", `NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT FNC_VALUES 3 UBYTE ROW_DIR DIRECT`, "CURVE", "", 7, 6},
		// three words and three bytes are nine bytes; the next record starts on an even address
		{"a byte at the end", `AXIS_PTS_X 1 UWORD INDEX_INCR DIRECT FNC_VALUES 2 UBYTE ROW_DIR DIRECT`, "CURVE", "", 10, 6},
		{"a long and a byte", `FNC_VALUES 1 ULONG ROW_DIR DIRECT IDENTIFICATION 2 UBYTE`, "VALUE", "", 8, 1},
		{"a byte and a long", `IDENTIFICATION 1 UBYTE FNC_VALUES 2 ULONG ROW_DIR DIRECT`, "VALUE", "", 8, 1},
		{"a gap in the middle and at the end", `NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 ULONG INDEX_INCR DIRECT FNC_VALUES 3 UWORD ROW_DIR DIRECT`, "CURVE", "", 24, 6},
		{"64 bits", `NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 FLOAT64_IEEE INDEX_INCR DIRECT FNC_VALUES 3 A_INT64 ROW_DIR DIRECT RESERVED 4 BYTE`, "CURVE", "", 64, 6},
		// without gaps, as a compiler packs on request
		{"packed", `NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UWORD INDEX_INCR DIRECT FNC_VALUES 3 ULONG ROW_DIR DIRECT`, "CURVE",
			"ALIGNMENT_WORD 1 ALIGNMENT_LONG 1", 19, 6},
		// a border larger than the value: every byte on an address that four divides
		{"bytes on a border of four", `NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT FNC_VALUES 3 UBYTE ROW_DIR DIRECT`, "CURVE",
			"ALIGNMENT_BYTE 4", 28, 6},
		{"floats on a border of eight", `FNC_VALUES 1 FLOAT32_IEEE ROW_DIR DIRECT`, "CURVE", "ALIGNMENT_FLOAT32_IEEE 8", 24, 3},
		// a word and a byte, the word on a border of four as the layout says, not on any address as the module says
		{"the border of the layout itself", `FNC_VALUES 1 UWORD ROW_DIR DIRECT IDENTIFICATION 2 UBYTE ALIGNMENT_WORD 4`, "VALUE", "ALIGNMENT_WORD 1", 4, 1},
		// a point and its value in turn: a byte, a gap and a word for each point
		{"points between the values", `AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT FNC_VALUES 2 UWORD ALTERNATE_WITH_X DIRECT`, "CURVE", "", 12, 6},
		{"values before their point", `FNC_VALUES 1 UBYTE ALTERNATE_WITH_X DIRECT AXIS_PTS_X 2 UWORD INDEX_INCR DIRECT`, "CURVE", "", 12, 6},
		// three X points, then for each of the two Y points the point and three words along X; the
		// first Y point fills the gap before its words, the second one has a gap of its own
		{"rows of a map behind their point", `AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT AXIS_PTS_Y 2 UBYTE INDEX_INCR DIRECT FNC_VALUES 3 UWORD ALTERNATE_WITH_Y DIRECT`, "MAP", "", 18, 11},
		{"a map", `NO_AXIS_PTS_X 1 UBYTE NO_AXIS_PTS_Y 2 UBYTE AXIS_PTS_X 3 UWORD INDEX_INCR DIRECT AXIS_PTS_Y 4 UBYTE INDEX_INCR DIRECT FNC_VALUES 5 ULONG ROW_DIR DIRECT`, "MAP", "", 36, 11},
		{"axis points behind their number", `NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 ULONG INDEX_INCR DIRECT`, "AXIS", "", 16, 3},
		{"axis points before their number", `AXIS_PTS_X 1 ULONG INDEX_INCR DIRECT NO_AXIS_PTS_X 2 UBYTE`, "AXIS", "", 16, 3},
	} {
		typedef := `/begin TYPEDEF_CHARACTERISTIC T "" ` + c.kind + ` RL 0 NO_COMPU_METHOD 0 1e12 `
		switch c.kind {
		case "CURVE":
			typedef += curve
		case "MAP":
			typedef += twoAxes
		}
		typedef += ` /end TYPEDEF_CHARACTERISTIC`
		if c.kind == "AXIS" {
			typedef = `/begin TYPEDEF_AXIS T "" NO_INPUT_QUANTITY RL 0 NO_COMPU_METHOD 3 0 1e12 /end TYPEDEF_AXIS`
		}
		m := parseSnippet(t, `/begin MOD_COMMON "" `+c.common+` /end MOD_COMMON
/begin RECORD_LAYOUT RL `+c.layout+` /end RECORD_LAYOUT
`+typedef+`
/begin INSTANCE I "" T 0x100 MATRIX_DIM 3 /end INSTANCE`)
		if errs := m.InstanceErrors(); len(errs) != 0 {
			t.Errorf("%s: %v", c.name, errs)
			continue
		}
		// every number of points that is read is 3 or 2, the most there may be
		b := make([]byte, 0x200)
		for i := range b {
			b[i] = 3
		}
		if strings.Contains(c.layout, "NO_AXIS_PTS_Y 2") {
			for i := 0; i < 3; i++ {
				b[i*int(c.size)+1] = 2 // the number of Y points is the second byte
			}
		}
		mem := testMem{0x100, b}
		var places [3][]valueLoc
		taken := map[uint32]string{}
		for k := range places {
			name := "I[" + string(rune('0'+k)) + "]"
			var err error
			if c.kind == "AXIS" {
				_, err = m.readAxisPts(name, mem, &places[k])
			} else {
				_, err = m.readCharacteristicT(name, mem, 0, &places[k])
			}
			if err != nil {
				t.Errorf("%s: %s: %v", c.name, name, err)
				continue
			}
			if len(places[k]) != c.values {
				t.Errorf("%s: %s has %d values, want %d", c.name, name, len(places[k]), c.values)
			}
			for i, p := range places[k] {
				if want := places[0][i].addr + uint32(k)*c.size; p.addr != want {
					t.Errorf("%s: value %d of %s is at 0x%X, want 0x%X: a record of %d bytes after the one before", c.name, i, name, p.addr, want, c.size)
				}
				if end := 0x100 + uint32(k+1)*c.size; p.addr+DataTypeSize(p.dt) > end {
					t.Errorf("%s: value %d of %s at 0x%X lies in the room of the next record, which starts at 0x%X", c.name, i, name, p.addr, end)
				}
				for a := p.addr; a < p.addr+DataTypeSize(p.dt); a++ {
					if other, ok := taken[a]; ok {
						t.Errorf("%s: the byte at 0x%X belongs to %s and to %s", c.name, a, other, name)
					}
					taken[a] = name
				}
			}
		}
	}
}
