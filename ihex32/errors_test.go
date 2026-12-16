package ihex32

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// A file that is not there and a file with a record that is wrong give an
// error; an empty file is a file without data.
func TestFilesThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	if im, err := ParseFromFile(filepath.Join(dir, "none.hex")); err == nil || im != nil {
		t.Errorf("a file that is not there: %v, %v", im, err)
	}
	bad := filepath.Join(dir, "bad.hex")
	if err := os.WriteFile(bad, []byte(":0100000011EE\n:0100010011EF\n:00000001FF\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if im, err := ParseFromFile(bad); err == nil || im != nil {
		t.Errorf("a file with a wrong checksum: %v, %v", im, err)
	}
	empty := filepath.Join(dir, "empty.hex")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if im, err := ParseFromFile(empty); err != nil || im.Size() != 0 {
		t.Errorf("an empty file: %v, %v", im, err)
	}
}

// Hexadecimal digits in pairs are bytes, in either case of the letters;
// anything else is refused.
func TestHexToByteSlice(t *testing.T) {
	if b, err := HexToByteSlice("00ff7Fa5"); err != nil || !bytes.Equal(b, []byte{0x00, 0xFF, 0x7F, 0xA5}) {
		t.Errorf("00ff7Fa5: %v, %v", b, err)
	}
	if b, err := HexToByteSlice(""); err != nil || len(b) != 0 {
		t.Errorf("no digits: %v, %v", b, err)
	}
	for _, text := range []string{"0", "0g", "00 1", ":00"} {
		if b, err := HexToByteSlice(text); err == nil {
			t.Errorf("%q gives %v", text, b)
		}
	}
}
