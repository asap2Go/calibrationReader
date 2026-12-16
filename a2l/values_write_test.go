package a2l

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// rwMem is a writable test image starting at base.
type rwMem struct {
	base uint32
	data []byte
}

func (m *rwMem) ReadBytes(addr, n uint32) ([]byte, error) {
	if addr < m.base || uint64(addr-m.base)+uint64(n) > uint64(len(m.data)) {
		return nil, fmt.Errorf("address 0x%X not contained", addr)
	}
	return m.data[addr-m.base : addr-m.base+n], nil
}

func (m *rwMem) WriteBytes(addr uint32, b []byte) error {
	if _, err := m.ReadBytes(addr, uint32(len(b))); err != nil {
		return err
	}
	copy(m.data[addr-m.base:], b)
	return nil
}

func TestEncodeValue(t *testing.T) {
	for _, order := range []ByteOrderEnum{MsbLast, MsbFirst, MsbFirstMswLast, MsbLastMswFirst} {
		for _, c := range []struct {
			dt DataTypeEnum
			v  float64
		}{{UBYTE, 200}, {SBYTE, -5}, {UWORD, 0xBEEF}, {SWORD, -1234}, {ULONG, 0xDEADBEEF}, {SLONG, -123456789},
			{AUint64, 1 << 52}, {AInt64, -(1 << 40)}, {Float32Ieee, 1.5}, {Float64Ieee, -3.25e10}, {Float16Ieee, 0.15625}} {
			b, err := encodeValue(c.v, c.dt, order)
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := decodeValue(b, c.dt, order); got != c.v {
				t.Errorf("%s %s: wrote %v, read %v (% X)", c.dt, order, c.v, got, b)
			}
		}
	}
	// every half precision value survives decode → encode
	for h := 0; h < 0x10000; h++ {
		f := float16ToFloat64(uint16(h))
		if f != f { // NaN
			continue
		}
		if got := float64ToFloat16(f); got != uint16(h) {
			t.Fatalf("float16 0x%04X -> %v -> 0x%04X", h, f, got)
		}
	}
	if _, err := encodeValue(300, UBYTE, MsbLast); err == nil {
		t.Error("300 accepted for UBYTE")
	}
	if _, err := encodeValue(-1, UWORD, MsbLast); err == nil {
		t.Error("-1 accepted for UWORD")
	}
}

