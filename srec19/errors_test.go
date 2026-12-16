package srec19

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A record with a wrong checksum is an error wherever it stands and however
// many goroutines read the file, and so are two records for one address in
// different shares of the file.
func TestParallelDecodeErrors(t *testing.T) {
	old := parallelMinSize
	parallelMinSize = 0
	defer func() { parallelMinSize = old }()
	var b strings.Builder
	for i := 0; i < 400; i++ {
		b.WriteString(srecord('3', uint32(0x1000+4*i), []byte{byte(i), 1, 2, 3}))
	}
	text := b.String()
	lines := strings.SplitAfter(text, "\n")
	for _, at := range []int{0, 199, 399} {
		l := strings.TrimRight(lines[at], "\r\n")
		sum := "00"
		if strings.HasSuffix(l, sum) {
			sum = "01"
		}
		bad := strings.Join(lines[:at], "") + l[:len(l)-2] + sum + "\r\n" + strings.Join(lines[at+1:], "")
		for w := 1; w <= 9; w++ {
			if _, err := decodeTextWorkers(bad, w); err == nil {
				t.Errorf("a wrong checksum in line %d is not seen by %d goroutines", at+1, w)
			}
		}
		if _, err := parseHex(strings.Split(bad, "\r\n")); err == nil {
			t.Errorf("a wrong checksum in line %d is not seen line by line", at+1)
		}
	}
	for w := 1; w <= 9; w++ {
		if _, err := decodeTextWorkers(text+lines[0], w); err == nil {
			t.Errorf("an address given twice is not seen by %d goroutines", w)
		}
	}
	if im, err := parseHex(strings.Split(text, "\r\n")); err != nil || im.Size() != 1600 {
		t.Errorf("400 records line by line: %v, %v", im.Size(), err)
	}
}

// A file that is not there and a file with a record that is wrong give an
// error and no data; an empty file is a file without data.
func TestFilesThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	if im, err := ParseFromFile(filepath.Join(dir, "none.s19")); err == nil || im != nil {
		t.Errorf("a file that is not there: %v, %v", im, err)
	}
	bad := filepath.Join(dir, "bad.s19")
	if err := os.WriteFile(bad, []byte("S1051000AABB85\nS1051002AABB00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if im, err := ParseFromFile(bad); err == nil || im != nil {
		t.Errorf("a file with a wrong checksum: %v, %v", im, err)
	}
	empty := filepath.Join(dir, "empty.s19")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if im, err := ParseFromFile(empty); err != nil || im.Size() != 0 {
		t.Errorf("an empty file: %v, %v", im, err)
	}
}
