package a2l

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// The text of an object: up to the first character 0, in the encoding
// the object names or, without one, as ISO 8859-1. Texts of 16 and 32
// bits have their upper byte first unless a byte order mark says
// otherwise.
func TestDecodeStrings(t *testing.T) {
	for _, c := range []struct {
		name     string
		bytes    []byte
		encoding encodingEnum
		want     string
		raw      int // how many of the bytes are the text
	}{
		{"8 bits", []byte("Gr\xFC\xDFe\x00rest"), undefinedEncoding, "Grüße", 5},
		{"8 bits without an end", []byte("abc"), undefinedEncoding, "abc", 3},
		{"nothing", nil, undefinedEncoding, "", 0},
		{"UTF-8", []byte("Gr\xC3\xBC\xC3\x9Fe\x00rest"), UTF8, "Grüße", 7},
		{"UTF-8 with a byte that is none", []byte("a\xFFb\x00"), UTF8, "a�b", 3},
		{"UTF-16", []byte{0, 'A', 0, 0xE4, 0, 0, 0, 'x'}, UTF16, "Aä", 4},
		{"UTF-16 marked as lower byte first", []byte{0xFF, 0xFE, 'A', 0, 0xE4, 0, 0, 0}, UTF16, "Aä", 4},
		{"UTF-16 marked as upper byte first, with a pair for one character", []byte{0xFE, 0xFF, 0, 'A', 0xD8, 0x3D, 0xDE, 0x00}, UTF16, "A😀", 6},
		{"UTF-16 with half a character at the end", []byte{0, 'A', 0}, UTF16, "A", 2},
		{"UTF-32", []byte{0, 0, 0, 'A', 0, 1, 0xF6, 0, 0, 0, 0, 0, 0, 0, 0, 'x'}, UTF32, "A😀", 8},
		{"UTF-32 marked as lower byte first", []byte{0xFF, 0xFE, 0, 0, 'A', 0, 0, 0, 0, 0xF6, 1, 0}, UTF32, "A😀", 8},
		{"UTF-32 marked as upper byte first", []byte{0, 0, 0xFE, 0xFF, 0, 0, 0, 'A'}, UTF32, "A", 4},
		{"UTF-32 with a number that is no character", []byte{0, 0x11, 0, 0, 0, 0, 0, 'A'}, UTF32, "�A", 8},
	} {
		got, raw := decodeString(c.bytes, c.encoding, MsbLast)
		if got != c.want || len(raw) != c.raw {
			t.Errorf("%s: %q from %d bytes, want %q from %d", c.name, got, len(raw), c.want, c.raw)
		}
		if len(raw) > 0 && !bytes.Contains(c.bytes, raw) {
			t.Errorf("%s: the bytes of the text %X are not those of the object", c.name, raw)
		}
	}
}

// fixedLayouts are records of a curve whose axis is not stored as
// points: the record holds where it starts and how far its points are
// apart, as a distance or as a power of two.
const fixedLayouts = `
/begin RECORD_LAYOUT RL_B FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_DIST OFFSET_X 1 UBYTE DIST_OP_X 2 UBYTE FNC_VALUES 3 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_SHIFT OFFSET_X 1 UBYTE SHIFT_OP_X 2 UBYTE FNC_VALUES 3 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_NO_OFFSET DIST_OP_X 1 UBYTE FNC_VALUES 2 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
`

// fixedCurve writes a curve with a fixed axis of at most four points.
func fixedCurve(name string, address int, layout, parameters string) string {
	return fmt.Sprintf(`/begin CHARACTERISTIC %s "" CURVE 0x%X %s 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR FIX_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 4 0 255 %s /end AXIS_DESCR
/end CHARACTERISTIC
`, name, address, layout, parameters)
}