const writeSnippet = `
/begin MOD_COMMON "" BYTE_ORDER MSB_LAST /end MOD_COMMON
/begin COMPU_METHOD CM_RAT "" RAT_FUNC "%5.1" "degC" COEFFS 0 2 100 0 0 1 /end COMPU_METHOD
/begin COMPU_METHOD CM_LIN "" LINEAR "%5.1" "V" COEFFS_LINEAR 0.5 -10 /end COMPU_METHOD
/begin COMPU_METHOD CM_VERB "" TAB_VERB "%5.1" "" COMPU_TAB_REF VT /end COMPU_METHOD
/begin COMPU_VTAB VT "" TAB_VERB 3 0 "off" 1 "on" 7 "limp home" /end COMPU_VTAB
/begin COMPU_METHOD CM_TAB "" TAB_INTP "%5.1" "" COMPU_TAB_REF CT /end COMPU_METHOD
/begin COMPU_TAB CT "" TAB_INTP 3 0 0 10 100 20 400 /end COMPU_TAB
/begin COMPU_METHOD CM_FORM "" FORM "%5.1" "" /begin FORMULA "X1 * 4 + 2" FORMULA_INV "(X1 - 2) / 4" /end FORMULA /end COMPU_METHOD
/begin COMPU_METHOD CM_NOINV "" FORM "%5.1" "" /begin FORMULA "X1 * 4" /end FORMULA /end COMPU_METHOD
/begin RECORD_LAYOUT RL_U8 FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_S16 FNC_VALUES 1 SWORD ROW_DIR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_CURVE
  NO_AXIS_PTS_X 1 UBYTE
  AXIS_PTS_X 2 UBYTE INDEX_DECR DIRECT
  FNC_VALUES 3 SWORD ROW_DIR DIRECT
/end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_MAP
  AXIS_PTS_X 1 UBYTE INDEX_INCR DIRECT
  AXIS_PTS_Y 2 UBYTE INDEX_INCR DIRECT
  FNC_VALUES 3 UBYTE COLUMN_DIR DIRECT
/end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_AX NO_AXIS_PTS_X 1 UBYTE AXIS_PTS_X 2 UBYTE INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin CHARACTERISTIC V_RAT "" VALUE 0x100 RL_S16 0 CM_RAT -50 150 /end CHARACTERISTIC
/begin CHARACTERISTIC V_LIN "" VALUE 0x102 RL_U8 0 CM_LIN -10 117.5 READ_ONLY /end CHARACTERISTIC
/begin CHARACTERISTIC V_VERB "" VALUE 0x103 RL_U8 0 CM_VERB 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC V_TAB "" VALUE 0x104 RL_U8 0 CM_TAB 0 400 /end CHARACTERISTIC
/begin CHARACTERISTIC V_FORM "" VALUE 0x105 RL_U8 0 CM_FORM 0 2000 /end CHARACTERISTIC
/begin CHARACTERISTIC V_NOINV "" VALUE 0x106 RL_U8 0 CM_NOINV 0 2000 /end CHARACTERISTIC
/begin CHARACTERISTIC V_MASK "" VALUE 0x108 RL_S16 0 NO_COMPU_METHOD 0 255 BIT_MASK 0x0FF0 /end CHARACTERISTIC
/begin CHARACTERISTIC CU "" CURVE 0x110 RL_CURVE 0 CM_RAT -50 150
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY CM_LIN 4 -10 117.5 /end AXIS_DESCR
/end CHARACTERISTIC
/begin CHARACTERISTIC MA "" MAP 0x120 RL_MAP 0 NO_COMPU_METHOD 0 255
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 3 0 255 /end AXIS_DESCR
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 2 0 255 DEPOSIT DIFFERENCE /end AXIS_DESCR
/end CHARACTERISTIC
/begin AXIS_PTS AX "" 0x130 NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 4 0 255 DEPOSIT DIFFERENCE /end AXIS_PTS
/begin CHARACTERISTIC TXT "" ASCII 0x140 RL_U8 0 NO_COMPU_METHOD 0 255 NUMBER 8 /end CHARACTERISTIC
/begin CHARACTERISTIC TXT16 "" ASCII 0x148 RL_U8 0 NO_COMPU_METHOD 0 255 NUMBER 8 ENCODING UTF16 /end CHARACTERISTIC
/begin CHARACTERISTIC IN_A "" VALUE 0x150 RL_U8 0 NO_COMPU_METHOD 0 255 /end CHARACTERISTIC
/begin CHARACTERISTIC IN_B "" VAL_BLK 0x151 RL_U8 0 NO_COMPU_METHOD 0 255 MATRIX_DIM 3 /end CHARACTERISTIC
/begin CHARACTERISTIC DEP_1 "" VAL_BLK 0x154 RL_U8 0 NO_COMPU_METHOD 0 255 MATRIX_DIM 3
  /begin DEPENDENT_CHARACTERISTIC "X1 * X2 + 1" IN_A IN_B /end DEPENDENT_CHARACTERISTIC
/end CHARACTERISTIC
/begin CHARACTERISTIC DEP_2 "" VALUE 0x157 RL_U8 0 NO_COMPU_METHOD 0 255
  /begin DEPENDENT_CHARACTERISTIC "max(X1) - X2" DEP_1 IN_A /end DEPENDENT_CHARACTERISTIC
/end CHARACTERISTIC
/begin CHARACTERISTIC DEP_OTHER "" VALUE 0x158 RL_U8 0 NO_COMPU_METHOD 0 255
  /begin DEPENDENT_CHARACTERISTIC "X1 + 1" V_TAB /end DEPENDENT_CHARACTERISTIC
/end CHARACTERISTIC
`

