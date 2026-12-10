package a2l

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

const curvesAxis = `
/begin RECORD_LAYOUT RL_AXIS
  NO_AXIS_PTS_X 1 UBYTE
  AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT
/end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_SWORD FNC_VALUES 1 SWORD ALTERNATE_CURVES DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_UBYTE FNC_VALUES 1 UBYTE ALTERNATE_CURVES DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_ULONG FNC_VALUES 1 ULONG ALTERNATE_CURVES DIRECT /end RECORD_LAYOUT
/begin AXIS_PTS AX "" 0x1000 NO_INPUT_QUANTITY RL_AXIS 0 NO_COMPU_METHOD 8 0 255 /end AXIS_PTS
/begin AXIS_PTS AX2 "" 0x1010 NO_INPUT_QUANTITY RL_AXIS 0 NO_COMPU_METHOD 8 0 255 /end AXIS_PTS
`

// alternateCurve declares a curve on a common axis.
func alternateCurve(name string, addr uint32, layout, axis string) string {
	return fmt.Sprintf(`
/begin CHARACTERISTIC %s "" CURVE 0x%X %s 0 NO_COMPU_METHOD -40000 5000000000
  /begin AXIS_DESCR COM_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 8 0 255 AXIS_PTS_REF %s /end AXIS_DESCR
/end CHARACTERISTIC`, name, addr, layout, axis)
}

// curvesMem is an image from 0x1000: the axis AX with 5 points and AX2 with
// 2 points, and room for curve data from 0x2000.
func curvesMem() *rwMem {
	m := &rwMem{base: 0x1000, data: make([]byte, 0x1200)}
	copy(m.data[0x00:], []byte{5, 0, 10, 20, 30, 40})
	copy(m.data[0x10:], []byte{2, 1, 2})
	return m
}