// The points of a fixed axis are worked out: from the record of the
// object, or from the parameters of its description.
func TestFixedAxes(t *testing.T) {
	m := parseSnippet(t, fixedLayouts+
		fixedCurve("Dist", 0x10, "RL_DIST", "")+
		fixedCurve("Shift", 0x20, "RL_SHIFT", "")+
		fixedCurve("NoOffset", 0x30, "RL_NO_OFFSET", "")+
		fixedCurve("ParShift", 0x40, "RL_B", "FIX_AXIS_PAR 4 3 4")+
		fixedCurve("ParDist", 0x50, "RL_B", "FIX_AXIS_PAR_DIST 4 3 4")+
		fixedCurve("ParList", 0x60, "RL_B", "/begin FIX_AXIS_PAR_LIST 2 5 9 /end FIX_AXIS_PAR_LIST")+
		fixedCurve("NoPar", 0x70, "RL_B", ""))
	b := make([]byte, 0x80)
	copy(b[0x10:], []byte{10, 5, 1, 2, 3, 4}) // starts at 10, 5 apart
	copy(b[0x20:], []byte{10, 3, 1, 2, 3, 4}) // starts at 10, 2^3 apart
	copy(b[0x30:], []byte{6, 1, 2, 3, 4})     // 6 apart, from 0
	copy(b[0x40:], []byte{1, 2, 3, 4})        // starts at 4, 2^3 apart, 4 points
	copy(b[0x50:], []byte{1, 2, 3, 4})        // starts at 4, 3 apart, 4 points
	copy(b[0x60:], []byte{1, 2, 3})           // the points 2, 5 and 9
	mem := testMem{0, b}
	for name, want := range map[string]struct{ axis, values []float64 }{
		"Dist":     {[]float64{10, 15, 20, 25}, []float64{1, 2, 3, 4}},
		"Shift":    {[]float64{10, 18, 26, 34}, []float64{1, 2, 3, 4}},
		"NoOffset": {[]float64{0, 6, 12, 18}, []float64{1, 2, 3, 4}},
		"ParShift": {[]float64{4, 12, 20, 28}, []float64{1, 2, 3, 4}},
		"ParDist":  {[]float64{4, 7, 10, 13}, []float64{1, 2, 3, 4}},
		"ParList":  {[]float64{2, 5, 9}, []float64{1, 2, 3}},
	} {
		v, err := m.ReadValues(name, mem)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !reflect.DeepEqual(v.Axes[0].Raw, want.axis) || !reflect.DeepEqual(v.Raw, want.values) || v.Axes[0].Attribute != "FIX_AXIS" {
			t.Errorf("%s: axis %v, values %v; want %v and %v", name, v.Axes[0].Raw, v.Raw, want.axis, want.values)
		}
	}
	if v, err := m.ReadValues("NoPar", mem); err == nil || !strings.Contains(err.Error(), "CHARACTERISTIC NoPar: FIX_AXIS X without parameters") {
		t.Errorf("a fixed axis that nothing describes: %+v, %v", v, err)
	}
}