func newWriteMem() *rwMem {
	m := &rwMem{base: 0x100, data: make([]byte, 0x60)}
	copy(m.data[0x10:], []byte{3, 30, 20, 10, 0xCE, 0xFF, 0x64, 0x00, 0x2C, 0x01}) // CU: axis stored 30,20,10 (DECR); values -50, 100, 300
	copy(m.data[0x20:], []byte{1, 2, 3, 10, 5, 11, 12, 21, 22, 31, 32})            // MA: x 1,2,3; y 10,+5; column dir
	copy(m.data[0x30:], []byte{4, 10, 5, 5, 20})                                   // AX: 10,15,20,40
	copy(m.data[0x40:], []byte("abc\x00zzzz"))
	copy(m.data[0x48:], []byte{0, 'h', 0, 'i', 0, 0, 0, 0})
	copy(m.data[0x50:], []byte{2, 1, 2, 3, 0, 0, 0, 0, 99})
	return m
}

func TestWriteValues(t *testing.T) {
	m := parseSnippet(t, writeSnippet)
	mem := newWriteMem()
	opt := WriteOptions{}
	read := func(name string) CalibrationValues {
		t.Helper()
		v, err := m.ReadValues(name, mem)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return v
	}
	mustFail := func(what string, err error, part string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), part) {
			t.Errorf("%s: got %v, want error containing %q", what, err, part)
		}
	}

	// RAT_FUNC raw = 2*phys + 100, rounded to SWORD
	if err := m.WritePhys("V_RAT", mem, []float64{-20.2}, opt); err != nil {
		t.Fatal(err)
	}
	if v := read("V_RAT"); v.Raw[0] != 60 || v.Phys[0] != -20 {
		t.Errorf("V_RAT: %v %v", v.Raw, v.Phys)
	}
	mustFail("limit", m.WritePhys("V_RAT", mem, []float64{151}, opt), "outside the limits")
	if v := read("V_RAT"); v.Raw[0] != 60 {
		t.Errorf("failed write changed the value: %v", v.Raw)
	}
	if err := m.WritePhys("V_RAT", mem, []float64{151}, WriteOptions{IgnoreLimits: true}); err != nil {
		t.Fatal(err)
	}
	mustFail("type range", m.WritePhys("V_RAT", mem, []float64{1e6}, WriteOptions{IgnoreLimits: true}), "does not fit SWORD")
	mustFail("count", m.WritePhys("V_RAT", mem, []float64{1, 2}, opt), "2 values given")

	mustFail("read only", m.WritePhys("V_LIN", mem, []float64{0}, opt), "READ_ONLY")
	if err := m.WritePhys("V_LIN", mem, []float64{40}, WriteOptions{IgnoreReadOnly: true}); err != nil || read("V_LIN").Raw[0] != 100 {
		t.Errorf("V_LIN: %v %v", read("V_LIN").Raw, err)
	}

	if err := m.WriteText("V_VERB", mem, []string{"limp home"}, opt); err != nil || read("V_VERB").Raw[0] != 7 {
		t.Errorf("V_VERB: %v %v", read("V_VERB").Raw, err)
	}
	mustFail("unknown text", m.WriteText("V_VERB", mem, []string{"nope"}, opt), "no text")

	if err := m.WritePhys("V_TAB", mem, []float64{250}, opt); err != nil || read("V_TAB").Raw[0] != 15 {
		t.Errorf("V_TAB: %v %v", read("V_TAB").Raw, err)
	}
	if err := m.WritePhys("V_FORM", mem, []float64{42}, opt); err != nil || read("V_FORM").Raw[0] != 10 {
		t.Errorf("V_FORM: %v %v", read("V_FORM").Raw, err)
	}
	mustFail("no inverse", m.WritePhys("V_NOINV", mem, []float64{4}, opt), "FORMULA_INV missing")

	// BIT_MASK: only the masked bits change
	mem.WriteBytes(0x108, []byte{0x0F, 0xA0})
	if err := m.WriteRaw("V_MASK", mem, []float64{0x5C}, opt); err != nil {
		t.Fatal(err)
	}
	if b, _ := mem.ReadBytes(0x108, 2); b[0] != 0xCF || b[1] != 0xA5 {
		t.Errorf("V_MASK bytes: % X", b)
	}
	mustFail("mask width", m.WriteRaw("V_MASK", mem, []float64{256}, WriteOptions{IgnoreLimits: true}), "does not fit BIT_MASK")

	// curve with INDEX_DECR: logical order is ascending axis
	cu := read("CU")
	if !reflect.DeepEqual(cu.Axes[0].Raw, []float64{10, 20, 30}) || !reflect.DeepEqual(cu.Raw, []float64{300, 100, -50}) {
		t.Fatalf("CU: %v %v", cu.Axes[0].Raw, cu.Raw)
	}
	if err := m.WriteRaw("CU", mem, []float64{1, 2, 3}, opt); err != nil {
		t.Fatal(err)
	}
	if err := m.WriteAxisRaw("CU", 0, mem, []float64{11, 21, 31}, opt); err != nil {
		t.Fatal(err)
	}
	if b, _ := mem.ReadBytes(0x110, 10); !reflect.DeepEqual(b, []byte{3, 31, 21, 11, 3, 0, 2, 0, 1, 0}) {
		t.Errorf("CU bytes: %v", b)
	}
	if err := m.WriteAxisPhys("CU", 0, mem, []float64{-5, 0, 5}, opt); err != nil || !reflect.DeepEqual(read("CU").Axes[0].Raw, []float64{10, 20, 30}) {
		t.Errorf("CU axis phys: %v %v", read("CU").Axes[0].Raw, err)
	}

	// map stored column by column, Y axis as differences
	ma := read("MA")
	if !reflect.DeepEqual(ma.Raw, []float64{11, 21, 31, 12, 22, 32}) || !reflect.DeepEqual(ma.Axes[1].Raw, []float64{10, 15}) {
		t.Fatalf("MA: %v %v", ma.Raw, ma.Axes[1].Raw)
	}
	if err := m.WriteRaw("MA", mem, []float64{1, 2, 3, 4, 5, 6}, opt); err != nil {
		t.Fatal(err)
	}
	if err := m.WriteAxisRaw("MA", 1, mem, []float64{20, 28}, opt); err != nil {
		t.Fatal(err)
	}
	if b, _ := mem.ReadBytes(0x120, 11); !reflect.DeepEqual(b, []byte{1, 2, 3, 20, 8, 1, 4, 2, 5, 3, 6}) {
		t.Errorf("MA bytes: %v", b)
	}

	// AXIS_PTS with DEPOSIT DIFFERENCE
	if err := m.WritePhys("AX", mem, []float64{1, 4, 9, 16}, opt); err != nil {
		t.Fatal(err)
	}
	if b, _ := mem.ReadBytes(0x130, 5); !reflect.DeepEqual(b, []byte{4, 1, 3, 5, 7}) {
		t.Errorf("AX bytes: %v", b)
	}
	mustFail("axis count", m.WritePhys("AX", mem, []float64{1, 2}, opt), "axis has 4 points")
	mustFail("axis order", m.WritePhys("AX", mem, []float64{1, 4, 3, 16}, opt), "not monotonic")
	mustFail("curve axis order", m.WriteAxisRaw("CU", 0, mem, []float64{10, 30, 20}, opt), "not monotonic")
	if err := m.WritePhys("AX", mem, []float64{1, 4, 4, 16}, opt); err != nil { // repeated points are fine
		t.Error(err)
	}

	// strings
	if err := m.WriteString("TXT", mem, "abc", opt); err != nil {
		t.Fatal(err)
	}
	if b, _ := mem.ReadBytes(0x140, 8); string(b) != "abc\x00zzzz" {
		t.Errorf("unchanged text rewrote the object: %q", b)
	}
	if err := m.WriteString("TXT", mem, "Grüße", opt); err != nil {
		t.Fatal(err)
	}
	if b, _ := mem.ReadBytes(0x140, 8); string(b) != "Gr\xfc\xdfe\x00\x00\x00" || read("TXT").String != "Grüße" {
		t.Errorf("TXT: %q", b)
	}
	mustFail("too long", m.WriteString("TXT", mem, "123456789", opt), "needs 9 bytes")
	mustFail("not latin-1", m.WriteString("TXT", mem, "€", opt), "8 bit")
	if err := m.WriteString("TXT16", mem, "a€", opt); err != nil || read("TXT16").String != "a€" {
		t.Errorf("TXT16: %q %v", read("TXT16").String, err)
	}
	mustFail("ascii as value", m.WritePhys("TXT", mem, []float64{1}, opt), "WriteString")
}

