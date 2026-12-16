package ihex32

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/memory"
)

// sound returns what is wrong with an image: every segment holds data and
// ends inside the address space, and the segments are sorted and neither
// overlap nor touch.
func sound(im *memory.Image) error {
	for i, s := range im.Segments {
		if len(s.Data) == 0 {
			return fmt.Errorf("segment %d at 0x%X is empty", i, s.Start)
		}
		if s.End() > 1<<32 {
			return fmt.Errorf("segment %d at 0x%X with %d bytes ends behind the address space", i, s.Start, len(s.Data))
		}
		if i > 0 && uint64(s.Start) <= im.Segments[i-1].End() {
			return fmt.Errorf("segment %d at 0x%X is not behind segment %d, which ends at 0x%X", i, s.Start, i-1, im.Segments[i-1].End())
		}
	}
	return nil
}

// decodedAlike decodes a text in one piece, in several pieces and line by
// line and fails when the three ways disagree. It returns the image, nil
// for a text that is refused.
func decodedAlike(t *testing.T, text string, pieces uint8) *memory.Image {
	want, errWant := decodeText(text, 1, nil)
	if errWant == nil {
		if err := sound(want); err != nil {
			t.Fatal(err)
		}
	}
	workers := 2 + int(pieces%7)
	got, err := decodeText(text, workers, nil)
	if (err == nil) != (errWant == nil) {
		t.Fatalf("in one piece: %v, in %d pieces: %v", errWant, workers, err)
	}
	if err == nil && !reflect.DeepEqual(got, want) {
		t.Fatalf("in %d pieces the text gives other segments or warnings than in one", workers)
	}
	got, err = parseHex(strings.Split(text, "\n"))
	if (err == nil) != (errWant == nil) {
		t.Fatalf("in one piece: %v, line by line: %v", errWant, err)
	}
	if err == nil && !reflect.DeepEqual(got, want) {
		t.Fatal("line by line the text gives other segments or warnings than in one piece")
	}
	if errWant != nil {
		return nil
	}
	return want
}

// everyPiece lets decodeText split texts of any size while f runs.
func everyPiece(f *testing.F) {
	old := parallelMinSize
	parallelMinSize = 0
	f.Cleanup(func() { parallelMinSize = old })
}

// firstLines returns the first lines of a file, "" if it is not there.
func firstLines(path string, n int) string {
	text, err := readFileToString(path, defaultLog.Get())
	if err != nil {
		return ""
	}
	return strings.Join(strings.SplitAfterN(text, "\n", n+1)[:n], "")
}

// compare fails when an image does not hold exactly the bytes of want.
func compare(t *testing.T, text string, im *memory.Image, want map[uint32]byte) {
	if im.Size() != len(want) {
		t.Fatalf("%d bytes read, %d written:\n%s", im.Size(), len(want), text)
	}
	for addr, b := range im.ToMap() {
		if w, ok := want[addr]; !ok || w != b {
			t.Fatalf("0x%X reads 0x%02X, written 0x%02X (there: %v):\n%s", addr, b, w, ok, text)
		}
	}
}

// Whatever a text holds, decoding it ends with an image or an error, and
// the same one in one piece, in several pieces and line by line.
//
// The inputs to start from are a few records. With a whole file as input
// (330 kB) a run did 78 inputs in ten minutes: nearly every change of a
// byte breaks a checksum, the old target wrote the whole input into a log
// file for each, and the fuzzer spent its time making inputs smaller.
func FuzzParseHex(f *testing.F) {
	for _, text := range []string{
		"",
		":00000001FF\r\n",
		record(0, 4, []byte{0x00, 0x01}) + record(0x6000, 0, []byte{1, 2, 3, 4}) + record(0x6004, 0, []byte{5, 6}) + ":00000001FF\r\n",
		record(0x10, 0, []byte{0xAA}) + record(0, 2, []byte{0x12, 0x00}) + record(0x10, 0, []byte{0xBB}) + record(0, 4, []byte{0xFF, 0xFF}) + record(0xFFF0, 0, make([]byte, 16)),
		record(0x100, 0, []byte{1, 2}) + record(0x101, 0, []byte{3}),                             // one address twice
		strings.ToLower(record(0xABCD, 0, []byte{0xDE, 0xAD, 0xBE, 0xEF})) + "\n\n; no record\n", // small letters, other line ends
		":0400100001020304F1\n",      // wrong checksum
		":04001000010203\n:zz\n:0\n", // cut off
		record(0, 4, []byte{0xFF, 0xFF}) + record(0xFFF8, 0, make([]byte, 16)), // past the last address
		firstLines("../testing/ASAP2_Demo_V171.hex", 6),
	} {
		f.Add(text, uint8(1))
	}
	everyPiece(f)
	f.Fuzz(func(t *testing.T, text string, pieces uint8) {
		decodedAlike(t, text, pieces)
	})
}

