package srec19

import (
	"reflect"
	"strings"
	"testing"
)

// Lines that are no valid records are skipped and named as warnings of
// the image, with their line numbers, whatever way the text is read.
func TestSkippedLinesAreWarnings(t *testing.T) {
	text := strings.Join([]string{
		strings.TrimSpace(srecord('3', 0x00800010, []byte{1, 2, 3, 4})), // 1
		"",                               // 2: empty lines are no finding
		"this is no record",              // 3
		"S4050000000000",                 // 4: there is no record of type 4
		"S30100",                         // 5
		"S30",                            // 6
		"S3090080001405060",              // 7
		"S309008000140506ZZZZ",           // 8
		"S30A00800014050607085B",         // 9: says ten bytes, has nine
		"S3" + strings.Repeat("00", 300), // 10
		strings.TrimSpace(srecord('3', 0x00800018, []byte{9, 10, 11})), // 11
	}, "\n")
	want := []string{
		"line 3 skipped: not a record",
		"line 4 skipped: unknown type of record",
		"line 5 skipped: too short for a record",
		"line 6 skipped: too short for a record",
		"line 7 skipped: its digits do not come in pairs",
		"line 8 skipped: characters that are no hexadecimal digits",
		"line 9 skipped: its byte count does not fit its length",
		"line 10 skipped: too long for a record",
	}
	old := parallelMinSize
	parallelMinSize = 0
	defer func() { parallelMinSize = old }()
	for workers := 1; workers <= 6; workers++ {
		im, err := decodeTextWorkers(text, workers)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(im.Warnings, want) {
			t.Errorf("%d workers: warnings\n%q\nwant\n%q", workers, im.Warnings, want)
		}
		if b, err := im.ReadBytes(0x00800018, 3); err != nil || !reflect.DeepEqual(b, []byte{9, 10, 11}) {
			t.Errorf("%d workers: the record behind the skipped lines reads % X, %v", workers, b, err)
		}
	}
	im, err := ParseFromFile("../testing/ASAP2_Demo_V171.s19")
	if err != nil {
		t.Fatal(err)
	}
	if len(im.Warnings) != 0 {
		t.Errorf("the demo file has warnings: %q", im.Warnings)
	}
}
