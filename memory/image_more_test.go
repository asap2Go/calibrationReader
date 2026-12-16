package memory

import (
	"bytes"
	"testing"
)

// An image whose segments touch, as a caller may put one together: a range
// that runs from one segment into the next is read and written as one.
func TestRangesOverTouchingSegments(t *testing.T) {
	im := &Image{Segments: []Segment{
		{0x100, []byte{1, 2}},
		{0x102, []byte{3, 4}},
		{0x104, []byte{5, 6}},
		{0x200, []byte{7}},
	}}
	if b, err := im.ReadBytes(0x101, 4); err != nil || !bytes.Equal(b, []byte{2, 3, 4, 5}) {
		t.Errorf("four bytes over three segments: %v, %v", b, err)
	}
	if _, err := im.ReadBytes(0x105, 2); err == nil {
		t.Error("a range that runs past the last touching segment is read")
	}
	if err := im.WriteBytes(0x101, []byte{12, 13, 14, 15}); err != nil {
		t.Fatal(err)
	}
	if b, _ := im.ReadBytes(0x100, 6); !bytes.Equal(b, []byte{1, 12, 13, 14, 15, 6}) {
		t.Errorf("after writing four bytes over three segments: %v", b)
	}
	// a range that is only partly there leaves the image as it was
	if err := im.WriteBytes(0x105, []byte{99, 99}); err == nil {
		t.Error("a range that runs past the last touching segment is written")
	}
	if err := im.WriteBytes(0x1FF, []byte{99, 99}); err == nil {
		t.Error("a range that starts before a segment is written")
	}
	if b, _ := im.ReadBytes(0x104, 2); !bytes.Equal(b, []byte{15, 6}) {
		t.Errorf("after two refused writes: %v", b)
	}
	if b, ok := im.Byte(0x200); !ok || b != 7 {
		t.Errorf("the byte at 0x200: %d, %v", b, ok)
	}
	for _, addr := range []uint32{0xFF, 0x106, 0x201} {
		if _, ok := im.Byte(addr); ok {
			t.Errorf("there is a byte at 0x%X", addr)
		}
	}
	if im.Covered(0x102, 0x100) != 4+1 {
		t.Errorf("of 0x102..0x202 the image holds %d bytes", im.Covered(0x102, 0x100))
	}
}

// No image at all holds nothing.
func TestNoImage(t *testing.T) {
	var im *Image
	if im.Size() != 0 || im.Covered(0, 100) != 0 {
		t.Errorf("no image holds %d bytes, %d of them in the first hundred", im.Size(), im.Covered(0, 100))
	}
}

// Records of a megabyte in all, given in another order than their addresses
// and one of them empty: the parts are copied into one segment by several
// goroutines, each to its place.
func TestLargeSegmentFromParts(t *testing.T) {
	const part = 1 << 18
	want := make([]byte, 5*part)
	for i := range want {
		want[i] = byte(i * 7 >> 3)
	}
	var b Builder
	for _, k := range []int{3, 0, 4, 1, 2} {
		b.Add(uint32(0x8000+k*part), want[k*part:(k+1)*part])
		b.Add(0x10, nil)
	}
	im, err := b.Image()
	if err != nil {
		t.Fatal(err)
	}
	if len(im.Segments) != 1 || im.Segments[0].Start != 0x8000 || !bytes.Equal(im.Segments[0].Data, want) {
		t.Errorf("%d segments, the first at 0x%X with %d bytes", len(im.Segments), im.Segments[0].Start, len(im.Segments[0].Data))
	}
}

// A text is split at line ends into parts that give the text again, however
// many parts are asked for and whether or not its last line is ended.
func TestSplitLines(t *testing.T) {
	for _, text := range []string{"", "one", "one\n", "one\ntwo\nthree\nfour\nfive", "a\n\n\nb\n", "a very long first line that holds more than half of the text\nb\n"} {
		for n := 1; n <= 7; n++ {
			parts := SplitLines(text, n)
			joined := ""
			for i, p := range parts {
				if p == "" || i+1 < len(parts) && p[len(p)-1] != '\n' {
					t.Errorf("%q in %d parts: part %d is %q", text, n, i, p)
				}
				joined += p
			}
			if joined != text || len(parts) > n {
				t.Errorf("%q in %d parts: %q", text, n, parts)
			}
		}
	}
}

// Builders of parts of a file are put together into one, a part moved to
// the addresses it belongs to first.
func TestBuildersOfParts(t *testing.T) {
	var first, second Builder
	first.SetHint(4)
	first.Add(0x10, []byte{1, 2})
	second.Add(0x02, []byte{3, 4})
	second.Shift(0x10)
	first.Append(&second)
	var notes Notes
	im, err := notes.Image(&first)
	if err != nil {
		t.Fatal(err)
	}
	if len(im.Segments) != 1 || im.Segments[0].Start != 0x10 || !bytes.Equal(im.Segments[0].Data, []byte{1, 2, 3, 4}) || len(im.Warnings) != 0 {
		t.Errorf("%+v", im)
	}
	// parts that hold the same address are no image
	second.Add(0x11, []byte{9})
	first.Add(0x10, []byte{1, 2})
	first.Append(&second)
	if im, err := notes.Image(&first); err == nil {
		t.Errorf("two parts with the same address give %+v", im)
	}
}
