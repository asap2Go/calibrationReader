package srec19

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
// (300 kB) nearly every change of a byte breaks a checksum, the old target
// wrote the whole input into a log file for each, and the fuzzer spent its
// time making inputs smaller.
func FuzzParseHex(f *testing.F) {
	for _, text := range []string{
		"",
		srecord('0', 0, []byte("HDR")) + srecord('3', 0x80000000, []byte{1, 2, 3, 4}) + srecord('3', 0x80000004, []byte{5, 6}) + srecord('5', 2, nil) + srecord('7', 0, nil),
		srecord('1', 0x1000, []byte{0xAA}) + srecord('2', 0x123456, []byte{0xBB, 0xCC}) + srecord('9', 0, nil),
		srecord('3', 0xFFFFFFF0, make([]byte, 16)) + srecord('8', 0, nil),
		srecord('1', 0x100, []byte{1, 2}) + srecord('1', 0x101, []byte{3}), // one address twice
		strings.ToLower(srecord('1', 0xABCD, []byte{0xDE, 0xAD})) + "\n\n", // small letters, other line ends
		"S1050010010203E0\n",  // wrong checksum
		"S105001001\nSz\nS\n", // cut off
		srecord('3', 0xFFFFFFF8, make([]byte, 16)) + srecord('3', 0, []byte{1}), // past the last address
		firstLines("../testing/ASAP2_Demo_V171_code.s19", 6),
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
// first byte of the script chooses line ends and the case of the digits;
// then every six bytes are one record (kind, address, length) followed by
// its data.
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
	write := func(record string) {
		record = strings.TrimSuffix(record, "\r\n")
		if small {
			record = record[:1] + strings.ToLower(record[1:])
		}
		b.WriteString(record + end)
	}
	for len(script) >= 6 {
		kind, n := script[0]%8, int(script[5])%33
		addr := uint32(script[1])<<24 | uint32(script[2])<<16 | uint32(script[3])<<8 | uint32(script[4])
		script = script[6:]
		typ := byte('3')
		switch kind {
		case 0, 1, 2:
			typ, addr = '1', addr&0xFFFF
		case 3, 4:
			typ, addr = '2', addr&0xFFFFFF
		case 7: // what a decoder passes over
			switch n % 7 {
			case 0:
				b.WriteString(end)
			case 1:
				write(srecord('0', 0, []byte("HDR")))
			case 2:
				write(srecord('5', addr&0xFFFF, nil))
			case 3:
				write(srecord('6', addr&0xFFFFFF, nil))
			case 4:
				write(srecord('7', addr, nil)) // end of file; data behind it is read all the same
			case 5:
				write(srecord('8', addr&0xFFFFFF, nil))
			case 6:
				write(srecord('9', addr&0xFFFF, nil))
			}
			continue
		}
		if n > len(script) {
			n = len(script)
		}
		if uint64(addr)+uint64(n) > 1<<32 { // a record does not leave the address space
			n = int(1<<32 - uint64(addr))
		}
		write(srecord(typ, addr, script[:n]))
		for i, x := range script[:n] {
			a := addr + uint32(i)
			if _, ok := want[a]; ok {
				twice = true
			}
			want[a] = x
		}
		script = script[n:]
	}
	return b.String(), want, twice
}

// A file of records with right checksums is read as the bytes the records
// hold, at their addresses, whatever the kinds of record and their order;
// it is refused when it writes an address twice.
func FuzzRecords(f *testing.F) {
	f.Add([]byte{0}, uint8(0))
	f.Add([]byte{0, 7, 0, 0, 0, 0, 1, 5, 0x80, 0, 0, 0, 4, 1, 2, 3, 4, 5, 0x80, 0, 0, 4, 2, 5, 6, 7, 0, 0, 0, 0, 4}, uint8(1))
	f.Add([]byte{3, 0, 0, 0, 0x10, 0x00, 1, 0xAA, 3, 0, 0x12, 0x34, 0x56, 2, 0xBB, 0xCC, 6, 0xFF, 0xFF, 0xFF, 0xF0, 16, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, uint8(3))
	f.Add([]byte{1, 0, 0, 0, 0x01, 0x00, 2, 1, 2, 7, 0, 0, 0, 0, 0, 1, 0, 0, 0x01, 0x01, 1, 3}, uint8(2)) // one address twice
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