func TestUpdateDependents(t *testing.T) {
	m := parseSnippet(t, writeSnippet)
	mem := newWriteMem()
	opt := WriteOptions{}
	if got := m.Dependents("IN_A"); !reflect.DeepEqual(got, []string{"DEP_1", "DEP_2"}) {
		t.Fatalf("dependents: %v", got)
	}
	if err := m.WriteRaw("IN_A", mem, []float64{5}, opt); err != nil {
		t.Fatal(err)
	}
	written, err := m.UpdateDependents(mem, []string{"IN_A"}, opt)
	if err != nil {
		t.Fatal(err)
	}
	// DEP_1 = 5*{1,2,3}+1, DEP_2 = max(DEP_1) - 5; DEP_2 is settled after DEP_1
	if b, _ := mem.ReadBytes(0x154, 4); !reflect.DeepEqual(b, []byte{6, 11, 16, 11}) {
		t.Errorf("dependents: %v", b)
	}
	if len(written) != 2 || written[len(written)-1] != "DEP_2" {
		t.Errorf("written: %v", written)
	}
	// a dependent of an unchanged object keeps its stored value
	if b, _ := mem.ReadBytes(0x158, 1); b[0] != 99 {
		t.Errorf("unrelated dependent changed: %v", b)
	}
	// a result outside the limits is reported, the input stays written
	if err := m.WriteRaw("IN_A", mem, []float64{100}, opt); err != nil {
		t.Fatal(err)
	}
	if _, err := m.UpdateDependents(mem, []string{"IN_A"}, opt); err == nil || !strings.Contains(err.Error(), "outside the limits") {
		t.Errorf("limit violation of a dependent not reported: %v", err)
	}
}

