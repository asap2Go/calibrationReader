package ihex32

import (
	"reflect"
	"strings"
	"testing"
)

// Lines that are no valid records are skipped and named as warnings of
// the image, with their line numbers, whatever way the text is read.
func TestSkippedLinesAreWarnings(t *testing.T) {
	text := strings.Join([]string{
		":020000040080 7A",              // 1: a blank inside
		":020000040080" + "7A",          // 2
		"",                              // 3: empty lines are no finding
		":0400100001020304E2",           // 4
		"this is no record",             // 5
		":04001400",                     // 6
		":0400140005060708ZZ",           // 7
		":0500140005060708CD",           // 8: says five bytes, has four
		":" + strings.Repeat("00", 300), // 9
		":0400180009101112A8",           // 10
		":00000001FF",                   // 11
		"\x1a",                          // 12: the end of file of DOS is no finding
	}, "\r\n")
	want := []string{
		"line 1 skipped: its digits do not come in pairs",
		"line 5 skipped: not a record",
		"line 6 skipped: too short for a record",
		"line 7 skipped: characters that are no hexadecimal digits",
		"line 8 skipped: its byte count does not fit its length",
		"line 9 skipped: too long for a record",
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
		if b, err := im.ReadBytes(0x00800010, 4); err != nil || !reflect.DeepEqual(b, []byte{1, 2, 3, 4}) {
			t.Errorf("%d workers: the record before the skipped lines reads % X, %v", workers, b, err)
		}
		if b, err := im.ReadBytes(0x00800018, 4); err != nil || !reflect.DeepEqual(b, []byte{9, 0x10, 0x11, 0x12}) {
			t.Errorf("%d workers: the record behind the skipped lines reads % X, %v", workers, b, err)
		}
	}
	im, err := ParseFromFile("../testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	if len(im.Warnings) != 0 {
		t.Errorf("the demo file has warnings: %q", im.Warnings)
	}
}