// Objects whose description does not hold together, or whose data is
// not there, are refused with the object and the reason in the error.
func TestReadRefusals(t *testing.T) {
	layouts := fixedLayouts + `
/begin RECORD_LAYOUT RL_NO_VALUES NO_AXIS_PTS_X 1 UBYTE /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_CURVE NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT FNC_VALUES 3 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_AX NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_RESCALE NO_RESCALE_X 1 UBYTE AXIS_RESCALE_X 2 UBYTE 4 INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_TWICE FNC_VALUES 1 UBYTE ROW_DIR DIRECT IDENTIFICATION 1 UBYTE /end RECORD_LAYOUT
`
	axis := "/begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR"
	for _, c := range []struct {
		name, object, read string
		data               []byte // from address 0x10
		want               string
	}{
		{"an object that is not there", "", "Gone", nil, `no CHARACTERISTIC, AXIS_PTS or BLOB named "Gone"`},
		{"a record layout that is not there", `/begin CHARACTERISTIC C "" VALUE 0x10 RL_GONE 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC`, "C", []byte{1}, `CHARACTERISTIC C: record layout "RL_GONE" not found`},
		{"a record layout with two parts at one place", `/begin CHARACTERISTIC C "" VALUE 0x10 RL_TWICE 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC`, "C", []byte{1}, "CHARACTERISTIC C: "},
		{"a block without a size", `/begin CHARACTERISTIC C "" VAL_BLK 0x10 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC`, "C", []byte{1}, "CHARACTERISTIC C: VAL_BLK without MATRIX_DIM/NUMBER"},
		{"a curve without an axis", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_CURVE 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC`, "C", []byte{1}, "CHARACTERISTIC C: 0 AXIS_DESCR for CURVE"},
		{"a record without values", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_NO_VALUES 0 NO_COMPU_METHOD 0 255 ` + axis + ` /end CHARACTERISTIC`, "C", []byte{2, 1, 2}, "CHARACTERISTIC C: record layout RL_NO_VALUES has no FNC_VALUES"},
		{"more points than the axis may have", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_CURVE 0 NO_COMPU_METHOD 0 255 ` + axis + ` /end CHARACTERISTIC`, "C", []byte{4, 1, 2, 3, 4, 5, 6, 7, 8}, "CHARACTERISTIC C: NO_AXIS_PTS_X = 4 exceeds maximum 3"},
		{"a curve whose values are not in the data", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_CURVE 0 NO_COMPU_METHOD 0 255 ` + axis + ` /end CHARACTERISTIC`, "C", []byte{3, 1, 2, 3, 4}, "CHARACTERISTIC C: address 0x15 not contained in data file"},
		{"a curve whose axis is not in the data", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_CURVE 0 NO_COMPU_METHOD 0 255 ` + axis + ` /end CHARACTERISTIC`, "C", []byte{3, 1}, "CHARACTERISTIC C: address 0x12 not contained in data file"},
		{"a value that is not in the data", `/begin CHARACTERISTIC C "" VALUE 0x10 RL_B 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC`, "C", nil, "CHARACTERISTIC C: address 0x10 not contained in data file"},
		{"a mask that is no number", `/begin CHARACTERISTIC C "" VALUE 0x10 RL_B 0 NO_COMPU_METHOD 0 255 BIT_MASK 0xZZ /end CHARACTERISTIC`, "C", []byte{1}, `CHARACTERISTIC C: invalid BIT_MASK "0xZZ"`},
		{"a conversion that is not there", `/begin CHARACTERISTIC C "" VALUE 0x10 RL_B 0 CM_GONE 0 255 /end CHARACTERISTIC`, "C", []byte{1}, `CHARACTERISTIC C: compu method "CM_GONE" not found`},
		{"an axis with a conversion that is not there", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_CURVE 0 NO_COMPU_METHOD 0 255
			/begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY CM_GONE 3 0 255 /end AXIS_DESCR /end CHARACTERISTIC`, "C", []byte{1, 5, 6}, `CHARACTERISTIC C: axis X: compu method "CM_GONE" not found`},
		{"shared axis points that are not there", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_B 0 NO_COMPU_METHOD 0 255
			/begin AXIS_DESCR COM_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 AXIS_PTS_REF AP_GONE /end AXIS_DESCR /end CHARACTERISTIC`, "C", []byte{1, 2, 3}, `CHARACTERISTIC C: COM_AXIS: AXIS_PTS "AP_GONE" not found`},
		{"a curve as axis that is not there", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_B 0 NO_COMPU_METHOD 0 255
			/begin AXIS_DESCR CURVE_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 CURVE_AXIS_REF C_GONE /end AXIS_DESCR /end CHARACTERISTIC`, "C", []byte{1, 2, 3}, `CHARACTERISTIC C: CURVE_AXIS: CHARACTERISTIC "C_GONE" not found`},
		{"rescale points that are not there", `/begin CHARACTERISTIC C "" CURVE 0x10 RL_B 0 NO_COMPU_METHOD 0 255
			/begin AXIS_DESCR RES_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 AXIS_PTS_REF AP_GONE /end AXIS_DESCR /end CHARACTERISTIC`, "C", []byte{1, 2, 3}, `CHARACTERISTIC C: RES_AXIS: AXIS_PTS "AP_GONE" not found`},
		{"axis points with a record layout that is not there", `/begin AXIS_PTS A "" 0x10 NO_INPUT_QUANTITY RL_GONE 0 NO_COMPU_METHOD 3 0 255 /end AXIS_PTS`, "A", []byte{1}, `AXIS_PTS A: record layout "RL_GONE" not found`},
		{"axis points that are not in the data", `/begin AXIS_PTS A "" 0x10 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 3 0 255 /end AXIS_PTS`, "A", []byte{3, 1}, "AXIS_PTS A: address 0x12 not contained in data file"},
		{"more axis points than there may be", `/begin AXIS_PTS A "" 0x10 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 3 0 255 /end AXIS_PTS`, "A", []byte{9, 1, 2, 3}, "AXIS_PTS A: NO_AXIS_PTS_X = 9 exceeds maximum 3"},
		{"axis points with a conversion that is not there", `/begin AXIS_PTS A "" 0x10 NO_INPUT_QUANTITY RL_AX 0 CM_GONE 3 0 255 /end AXIS_PTS`, "A", []byte{1, 5}, `AXIS_PTS A: compu method "CM_GONE" not found`},
		{"a blob that is not in the data", `/begin BLOB B "" 0x10 8 /end BLOB`, "B", []byte{1, 2, 3}, "blob B: address 0x10 not contained in data file"},
		{"a blob behind a pointer that is not in the data", `/begin BLOB B "" 0x10 8 ADDRESS_TYPE PLONG /end BLOB`, "B", []byte{1, 2}, "address 0x10 not contained in data file"},
	} {
		m := parseSnippet(t, layouts+c.object)
		v, err := m.ReadValues(c.read, testMem{0x10, c.data})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v\n want an error with %q (values %v)", c.name, err, c.want, v.Raw)
		}
	}
}

