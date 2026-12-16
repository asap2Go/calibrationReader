package calibrationReader

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/a2l"
)

// bytesAt is a memory of a few bytes, by their address.
type bytesAt map[uint32]byte

func (m bytesAt) ReadBytes(addr uint32, n uint32) ([]byte, error) {
	out := make([]byte, n)
	for i := range out {
		b, ok := m[addr+uint32(i)]
		if !ok {
			return nil, errNotThere
		}
		out[i] = b
	}
	return out, nil
}

var errNotThere = &notThere{}

type notThere struct{}

func (*notThere) Error() string { return "not in the data" }

// hexRecord writes a record of Intel HEX with its checksum.
func hexRecord(kind byte, address uint16, data ...byte) string {
	rec := append([]byte{byte(len(data)), byte(address >> 8), byte(address), kind}, data...)
	var sum byte
	for _, b := range rec {
		sum += b
	}
	return fmt.Sprintf(":%X", append(rec, -sum))
}

// sRecord writes an S-record with its checksum; kind is 1, 2 or 3 for
// an address of two, three or four bytes.
func sRecord(kind int, address uint32, data ...byte) string {
	var rec []byte
	for i := kind; i >= 0; i-- {
		rec = append(rec, byte(address>>(8*uint(i))))
	}
	rec = append(rec, data...)
	rec = append([]byte{byte(len(rec) + 1)}, rec...)
	var sum byte
	for _, b := range rec {
		sum += b
	}
	return fmt.Sprintf("S%d%X", kind, append(rec, ^sum))
}

// A data file is written again with the bytes of the memory: only the
// records whose data differs change, with a new checksum, and
// everything else of the file stays as it is, also what is no record.
func TestPatchDataFile(t *testing.T) {
	// the helpers of this test write the records that textbooks show
	if got := hexRecord(0, 0x0030, 0x02, 0x33, 0x7A); got != ":0300300002337A1E" {
		t.Fatalf("a record of Intel HEX: %s", got)
	}
	if got := sRecord(1, 0x7AF0, 0x0A, 0x0A, 0x0D, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0); got != "S1137AF00A0A0D0000000000000000000000000061" {
		t.Fatalf("an S-record: %s", got)
	}
	for _, c := range []struct {
		name    string
		file    string
		mem     bytesAt
		want    string
		changed int
	}{
		{"the textbook record of Intel HEX with one byte changed", ":0300300002337A1E\n:00000001FF\n", bytesAt{0x30: 0x02, 0x31: 0x34, 0x32: 0x7A}, ":0300300002347A1D\n:00000001FF\n", 1},
		{"the textbook S-record with one byte changed", "S1137AF00A0A0D0000000000000000000000000061\n",
			bytesAt{0x7AF0: 0x0B, 0x7AF1: 0x0A, 0x7AF2: 0x0D, 0x7AF3: 0, 0x7AF4: 0, 0x7AF5: 0, 0x7AF6: 0, 0x7AF7: 0, 0x7AF8: 0, 0x7AF9: 0, 0x7AFA: 0, 0x7AFB: 0, 0x7AFC: 0, 0x7AFD: 0, 0x7AFE: 0, 0x7AFF: 0},
			"S1137AF00B0A0D0000000000000000000000000060\n", 1},
		{"Intel HEX above 64 kB: one of two records, between lines that are no records, with both line ends",
			hexRecord(4, 0, 0x00, 0x01) + "\r\n" + hexRecord(0, 0x1000, 1, 2) + "\r\n  " + hexRecord(0, 0x1002, 3, 4) + "\n; a note\n:00000001FF\r\n",
			bytesAt{0x11000: 1, 0x11001: 2, 0x11002: 0xAA, 0x11003: 4},
			hexRecord(4, 0, 0x00, 0x01) + "\r\n" + hexRecord(0, 0x1000, 1, 2) + "\r\n  " + hexRecord(0, 0x1002, 0xAA, 4) + "\n; a note\n:00000001FF\r\n", 1},
		{"Intel HEX with a segment address, in small letters",
			strings.ToLower(hexRecord(2, 0, 0x10, 0x00) + "\n" + hexRecord(0, 0, 0xAA, 0xBB) + "\n:00000001FF\n"),
			bytesAt{0x10000: 0xAA, 0x10001: 0xCC},
			strings.ToLower(hexRecord(2, 0, 0x10, 0x00) + "\n" + hexRecord(0, 0, 0xAA, 0xCC) + "\n:00000001FF\n"), 1},
		{"Intel HEX: nothing to change, a record outside the memory, and no line end at the end",
			hexRecord(0, 0x1000, 1, 2) + "\n" + hexRecord(0, 0x2000, 5, 6) + "\n:00000001FF",
			bytesAt{0x1000: 1, 0x1001: 2},
			hexRecord(0, 0x1000, 1, 2) + "\n" + hexRecord(0, 0x2000, 5, 6) + "\n:00000001FF", 0},
		{"S-records with addresses of two, three and four bytes",
			"S00600004844521B\n" + sRecord(1, 0x1000, 1, 2, 3) + "\n" + sRecord(2, 0x011000, 5, 6, 7) + "\n" + sRecord(3, 0x00011100, 8, 9, 0x10) + "\nS9030000FC\n",
			bytesAt{0x1000: 0x11, 0x1001: 2, 0x1002: 3, 0x11000: 5, 0x11001: 0x66, 0x11002: 7, 0x11100: 8, 0x11101: 9, 0x11102: 0x77},
			"S00600004844521B\n" + sRecord(1, 0x1000, 0x11, 2, 3) + "\n" + sRecord(2, 0x011000, 5, 0x66, 7) + "\n" + sRecord(3, 0x00011100, 8, 9, 0x77) + "\nS9030000FC\n", 3},
		{"S-records in small letters, and lines that are too short, no digits or of another length than they say",
			"s" + strings.ToLower(sRecord(1, 0x1000, 0xAA)[1:]) + "\nS1\nS104100Z0000\nS1051000FF\n",
			bytesAt{0x1000: 0xBB},
			"s" + strings.ToLower(sRecord(1, 0x1000, 0xBB)[1:]) + "\nS1\nS104100Z0000\nS1051000FF\n", 1},
	} {
		got, changed, err := patchDataFile([]byte(c.file), c.mem)
		if err != nil || string(got) != c.want || changed != c.changed {
			t.Errorf("%s: %d records changed, %v\n got %q\nwant %q", c.name, changed, err, got, c.want)
		}
	}
	for _, file := range []string{"", "\n \t\n", "not a data file\n:00000001FF\n", "X1041000AA41\n"} {
		if got, _, err := patchDataFile([]byte(file), bytesAt{}); !errors.Is(err, ErrUnsupportedFile) || !strings.Contains(err.Error(), "neither Intel HEX nor Motorola S-record") {
			t.Errorf("%q: %q, %v", file, got, err)
		}
	}
}

