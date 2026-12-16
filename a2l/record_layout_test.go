package a2l

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// layoutFields are the parts of a record layout that have a place in
// the record: the name GetRecordLayoutRelativePositions gives each, the
// line that describes it (with its position left open) and its data
// type, "" for a part that has a size instead.
var layoutFields = []struct {
	name, line string
	datatype   DataTypeEnum
}{
	{"FncValues", "FNC_VALUES %d FLOAT32_IEEE ROW_DIR DIRECT", Float32Ieee},
	{"Identification", "IDENTIFICATION %d UWORD", UWORD},
	{"AxisPtsX", "AXIS_PTS_X %d UBYTE INDEX_INCR DIRECT", UBYTE},
	{"AxisPtsY", "AXIS_PTS_Y %d SBYTE INDEX_DECR DIRECT", SBYTE},
	{"AxisPtsZ", "AXIS_PTS_Z %d UWORD INDEX_INCR DIRECT", UWORD},
	{"AxisPts4", "AXIS_PTS_4 %d SWORD INDEX_INCR DIRECT", SWORD},
	{"AxisPts5", "AXIS_PTS_5 %d ULONG INDEX_INCR DIRECT", ULONG},
	{"AxisRescaleX", "AXIS_RESCALE_X %d SLONG 4 INDEX_INCR DIRECT", SLONG},
	{"DistOpX", "DIST_OP_X %d A_UINT64", AUint64},
	{"DistOpY", "DIST_OP_Y %d A_INT64", AInt64},
	{"DistOpZ", "DIST_OP_Z %d FLOAT16_IEEE", Float16Ieee},
	{"DistOp4", "DIST_OP_4 %d FLOAT32_IEEE", Float32Ieee},
	{"DistOp5", "DIST_OP_5 %d FLOAT64_IEEE", Float64Ieee},
	{"NoAxisPtsX", "NO_AXIS_PTS_X %d UBYTE", UBYTE},
	{"NoAxisPtsY", "NO_AXIS_PTS_Y %d SBYTE", SBYTE},
	{"NoAxisPtsZ", "NO_AXIS_PTS_Z %d UWORD", UWORD},
	{"NoAxisPts4", "NO_AXIS_PTS_4 %d SWORD", SWORD},
	{"NoAxisPts5", "NO_AXIS_PTS_5 %d ULONG", ULONG},
	{"NoRescaleX", "NO_RESCALE_X %d SLONG", SLONG},
	{"OffsetX", "OFFSET_X %d A_UINT64", AUint64},
	{"OffsetY", "OFFSET_Y %d A_INT64", AInt64},
	{"OffsetZ", "OFFSET_Z %d FLOAT16_IEEE", Float16Ieee},
	{"Offset4", "OFFSET_4 %d FLOAT32_IEEE", Float32Ieee},
	{"Offset5", "OFFSET_5 %d FLOAT64_IEEE", Float64Ieee},
	{"Reserved", "RESERVED %d WORD", ""},
	{"RipAddrW", "RIP_ADDR_W %d UBYTE", UBYTE},
	{"RipAddrX", "RIP_ADDR_X %d SBYTE", SBYTE},
	{"RipAddrY", "RIP_ADDR_Y %d UWORD", UWORD},
	{"RipAddrZ", "RIP_ADDR_Z %d SWORD", SWORD},
	{"RipAddr4", "RIP_ADDR_4 %d ULONG", ULONG},
	{"RipAddr5", "RIP_ADDR_5 %d SLONG", SLONG},
	{"SrcAddrX", "SRC_ADDR_X %d A_UINT64", AUint64},
	{"SrcAddrY", "SRC_ADDR_Y %d A_INT64", AInt64},
	{"SrcAddrZ", "SRC_ADDR_Z %d FLOAT16_IEEE", Float16Ieee},
	{"SrcAddr4", "SRC_ADDR_4 %d FLOAT32_IEEE", Float32Ieee},
	{"SrcAddr5", "SRC_ADDR_5 %d FLOAT64_IEEE", Float64Ieee},
	{"ShiftOpX", "SHIFT_OP_X %d UBYTE", UBYTE},
	{"ShiftOpY", "SHIFT_OP_Y %d SBYTE", SBYTE},
	{"ShiftOpZ", "SHIFT_OP_Z %d UWORD", UWORD},
	{"ShiftOp4", "SHIFT_OP_4 %d SWORD", SWORD},
	{"ShiftOp5", "SHIFT_OP_5 %d ULONG", ULONG},
}