// written writes the records a script describes and returns the text, the
// bytes it holds by address and whether an address is written twice. The
// first byte of the script chooses line ends and letter case; then every
// four bytes are one record (kind, address, length) followed by its data.
func written(script []byte) (text string, want map[uint32]byte, twice bool) {
	end, small := "\r\n", false
	if len(script) > 0 {
		if script[0]&1 != 0 {
			end = "\n"
		}
		small = script[0]&2 != 0
		script = script[1:]
	}
	want = map[uint32]byte{}
	var b strings.Builder
	var base uint32
	for len(script) >= 4 {
		kind, addr, n := script[0]%8, uint16(script[1])<<8|uint16(script[2]), int(script[3])%33
		script = script[4:]
		switch kind {
		case 5: // extended segment address
			base = uint32(addr) << 4
			b.WriteString(record(0, 2, []byte{byte(addr >> 8), byte(addr)}))
		case 6: // extended linear address
			base = uint32(addr) << 16
			b.WriteString(record(0, 4, []byte{byte(addr >> 8), byte(addr)}))
		case 7: // what a decoder passes over
			switch n % 5 {
			case 0:
				b.WriteString("\r\n")
			case 1:
				b.WriteString(":00000001FF\r\n") // end of file; data behind it is read all the same
			case 2:
				b.WriteString(record(0, 5, []byte{0, 0, byte(addr >> 8), byte(addr)})) // start linear address
			case 3:
				b.WriteString(record(0, 3, []byte{0, 0, byte(addr >> 8), byte(addr)})) // start segment address
			case 4:
				b.WriteString("this is no record\r\n")
			}
		default: // data
			if n > len(script) {
				n = len(script)
			}
			if int(addr)+n > 0x10000 { // a record does not leave its 64 kB
				n = 0x10000 - int(addr)
			}
			b.WriteString(record(addr, 0, script[:n]))
			for i, x := range script[:n] {
				a := base + uint32(addr) + uint32(i)
				if _, ok := want[a]; ok {
					twice = true
				}
				want[a] = x
			}
			script = script[n:]
		}
	}
	text = strings.ReplaceAll(b.String(), "\r\n", end)
	if small {
		text = strings.ToLower(text)
	}
	return text, want, twice
}

// A file of records with right checksums is read as the bytes the records
// hold, at their addresses, however the records are ordered and wherever
// the address records stand; it is refused when it writes an address twice.
func FuzzRecords(f *testing.F) {
	f.Add([]byte{0}, uint8(0))
	f.Add([]byte{0, 6, 0x00, 0x01, 0, 0, 0x60, 0x00, 4, 1, 2, 3, 4, 1, 0x60, 0x04, 2, 5, 6, 7, 0, 0, 1}, uint8(1))
	f.Add([]byte{3, 0, 0x00, 0x10, 1, 0xAA, 5, 0x12, 0x00, 0, 0, 0x00, 0x10, 1, 0xBB, 6, 0xFF, 0xFF, 0, 0, 0xFF, 0xF0, 16, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, uint8(3))
	f.Add([]byte{1, 0, 0x01, 0x00, 2, 1, 2, 7, 0, 0, 4, 0, 0x01, 0x01, 1, 3}, uint8(2)) // one address twice
	everyPiece(f)
	f.Fuzz(func(t *testing.T, script []byte, pieces uint8) {
		text, want, twice := written(script)
		im := decodedAlike(t, text, pieces)
		if twice {
			if im != nil {
				t.Fatalf("an address is written twice and the text is read:\n%s", text)
			}
			return
		}
		if im == nil {
			t.Fatalf("refused:\n%s", text)
		}
		compare(t, text, im, want)
	})
}
