package a2l

import (
	"fmt"
	"reflect"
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