// layoutOf parses a record layout with the given lines.
func layoutOf(t *testing.T, lines ...string) RecordLayout {
	t.Helper()
	return parseSnippet(t, "/begin RECORD_LAYOUT RL\n"+strings.Join(lines, "\n")+"\n/end RECORD_LAYOUT").RecordLayouts["RL"]
}

// The places of all parts of a record layout, and the data type of
// each: every part is asked for under its own name and gives what its
// own line says.
func TestRecordLayoutPositionsAndDatatypes(t *testing.T) {
	silent(t)
	var lines []string
	want := map[uint16]string{}
	for i, f := range layoutFields {
		lines = append(lines, fmt.Sprintf(f.line, 10+i))
		want[uint16(10+i)] = f.name
	}
	rl := layoutOf(t, lines...)
	if got, err := rl.GetRecordLayoutRelativePositions(); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("the places of all parts: %v, %v\nwant %v", got, err, want)
	}
	empty := RecordLayout{Name: "Empty"}
	if got, err := empty.GetRecordLayoutRelativePositions(); err != nil || len(got) != 0 {
		t.Errorf("the places of no parts: %v, %v", got, err)
	}
	for _, f := range layoutFields {
		got, err := rl.GetDatatypeByFieldName(f.name)
		if f.datatype == "" {
			if err == nil {
				t.Errorf("%s has a size and no data type, and gives %s", f.name, got)
			}
			continue
		}
		if err != nil || got != f.datatype {
			t.Errorf("the data type of %s: %s, %v, want %s", f.name, got, err, f.datatype)
		}
		// a layout without the part has no data type for it
		if got, err := empty.GetDatatypeByFieldName(f.name); err == nil || !strings.Contains(err.Error(), f.name) || !strings.Contains(err.Error(), "Empty") {
			t.Errorf("the data type of %s in a layout without it: %s, %v", f.name, got, err)
		}
	}
	if got, err := rl.GetDatatypeByFieldName("NoSuchPart"); err == nil {
		t.Errorf("the data type of a part that is none: %s", got)
	}
}

// Two parts at one place of the record are an error that names both,
// whichever two they are: every part is put on the place of its
// neighbour in the list and on the place of the values.
func TestRecordLayoutPositionGivenTwice(t *testing.T) {
	silent(t)
	for i, f := range layoutFields {
		for _, other := range []int{(i + 1) % len(layoutFields), 5, 0} {
			if other == i {
				continue
			}
			o := layoutFields[other]
			rl := layoutOf(t, fmt.Sprintf(f.line, 7), fmt.Sprintf(o.line, 7))
			got, err := rl.GetRecordLayoutRelativePositions()
			if err == nil || !strings.Contains(err.Error(), f.name) || !strings.Contains(err.Error(), o.name) || !strings.Contains(err.Error(), "RL") {
				t.Errorf("%s and %s at one place: %v, %v", f.name, o.name, got, err)
			}
			// at two places they are fine
			rl = layoutOf(t, fmt.Sprintf(f.line, 7), fmt.Sprintf(o.line, 8))
			if got, err := rl.GetRecordLayoutRelativePositions(); err != nil || got[7] != f.name || got[8] != o.name || len(got) != 2 {
				t.Errorf("%s and %s at two places: %v, %v", f.name, o.name, got, err)
			}
		}
	}
}