// The example of the standard for ALTERNATE_CURVES: an array of five
// structures with the members DT10, DT20, DT30 and DT40, each member a curve
// of its own over the five points of a common axis.
func TestAlternateCurvesStandardExample(t *testing.T) {
	m := parseSnippet(t, curvesAxis+
		alternateCurve("DT10", 0x2000, "RL_SWORD", "AX")+alternateCurve("DT20", 0x2002, "RL_SWORD", "AX")+
		alternateCurve("DT30", 0x2004, "RL_SWORD", "AX")+alternateCurve("DT40", 0x2006, "RL_SWORD", "AX"))
	mem := curvesMem()
	rows := [5][4]int16{{10, 3, 4, 8}, {12, 2, 4, 6}, {17, 9, 5, 8}, {10, 1, 4, 8}, {18, 3, 8, 8}}
	for i, row := range rows {
		for j, v := range row {
			binary.LittleEndian.PutUint16(mem.data[0x1000+i*8+j*2:], uint16(v))
		}
	}
	want := map[string][]float64{
		"DT10": {10, 12, 17, 10, 18},
		"DT20": {3, 2, 9, 1, 3},
		"DT30": {4, 4, 5, 4, 8},
		"DT40": {8, 6, 8, 8, 8},
	}
	for name, w := range want {
		v, err := m.ReadValues(name, mem)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(v.Raw, w) || !reflect.DeepEqual(v.Dims, []int{5}) || !reflect.DeepEqual(v.Axes[0].Raw, []float64{0, 10, 20, 30, 40}) {
			t.Errorf("%s: %v over %v, want %v", name, v.Raw, v.Axes[0].Raw, w)
		}
	}

	// writing one curve changes its column and nothing else
	before := append([]byte(nil), mem.data...)
	if err := m.WriteRaw("DT20", mem, []float64{-1, -2, -3, -4, -5}, WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	for i := range before {
		row, col := (i-0x1000)/8, (i-0x1000)%8
		inColumn := i >= 0x1000 && row < 5 && (col == 2 || col == 3)
		if !inColumn && mem.data[i] != before[i] {
			t.Fatalf("byte 0x%X outside the column of DT20 changed", 0x1000+i)
		}
	}
	if v, _ := m.ReadValues("DT20", mem); !reflect.DeepEqual(v.Raw, []float64{-1, -2, -3, -4, -5}) {
		t.Errorf("DT20 after writing: %v", v.Raw)
	}
	if v, _ := m.ReadValues("DT30", mem); !reflect.DeepEqual(v.Raw, want["DT30"]) {
		t.Errorf("DT30 after writing DT20: %v", v.Raw)
	}
}

// Members of different size: every value is aligned like its data type and
// the row like its largest member, as in a structure
// { ubyte A; uword B; ulong C; ubyte D; } of 12 bytes.
func TestAlternateCurvesAlignment(t *testing.T) {
	m := parseSnippet(t, `
/begin RECORD_LAYOUT RL_UWORD FNC_VALUES 1 UWORD ALTERNATE_CURVES DIRECT /end RECORD_LAYOUT`+curvesAxis+
		alternateCurve("A", 0x2000, "RL_UBYTE", "AX2")+alternateCurve("B", 0x2002, "RL_UWORD", "AX2")+
		alternateCurve("C", 0x2004, "RL_ULONG", "AX2")+alternateCurve("D", 0x2008, "RL_UBYTE", "AX2")+
		// a second name for the column of C, and curves on another axis
		alternateCurve("C_ALIAS", 0x2004, "RL_ULONG", "AX2")+
		alternateCurve("OTHER1", 0x2100, "RL_UBYTE", "AX")+alternateCurve("OTHER2", 0x2101, "RL_UBYTE", "AX"))
	mem := curvesMem()
	copy(mem.data[0x1000:], []byte{1, 0xEE, 2, 0, 3, 0, 0, 0, 4, 0xEE, 0xEE, 0xEE})
	copy(mem.data[0x100C:], []byte{11, 0xEE, 12, 0, 13, 0, 0, 1, 14, 0xEE, 0xEE, 0xEE})
	copy(mem.data[0x1100:], []byte{1, 101, 2, 102, 3, 103, 4, 104, 5, 105})
	want := map[string][]float64{
		"A": {1, 11}, "B": {2, 12}, "C": {3, 13 + 1<<24}, "C_ALIAS": {3, 13 + 1<<24}, "D": {4, 14},
		"OTHER1": {1, 2, 3, 4, 5}, "OTHER2": {101, 102, 103, 104, 105},
	}
	for name, w := range want {
		v, err := m.ReadValues(name, mem)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(v.Raw, w) {
			t.Errorf("%s: %v, want %v", name, v.Raw, w)
		}
	}
}

// Descriptions that do not form a row are reported and nothing is read.
func TestAlternateCurvesErrors(t *testing.T) {
	cases := []struct{ name, a2l, object, want string }{
		{"gap between the curves",
			alternateCurve("A", 0x2000, "RL_SWORD", "AX") + alternateCurve("B", 0x2004, "RL_SWORD", "AX"),
			"A", "do not form one row: B is at 0x2004, the row continues at 0x2002"},
		{"curves that overlap",
			alternateCurve("A", 0x2000, "RL_ULONG", "AX") + alternateCurve("B", 0x2002, "RL_SWORD", "AX"),
			"B", "do not form one row: B is at 0x2002, the row continues at 0x2004"},
		{"curve with an axis of its own",
			`/begin CHARACTERISTIC A "" CURVE 0x2000 RL_SWORD 0 NO_COMPU_METHOD 0 100
			   /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 8 0 255 /end AXIS_DESCR
			 /end CHARACTERISTIC`,
			"A", "needs a common axis"},
		{"map",
			`/begin CHARACTERISTIC A "" MAP 0x2000 RL_SWORD 0 NO_COMPU_METHOD 0 100
			   /begin AXIS_DESCR COM_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 8 0 255 AXIS_PTS_REF AX /end AXIS_DESCR
			   /begin AXIS_DESCR COM_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 8 0 255 AXIS_PTS_REF AX2 /end AXIS_DESCR
			 /end CHARACTERISTIC`,
			"A", "only defined for a CURVE, not for MAP"},
	}
	for _, c := range cases {
		m := parseSnippet(t, curvesAxis+c.a2l)
		_, err := m.ReadValues(c.object, curvesMem())
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

const alternateLayouts = `
/begin RECORD_LAYOUT RL_CURVE_X_FIRST
  AXIS_PTS_X 1 FLOAT32_IEEE INDEX_INCR DIRECT
  FNC_VALUES 2 FLOAT32_IEEE ALTERNATE_WITH_X DIRECT
/end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_CURVE_VALUE_FIRST
  NO_AXIS_PTS_X 1 UBYTE
  FNC_VALUES 2 UBYTE ALTERNATE_WITH_X DIRECT
  AXIS_PTS_X 3 UBYTE INDEX_INCR DIRECT
/end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_MAP_WITH_X
  NO_AXIS_PTS_X 1 UBYTE
  NO_AXIS_PTS_Y 2 UBYTE
  AXIS_PTS_Y 3 UBYTE INDEX_INCR DIRECT
  AXIS_PTS_X 4 UBYTE INDEX_INCR DIRECT
  FNC_VALUES 5 UBYTE ALTERNATE_WITH_X DIRECT
/end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_MAP_WITH_Y
  NO_AXIS_PTS_X 1 UBYTE
  NO_AXIS_PTS_Y 2 UBYTE
  AXIS_PTS_X 3 UBYTE INDEX_INCR DIRECT
  AXIS_PTS_Y 4 UBYTE INDEX_INCR DIRECT
  FNC_VALUES 5 UBYTE ALTERNATE_WITH_Y DIRECT
/end RECORD_LAYOUT
`

// alternateObject declares a curve, map or cuboid with axes of its own.
func alternateObject(name, kind string, addr uint32, layout string, axes int) string {
	s := fmt.Sprintf("\n/begin CHARACTERISTIC %s \"\" %s 0x%X %s 0 NO_COMPU_METHOD 0 255", name, kind, addr, layout)
	for i := 0; i < axes; i++ {
		s += "\n  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR"
	}
	return s + "\n/end CHARACTERISTIC"
}

// ALTERNATE_WITH_X and ALTERNATE_WITH_Y: the points of one axis are stored
// between the function values, and the positions of AXIS_PTS and FNC_VALUES
// say which of the two comes first.
func TestAlternateWithAxis(t *testing.T) {
	m := parseSnippet(t, alternateLayouts+
		alternateObject("CURVE_X_FIRST", "CURVE", 0x1000, "RL_CURVE_X_FIRST", 1)+
		alternateObject("CURVE_VALUE_FIRST", "CURVE", 0x1020, "RL_CURVE_VALUE_FIRST", 1)+
		alternateObject("MAP_WITH_X", "MAP", 0x1040, "RL_MAP_WITH_X", 2)+
		alternateObject("MAP_WITH_Y", "MAP", 0x1060, "RL_MAP_WITH_Y", 2))
	mem := &rwMem{base: 0x1000, data: make([]byte, 0x80)}
	// the layout of the curve in the example of the standard for RECORD_LAYOUT:
	// no stored number of points, x and value alternate, x first
	for i, v := range []float32{1, 10.5, 2, 20.5, 3, 30.5} {
		binary.LittleEndian.PutUint32(mem.data[4*i:], math.Float32bits(v))
	}
	copy(mem.data[0x20:], []byte{3, 11, 1, 12, 2, 13, 3}) // 3 points: value, x, value, x, ...
	// 3 x 2 map with the values 11 21 31 / 12 22 32 over x = 1 2 3, y = 50 60
	copy(mem.data[0x40:], []byte{3, 2, 50, 60, 1, 11, 12, 2, 21, 22, 3, 31, 32}) // y axis, then x with its column
	copy(mem.data[0x60:], []byte{3, 2, 1, 2, 3, 50, 11, 21, 31, 60, 12, 22, 32}) // x axis, then y with its row

	cases := []struct {
		name string
		raw  []float64
		axes [][]float64
	}{
		{"CURVE_X_FIRST", []float64{10.5, 20.5, 30.5}, [][]float64{{1, 2, 3}}},
		{"CURVE_VALUE_FIRST", []float64{11, 12, 13}, [][]float64{{1, 2, 3}}},
		{"MAP_WITH_X", []float64{11, 21, 31, 12, 22, 32}, [][]float64{{1, 2, 3}, {50, 60}}},
		{"MAP_WITH_Y", []float64{11, 21, 31, 12, 22, 32}, [][]float64{{1, 2, 3}, {50, 60}}},
	}
	for _, c := range cases {
		v, err := m.ReadValues(c.name, mem)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(v.Raw, c.raw) {
			t.Errorf("%s: values %v, want %v", c.name, v.Raw, c.raw)
		}
		for d, want := range c.axes {
			if !reflect.DeepEqual(v.Axes[d].Raw, want) {
				t.Errorf("%s: axis %d %v, want %v", c.name, d, v.Axes[d].Raw, want)
			}
		}
	}

	// values written back as they were read leave the image unchanged, and
	// new values and axis points arrive at their alternating places
	before := append([]byte(nil), mem.data...)
	for _, c := range cases {
		if err := m.WriteRaw(c.name, mem, c.raw, WriteOptions{}); err != nil {
			t.Fatal(err)
		}
		for d, axis := range c.axes {
			if err := m.WriteAxisRaw(c.name, d, mem, axis, WriteOptions{}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !reflect.DeepEqual(mem.data, before) {
		t.Error("writing the values that were read changed the image")
	}
	if err := m.WriteRaw("MAP_WITH_X", mem, []float64{1, 2, 3, 4, 5, 6}, WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := m.WriteAxisRaw("MAP_WITH_X", 0, mem, []float64{7, 8, 9}, WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	if got, want := mem.data[0x40:0x4D], []byte{3, 2, 50, 60, 7, 1, 4, 8, 2, 5, 9, 3, 6}; !reflect.DeepEqual(got, want) {
		t.Errorf("MAP_WITH_X after writing: %v, want %v", got, want)
	}
}

// The standard defines ALTERNATE_WITH_X for curves and maps and
// ALTERNATE_WITH_Y for maps only.
func TestAlternateWithAxisNotApplicable(t *testing.T) {
	m := parseSnippet(t, alternateLayouts+
		alternateObject("CURVE_WITH_Y", "CURVE", 0x1060, "RL_MAP_WITH_Y", 1)+
		alternateObject("CUBOID_WITH_X", "CUBOID", 0x1040, "RL_MAP_WITH_X", 3))
	mem := &rwMem{base: 0x1000, data: make([]byte, 0x80)}
	for name, dims := range map[string]int{"CURVE_WITH_Y": 1, "CUBOID_WITH_X": 3} {
		_, err := m.ReadValues(name, mem)
		if want := fmt.Sprintf("not applicable to %d-dimensional object", dims); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want it to contain %q", name, err, want)
		}
	}
}