// Axis points are written only with the monotony their axis declares. The
// keyword speaks of the internal values in the order of their index, so a
// conversion that turns the direction around and a layout that stores the
// points from the last to the first do not change what is accepted.
func TestMonotonyOfWrittenAxisPoints(t *testing.T) {
	kinds := []string{"", "MON_INCREASE", "STRICT_INCREASE", "MON_DECREASE", "STRICT_DECREASE", "MONOTONOUS", "STRICT_MON", "NOT_MON"}
	var text strings.Builder
	text.WriteString(`
/begin RECORD_LAYOUT RL_AX AXIS_PTS_X 1 SBYTE INDEX_INCR DIRECT /end RECORD_LAYOUT
/begin RECORD_LAYOUT RL_CU AXIS_PTS_X 1 SBYTE INDEX_DECR DIRECT FNC_VALUES 2 SBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin COMPU_METHOD CM_NEG "" LINEAR "%4.0" "" COEFFS_LINEAR -1 0 /end COMPU_METHOD
/begin AXIS_PTS NEG "" 0x80 NO_INPUT_QUANTITY RL_AX 0 CM_NEG 4 -100 100 MONOTONY STRICT_INCREASE /end AXIS_PTS
/begin TYPEDEF_AXIS T_AX "" NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 4 -100 100 MONOTONY STRICT_INCREASE /end TYPEDEF_AXIS
/begin INSTANCE AsTyped "" T_AX 0x90 /end INSTANCE
/begin INSTANCE Overwritten "" T_AX 0x98
  /begin OVERWRITE THIS 0 MONOTONY MON_DECREASE /end OVERWRITE
/end INSTANCE
`)
	for i, kind := range kinds {
		keyword := ""
		if kind != "" {
			keyword = "MONOTONY " + kind
		}
		fmt.Fprintf(&text, "/begin AXIS_PTS AX%d \"\" 0x%X NO_INPUT_QUANTITY RL_AX 0 NO_COMPU_METHOD 4 -100 100 %s /end AXIS_PTS\n", i, 8*i, keyword)
		fmt.Fprintf(&text, `/begin CHARACTERISTIC CU%d "" CURVE 0x%X RL_CU 0 NO_COMPU_METHOD -100 100
  /begin AXIS_DESCR STD_AXIS NO_INPUT_QUANTITY NO_COMPU_METHOD 4 -100 100 %s /end AXIS_DESCR
/end CHARACTERISTIC
`, i, 0x40+8*i, keyword)
	}
	m := parseSnippet(t, text.String())
	if errs := m.InstanceErrors(); len(errs) != 0 {
		t.Fatal(errs)
	}
	mem := &rwMem{0, make([]byte, 0x100)}
	points := map[string][]float64{
		"rising": {1, 2, 3, 4}, "rising with two alike": {1, 2, 2, 4}, "falling": {4, 3, 2, 1}, "falling with two alike": {4, 2, 2, 1},
		"all alike": {5, 5, 5, 5}, "up and down": {1, 3, 2, 4}, "down and up": {4, 1, 2, 0},
	}
	// what each kind refuses, with the point at which it does
	refused := map[string]map[string]string{
		"": {"up and down": "not monotonic at point 2 (2 after 3)", "down and up": "not monotonic at point 2 (2 after 1)"},
		"MON_INCREASE": {"falling": "not increasing (MONOTONY MON_INCREASE) at point 1 (3 after 4)", "falling with two alike": "point 1",
			"up and down": "point 2 (2 after 3)", "down and up": "point 1"},
		"STRICT_INCREASE": {"rising with two alike": "not strictly increasing (MONOTONY STRICT_INCREASE) at point 2 (2 after 2)",
			"falling": "point 1", "falling with two alike": "point 1", "all alike": "point 1 (5 after 5)", "up and down": "point 2", "down and up": "point 1"},
		"MON_DECREASE": {"rising": "not decreasing (MONOTONY MON_DECREASE) at point 1 (2 after 1)", "rising with two alike": "point 1",
			"up and down": "point 1", "down and up": "point 2 (2 after 1)"},
		"STRICT_DECREASE": {"rising": "point 1", "rising with two alike": "point 1", "all alike": "point 1",
			"falling with two alike": "not strictly decreasing (MONOTONY STRICT_DECREASE) at point 2 (2 after 2)", "up and down": "point 1", "down and up": "point 2"},
		"MONOTONOUS": {"up and down": "not monotonic (MONOTONY MONOTONOUS) at point 2 (2 after 3)", "down and up": "point 2"},
		"STRICT_MON": {"rising with two alike": "not strictly monotonic (MONOTONY STRICT_MON) at point 2 (2 after 2)", "falling with two alike": "point 2",
			"all alike": "point 1", "up and down": "point 2", "down and up": "point 2"},
		"NOT_MON": {},
	}
	for i, kind := range kinds {
		for what, pts := range points {
			want := refused[kind][what]
			for _, write := range []struct {
				object string
				do     func(opt WriteOptions) error
				read   func() []float64
			}{
				{fmt.Sprintf("AXIS_PTS AX%d", i),
					func(opt WriteOptions) error { return m.WriteRaw(fmt.Sprintf("AX%d", i), mem, pts, opt) },
					func() []float64 { v, _ := m.ReadValues(fmt.Sprintf("AX%d", i), mem); return v.Raw }},
				{fmt.Sprintf("CHARACTERISTIC CU%d axis X", i),
					func(opt WriteOptions) error { return m.WriteAxisRaw(fmt.Sprintf("CU%d", i), 0, mem, pts, opt) },
					func() []float64 { v, _ := m.ReadValues(fmt.Sprintf("CU%d", i), mem); return v.Axes[0].Raw }},
			} {
				before := write.read()
				err := write.do(WriteOptions{})
				switch {
				case want == "" && (err != nil || !reflect.DeepEqual(write.read(), pts)):
					t.Errorf("%s (MONOTONY %q), points %s: %v, the points are %v", write.object, kind, what, err, write.read())
				case want != "" && (err == nil || !strings.HasPrefix(err.Error(), write.object+": axis points are not ") || !strings.Contains(err.Error(), want)):
					t.Errorf("%s (MONOTONY %q), points %s: %v, want an error with %q", write.object, kind, what, err, want)
				case want != "" && !reflect.DeepEqual(write.read(), before):
					t.Errorf("%s (MONOTONY %q), points %s: the refused points changed the object to %v", write.object, kind, what, write.read())
				}
				if err := write.do(WriteOptions{IgnoreMonotony: true}); err != nil || !reflect.DeepEqual(write.read(), pts) {
					t.Errorf("%s (MONOTONY %q), points %s, without the check: %v, the points are %v", write.object, kind, what, err, write.read())
				}
			}
		}
	}
	// the curves store their points from the last to the first
	if err := m.WriteAxisRaw("CU2", 0, mem, []float64{1, 2, 3, 4}, WriteOptions{}); err != nil {
		t.Fatal(err)
	}
	if b, _ := mem.ReadBytes(0x40+8*2, 4); !reflect.DeepEqual(b, []byte{4, 3, 2, 1}) {
		t.Errorf("the strictly rising points of CU2 in memory: %v", b)
	}
	// physical values that fall are internal values that rise
	if err := m.WritePhys("NEG", mem, []float64{4, 3, 2, 1}, WriteOptions{}); err != nil {
		t.Errorf("falling physical values of rising internal ones: %v", err)
	}
	if err := m.WritePhys("NEG", mem, []float64{1, 2, 3, 4}, WriteOptions{}); err == nil || !strings.Contains(err.Error(), "not strictly increasing (MONOTONY STRICT_INCREASE) at point 1 (-2 after -1)") {
		t.Errorf("rising physical values of falling internal ones: %v", err)
	}
	// an instance has the monotony of its type, or the one that overwrites it
	if err := m.WriteRaw("AsTyped", mem, []float64{4, 3, 2, 1}, WriteOptions{}); err == nil || !strings.Contains(err.Error(), "MONOTONY STRICT_INCREASE") {
		t.Errorf("falling points for an instance of a strictly rising type: %v", err)
	}
	if err := m.WriteRaw("Overwritten", mem, []float64{4, 3, 3, 1}, WriteOptions{}); err != nil {
		t.Errorf("falling points for an instance overwritten to fall: %v", err)
	}
	if err := m.WriteRaw("Overwritten", mem, []float64{1, 2, 3, 4}, WriteOptions{}); err == nil || !strings.Contains(err.Error(), "MONOTONY MON_DECREASE") {
		t.Errorf("rising points for an instance overwritten to fall: %v", err)
	}
}
