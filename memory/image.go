// Package memory holds an ECU memory image as sorted, contiguous segments.
//
// A HEX or S19 file usually describes a few large contiguous address ranges.
// Storing each range as one []byte needs one byte per data byte, builds in a
// single pass and lets reads return sub-slices without copying.
package memory

import (
	"fmt"
	"sort"
)

// Segment is a contiguous block of bytes starting at Start.
type Segment struct {
	Start uint32
	Data  []byte
}

// End returns the first address after the segment.
func (s *Segment) End() uint64 { return uint64(s.Start) + uint64(len(s.Data)) }

// Image is a memory image made of non-overlapping segments sorted by address.
type Image struct {
	Segments []Segment
}

// find returns the index of the segment containing addr, or -1.
func (im *Image) find(addr uint32) int {
	segs := im.Segments
	// first segment that starts after addr, the candidate is the one before
	i := sort.Search(len(segs), func(i int) bool { return segs[i].Start > addr }) - 1
	if i < 0 || uint64(addr) >= segs[i].End() {
		return -1
	}
	return i
}

// ReadBytes returns n bytes starting at addr. The returned slice aliases the
// image and must not be modified. Ranges spanning two adjacent segments are
// returned as a copy.
func (im *Image) ReadBytes(addr uint32, n uint32) ([]byte, error) {
	i := im.find(addr)
	if i < 0 {
		return nil, fmt.Errorf("address 0x%X not contained in data file", addr)
	}
	s := &im.Segments[i]
	off := uint64(addr - s.Start)
	if off+uint64(n) <= uint64(len(s.Data)) {
		return s.Data[off : off+uint64(n) : off+uint64(n)], nil
	}
	// the range continues in the next segment(s); only possible when they touch
	out := make([]byte, 0, n)
	out = append(out, s.Data[off:]...)
	for j := i + 1; uint32(len(out)) < n; j++ {
		if j >= len(im.Segments) || uint64(im.Segments[j].Start) != im.Segments[j-1].End() {
			return nil, fmt.Errorf("address 0x%X not contained in data file", uint64(addr)+uint64(len(out)))
		}
		need := int(n) - len(out)
		if need > len(im.Segments[j].Data) {
			need = len(im.Segments[j].Data)
		}
		out = append(out, im.Segments[j].Data[:need]...)
	}
	return out, nil
}

// Byte returns the byte at addr and whether the address is contained.
func (im *Image) Byte(addr uint32) (byte, bool) {
	i := im.find(addr)
	if i < 0 {
		return 0, false
	}
	return im.Segments[i].Data[addr-im.Segments[i].Start], true
}

// Size returns the number of data bytes in the image.
func (im *Image) Size() int {
	if im == nil {
		return 0
	}
	n := 0
	for i := range im.Segments {
		n += len(im.Segments[i].Data)
	}
	return n
}

// ToMap converts the image into an address → byte map. This is the former
// representation and costs roughly 15 bytes of memory per data byte; use it
// only for compatibility.
func (im *Image) ToMap() map[uint32]byte {
	m := make(map[uint32]byte, im.Size())
	for _, s := range im.Segments {
		for i, b := range s.Data {
			m[s.Start+uint32(i)] = b
		}
	}
	return m
}

// Builder collects data records in file order and produces an Image.
type Builder struct {
	segs []Segment
}

// Add appends data at addr. The data is copied. Records that continue the
// previous record are merged into the same segment.
func (b *Builder) Add(addr uint32, data []byte) {
	if len(data) == 0 {
		return
	}
	if n := len(b.segs); n > 0 && b.segs[n-1].End() == uint64(addr) {
		b.segs[n-1].Data = append(b.segs[n-1].Data, data...)
		return
	}
	b.segs = append(b.segs, Segment{Start: addr, Data: append(make([]byte, 0, 4096), data...)})
}

// Image sorts and merges the collected segments. Overlapping data is an error,
// as it was for the former map based readers.
func (b *Builder) Image() (*Image, error) {
	segs := b.segs
	sort.SliceStable(segs, func(i, j int) bool { return segs[i].Start < segs[j].Start })
	out := make([]Segment, 0, len(segs))
	for _, s := range segs {
		if n := len(out); n > 0 {
			last := &out[n-1]
			if uint64(s.Start) < last.End() {
				return nil, fmt.Errorf("colliding address values at address 0x%X", s.Start)
			}
			if uint64(s.Start) == last.End() {
				last.Data = append(last.Data, s.Data...)
				continue
			}
		}
		out = append(out, s)
	}
	for i := range out {
		// release spare capacity of the growing buffers
		if cap(out[i].Data) > len(out[i].Data)+len(out[i].Data)/4 {
			out[i].Data = append([]byte(nil), out[i].Data...)
		}
	}
	b.segs = nil
	return &Image{Segments: out}, nil
}

// Covered returns how many bytes of [addr, addr+n) are contained in the image.
func (im *Image) Covered(addr uint32, n uint32) uint32 {
	if im == nil {
		return 0
	}
	lo, hi := uint64(addr), uint64(addr)+uint64(n)
	var c uint64
	for i := range im.Segments {
		s := &im.Segments[i]
		a, b := uint64(s.Start), s.End()
		if b <= lo || a >= hi {
			continue
		}
		if a < lo {
			a = lo
		}
		if b > hi {
			b = hi
		}
		c += b - a
	}
	return uint32(c)
}