// An object of each kind is found by its name, as the kind it is.
func TestGetObjectByIdent(t *testing.T) {
	cd, err := ReadDescription("testing/ASAP2_Demo_V171_allKeywords.a2l")
	if err != nil {
		t.Fatal(err)
	}
	m, err := cd.Module()
	if err != nil {
		t.Fatal(err)
	}
	// one name of every kind of object the module has, with the kind it should come back as
	kinds := map[string]reflect.Type{}
	first := func(objects interface{}) {
		v := reflect.ValueOf(objects)
		if v.Len() == 0 {
			t.Errorf("the demo has no %s", v.Type().Elem())
			return
		}
		name := ""
		for _, k := range v.MapKeys() {
			if name == "" || k.String() < name {
				name = k.String()
			}
		}
		kinds[name] = v.Type().Elem()
	}
	first(m.AxisPts)
	first(m.Characteristics)
	first(m.CompuMethods)
	first(m.CompuTabs)
	first(m.CompuVTabs)
	first(m.CompuVTabRanges)
	first(m.Functions)
	first(m.Groups)
	first(m.Measurements)
	first(m.RecordLayouts)
	first(m.ModPar.SystemConstants)
	first(m.Units)
	if len(kinds) != 12 {
		t.Fatalf("%d kinds of objects with a name of their own, want 12: %v", len(kinds), kinds)
	}
	for name, kind := range kinds {
		found := cd.GetObjectByIdent(name)
		if len(found) != 1 || reflect.TypeOf(found[0]) != kind {
			t.Errorf("%s: found %d objects (%T), want one %s", name, len(found), found, kind)
		}
	}
	if found := cd.GetObjectByIdent("no object has this name"); len(found) != 0 {
		t.Errorf("a name of no object: %v", found)
	}
	var _ a2l.Characteristic = cd.GetObjectByIdent("ASAM.C.SCALAR.UBYTE.IDENTICAL")[0].(a2l.Characteristic)
}
