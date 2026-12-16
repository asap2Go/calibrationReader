package calibrationReader

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Warnings gives what the two readers put right or left out, the
// description file first, and nothing for files that are in order.
func TestWarnings(t *testing.T) {
	cd, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	if w := cd.Warnings(); w != nil {
		t.Errorf("warnings of the demo: %q", w)
	}

	// the demo data file with a line that is no record, and without the
	// second half of its last data record; git checks the file out with
	// the line ends of the system, so both kinds are split
	text, err := os.ReadFile("testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	text = bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n"))
	lines := strings.Split(strings.TrimRight(string(text), "\n\x1a"), "\n")
	if len(lines) < 100 {
		t.Fatalf("%d lines in the demo data file", len(lines))
	}
	last := len(lines) - 2 // the record before the end of file record
	lines[last] = lines[last][:len(lines[last])/2]
	lines = append(lines[:2], append([]string{"cut here"}, lines[2:]...)...)
	path := filepath.Join(t.TempDir(), "damaged.hex")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	// this description file defines an instance twice and marks a
	// CHARACTERISTIC with READ_WRITE
	cd, err = ReadCalibration("testing/ASAP2_Demo_V171_allKeywords.a2l", path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"INSTANCE MyInstance: defined more than once, the last definition is used",
		"CHARACTERISTIC KI2: READ_WRITE is a keyword of MEASUREMENT and INSTANCE, it is ignored here",
		"data file: line 3 skipped: not a record",
		"data file: line " + strconv.Itoa(last+2) + " skipped: its byte count does not fit its length",
	}
	if got := cd.Warnings(); !reflect.DeepEqual(got, want) {
		t.Errorf("warnings\n%q\nwant\n%q", got, want)
	}

	// a description file alone
	cd, err = ReadDescription("testing/ASAP2_Demo_V171_allKeywords.a2l")
	if err != nil {
		t.Fatal(err)
	}
	if got := cd.Warnings(); !reflect.DeepEqual(got, want[:2]) {
		t.Errorf("warnings of the description file alone: %q", got)
	}
}