// Axis points that are stored as the differences to the point before,
// pairs for a rescaled axis in falling order, and a blob behind a
// pointer of each size.
func TestAxisPointsAndBlobs(t *testing.T) {
	m := parseSnippet(t, `
/begin RECORD_LAYOUT RL_AX NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_RESCALE NO_RESCALE_X 1 UBYTE AXIS_RESCALE_X 2 UBYTE 4 INDEX_DECR DIRECT /end RECORD_LAYOUT
/begin AXIS_PTS Steps "" 0x10 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 4 0 255 DEPOSIT DIFFERENCE /end AXIS_PTS
/begin AXIS_PTS Plain "" 0x10 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 4 0 255 DEPOSIT ABSOLUTE /end AXIS_PTS
/begin AXIS_PTS Pairs "" 0x20 NO_INPUT_QUANTITY RL_RESCALE 0 NO_COMPU_METHOD 4 0 255 /end AXIS_PTS
/begin BLOB Direct "" 0x30 4 /end BLOB
/begin BLOB ByByte "" 0x40 4 ADDRESS_TYPE PBYTE /end BLOB
/begin BLOB ByWord "" 0x42 4 ADDRESS_TYPE PWORD /end BLOB
/begin BLOB ByLong "" 0x44 4 ADDRESS_TYPE PLONG /end BLOB
/begin BLOB ByLongLong "" 0x48 4 ADDRESS_TYPE PLONGLONG /end BLOB
`)
	b := make([]byte, 0x60)
	copy(b[0x10:], []byte{4, 10, 5, 5, 20})        // 10, then 5, 5 and 20 more
	copy(b[0x20:], []byte{3, 0, 0, 50, 3, 200, 7}) // three pairs of axis value and place, the last one first
	copy(b[0x30:], []byte{0xD0, 0xD1, 0xD2, 0xD3}) // the blob at its address
	copy(b[0x40:], []byte{0x50})                   // pointers to 0x50, 0x51, 0x52 and 0x53
	copy(b[0x42:], []byte{0x51, 0})
	copy(b[0x44:], []byte{0x52, 0, 0, 0})
	copy(b[0x48:], []byte{0x53, 0, 0, 0, 0, 0, 0, 0})
	copy(b[0x50:], []byte{0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0xA6})
	mem := testMem{0, b}
	read := func(name string) CalibrationValues {
		t.Helper()
		v, err := m.ReadValues(name, mem)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return v
	}
	if v := read("Steps"); !reflect.DeepEqual(v.Raw, []float64{10, 15, 20, 40}) {
		t.Errorf("points stored as differences: %v", v.Raw)
	}
	if v := read("Plain"); !reflect.DeepEqual(v.Raw, []float64{10, 5, 5, 20}) {
		t.Errorf("points stored as they are: %v", v.Raw)
	}
	if v := read("Pairs"); !reflect.DeepEqual(v.RescalePairs, [][2]float64{{200, 7}, {50, 3}, {0, 0}}) {
		t.Errorf("the pairs of a rescaled axis, stored in falling order: %v", v.RescalePairs)
	}
	for name, want := range map[string][]byte{"Direct": {0xD0, 0xD1, 0xD2, 0xD3}, "ByByte": {0xA0, 0xA1, 0xA2, 0xA3}, "ByWord": {0xA1, 0xA2, 0xA3, 0xA4}, "ByLong": {0xA2, 0xA3, 0xA4, 0xA5},
		"ByLongLong": {0xA3, 0xA4, 0xA5, 0xA6}} {
		if v := read(name); v.Kind != "BLOB" || !bytes.Equal(v.Bytes, want) {
			t.Errorf("the blob %s: %X, want %X", name, v.Bytes, want)
		}
	}
}
