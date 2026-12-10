package memory

import (
	"bytes"
	"testing"
)

func build(t *testing.T, recs ...Segment) *Image {
	t.Helper()
	var b Builder
	for _, r := range recs {
		b.Add(r.Start, r.Data)
	}
	im, err := b.Image()
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func TestBuilderMergesAndSorts(t *testing.T) {
	im := build(t,
		Segment{0x200, []byte{5, 6}},
		Segment{0x100, []byte{1, 2}},
		Segment{0x102, []byte{3, 4}}, // continues 0x100 out of file order
		Segment{0x202, []byte{7}},
	)
	if len(im.Segments) != 2 || im.Size() != 7 {
		t.Fatalf("got %+v", im.Segments)
	}
	if !bytes.Equal(im.Segments[0].Data, []byte{1, 2, 3, 4}) || im.Segments[0].Start != 0x100 {
		t.Fatalf("first segment %+v", im.Segments[0])
	}
}

func TestReadBytes(t *testing.T) {
	im := &Image{Segments: []Segment{{0x10, []byte{1, 2, 3}}, {0x13, []byte{4, 5}}, {0x20, []byte{9}}}}
	cases := []struct {
		addr, n uint32
		want    []byte
		ok      bool
	}{
		{0x10, 3, []byte{1, 2, 3}, true},
		{0x11, 3, []byte{2, 3, 4}, true}, // spans two touching segments
		{0x14, 2, nil, false},            // runs into a gap
		{0x0F, 1, nil, false},
		{0x20, 1, []byte{9}, true},
		{0x21, 1, nil, false},
	}
	for _, c := range cases {
		got, err := im.ReadBytes(c.addr, c.n)
		if (err == nil) != c.ok || !bytes.Equal(got, c.want) {
			t.Errorf("ReadBytes(0x%X,%d) = %v, %v", c.addr, c.n, got, err)
		}
	}
	if b, ok := im.Byte(0x14); !ok || b != 5 {
		t.Errorf("Byte(0x14) = %v %v", b, ok)
	}
	if m := im.ToMap(); len(m) != 6 || m[0x13] != 4 {
		t.Errorf("ToMap = %v", m)
	}
}

// Data up to the last address is an image; data that runs past it is
// refused, it would lie on the first addresses again.
func TestBuilderRejectsDataPastTheLastAddress(t *testing.T) {
	im := build(t, Segment{0xFFFFFFF0, make([]byte, 8)}, Segment{0xFFFFFFF8, make([]byte, 8)})
	if len(im.Segments) != 1 || im.Segments[0].End() != 1<<32 {
		t.Fatalf("got %+v", im.Segments)
	}
	var b Builder
	b.Add(0, []byte{1, 2})
	b.Add(0xFFFFFFF8, make([]byte, 9))
	if im, err := b.Image(); err == nil {
		t.Fatalf("data past the last address gives the image %+v", im.Segments)
	}
}

func TestBuilderRejectsOverlap(t *testing.T) {
	var b Builder
	b.Add(0x100, []byte{1, 2, 3})
	b.Add(0x200, []byte{1})
	b.Add(0x102, []byte{9})
	if _, err := b.Image(); err == nil {
		t.Fatal("overlap not detected")
	}
}
