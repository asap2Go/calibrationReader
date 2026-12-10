// Package memory holds an ECU memory image as sorted, contiguous segments.
//
// A HEX or S19 file usually describes a few large contiguous address ranges.
// Storing each range as one []byte needs one byte per data byte, builds in a
// single pass and lets reads return sub-slices without copying.
package memory

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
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
	// Warnings says what the reader of the data file left out: one text
	// for every line that is no valid record ("line 12 skipped: ..."),
	// in the order of the file. Empty for a file without such lines.
	Warnings []string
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

// WriteBytes overwrites the bytes starting at addr. The whole range must be
// contained in the image (possibly across adjacent segments); the image is
// never grown and stays unchanged when the range is not contained.
func (im *Image) WriteBytes(addr uint32, b []byte) error {
	if im.Covered(addr, uint32(len(b))) != uint32(len(b)) {
		return fmt.Errorf("address range 0x%X..0x%X not contained in data file", addr, uint64(addr)+uint64(len(b)))
	}
	for len(b) > 0 {
		s := &im.Segments[im.find(addr)]
		n := copy(s.Data[addr-s.Start:], b)
		b, addr = b[n:], addr+uint32(n)
	}
	return nil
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
	// hint is the number of data bytes still expected; a new segment
	// reserves that much capacity so it rarely has to grow
	hint int
}

// SetHint sets the number of data bytes still expected (an estimate).
func (b *Builder) SetHint(n int) {
	b.hint = n
}

// Add appends data at addr. The data is copied. Records that continue the
// previous record are merged into the same segment.
func (b *Builder) Add(addr uint32, data []byte) {
	if len(data) == 0 {
		return
	}
	b.hint -= len(data)
	if n := len(b.segs); n > 0 && b.segs[n-1].End() == uint64(addr) {
		b.segs[n-1].Data = append(b.segs[n-1].Data, data...)
		return
	}
	c := b.hint + len(data)
	if c < 4096 {
		c = 4096
	}
	b.segs = append(b.segs, Segment{Start: addr, Data: append(make([]byte, 0, c), data...)})
}

// Shift moves all collected segments by delta (with uint32 wrap-around, as
// base + offset address arithmetic of the record formats).
func (b *Builder) Shift(delta uint32) {
	for i := range b.segs {
		b.segs[i].Start += delta
	}
}

// Append moves the segments of o behind those of b without copying data.
// o is empty afterwards.
func (b *Builder) Append(o *Builder) {
	b.segs = append(b.segs, o.segs...)
	o.segs = nil
}

// Image sorts and merges the collected segments. Overlapping data is an error,
// as it was for the former map based readers, and so is data that runs past
// the last address: it would lie on the first addresses again. Contiguous
// segments are copied once into a buffer of the exact size.
func (b *Builder) Image() (*Image, error) {
	segs := b.segs
	b.segs = nil
	for i := range segs {
		if segs[i].End() > 1<<32 {
			return nil, fmt.Errorf("data at address 0x%X runs past the end of the address space", segs[i].Start)
		}
	}
	sort.SliceStable(segs, func(i, j int) bool { return segs[i].Start < segs[j].Start })
	out := make([]Segment, 0, len(segs))
	for i := 0; i < len(segs); {
		end := segs[i].End()
		size := len(segs[i].Data)
		j := i + 1
		for ; j < len(segs) && uint64(segs[j].Start) <= end; j++ {
			if uint64(segs[j].Start) < end {
				return nil, fmt.Errorf("colliding address values at address 0x%X", segs[j].Start)
			}
			end = segs[j].End()
			size += len(segs[j].Data)
		}
		if j == i+1 {
			s := segs[i]
			// release spare capacity of the growing buffers
			if cap(s.Data) > len(s.Data)+len(s.Data)/2 {
				s.Data = append([]byte(nil), s.Data...)
			}
			out = append(out, s)
		} else {
			out = append(out, Segment{Start: segs[i].Start, Data: concat(segs[i:j], size)})
		}
		i = j
	}
	return &Image{Segments: out}, nil
}

// concat copies the data of contiguous segments into one buffer of the
// given size; large buffers are filled by several goroutines.
func concat(parts []Segment, size int) []byte {
	buf := make([]byte, size)
	workers := runtime.GOMAXPROCS(0)
	if size < 1<<20 || workers < 2 {
		off := 0
		for _, p := range parts {
			off += copy(buf[off:], p.Data)
		}
		return buf
	}
	var wg sync.WaitGroup
	off := 0
	for _, p := range parts {
		wg.Add(1)
		go func(dst, src []byte) {
			defer wg.Done()
			copy(dst, src)
		}(buf[off:off+len(p.Data)], p.Data)
		off += len(p.Data)
	}
	wg.Wait()
	return buf
}

// SplitLines splits text into at most n parts of similar size that each
// end at a line end, so every line is contained in exactly one part.
func SplitLines(text string, n int) []string {
	parts := make([]string, 0, n)
	start := 0
	for k := 1; k <= n && start < len(text); k++ {
		end := len(text)
		if k < n {
			end = len(text) * k / n
			if end < start {
				end = start
			}
			if i := strings.IndexByte(text[end:], '\n'); i >= 0 {
				end += i + 1
			} else {
				end = len(text)
			}
		}
		parts = append(parts, text[start:end])
		start = end
	}
	return parts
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
