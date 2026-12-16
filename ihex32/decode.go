package ihex32

import (
	"errors"
	"log/slog"
	"strings"
	"sync"

	"github.com/asap2Go/calibrationReader/v2/internal/logging"
	"github.com/asap2Go/calibrationReader/v2/memory"
)

// nibble maps an ASCII hex digit to its value; 0xFF marks invalid characters.
var nibble = func() (t [256]byte) {
	for i := range t {
		t[i] = 0xFF
	}
	for c := '0'; c <= '9'; c++ {
		t[c] = byte(c - '0')
	}
	for c := 'a'; c <= 'f'; c++ {
		t[c] = byte(c-'a') + 10
		t[c-'a'+'A'] = byte(c-'a') + 10
	}
	return
}()

// decodeHexBytes decodes an even-length hex string into dst (len(src)/2 bytes).
func decodeHexBytes(dst []byte, src string) bool {
	for i := 0; i < len(dst); i++ {
		hi, lo := nibble[src[2*i]], nibble[src[2*i+1]]
		if hi|lo == 0xFF || hi > 15 || lo > 15 {
			return false
		}
		dst[i] = hi<<4 | lo
	}
	return true
}

// decoder turns Intel HEX records into the address → byte map in a single pass.
type decoder struct {
	b    memory.Builder
	base uint32 // upper address from record type 02 / 04
	// baseKnown is false for a chunk of a parallel decode until its first
	// address record: the base is then defined by the preceding chunks, so
	// the data goes to head with base 0 and is shifted afterwards
	baseKnown bool
	baseSet   bool // an address record was seen
	head      memory.Builder
	notes     memory.Notes // the lines that were skipped
	buf       [256 + 5]byte
	log       *slog.Logger // where skipped lines are reported
}

func newDecoder(log *slog.Logger) *decoder {
	return &decoder{baseKnown: true, log: logging.Or(log)}
}

// endOfFile is the character some tools write behind the last line of a
// text file (Ctrl-Z, the end of file of DOS); the ASAM demo ends with it.
const endOfFile = "\x1a"

// line processes one line; malformed lines are skipped and noted as a
// warning of the image, checksum errors and overlapping addresses abort
// the parse.
func (d *decoder) line(l string) error {
	d.notes.Line()
	l = strings.TrimSpace(l)
	if len(l) == 0 || l == endOfFile {
		return nil
	}
	if l[0] != beginLineToken[0] {
		return d.skip(l, "not a record")
	}
	if len(l) < 11 {
		return d.skip(l, "too short for a record")
	}
	if (len(l)-1)%2 != 0 {
		return d.skip(l, "its digits do not come in pairs")
	}
	n := (len(l) - 1) / 2
	if n > len(d.buf) {
		return d.skip(l, "too long for a record")
	}
	rec := d.buf[:n]
	if !decodeHexBytes(rec, l[1:]) {
		return d.skip(l, "characters that are no hexadecimal digits")
	}
	count := int(rec[0])
	if count+5 != n {
		return d.skip(l, "its byte count does not fit its length")
	}
	if validateChecksums {
		var sum byte
		for _, b := range rec {
			sum += b
		}
		if sum != 0 {
			return errors.New("invalid checksums detected")
		}
	}
	addr := uint32(rec[1])<<8 | uint32(rec[2])
	data := rec[4 : 4+count]
	switch rec[3] {
	case 0x00: // data
		if d.baseKnown {
			d.b.Add(d.base+addr, data)
		} else {
			d.head.Add(addr, data)
		}
	case 0x02: // extended segment address
		if count == 2 {
			d.base = (uint32(data[0])<<8 | uint32(data[1])) << 4
			d.baseKnown, d.baseSet = true, true
		}
	case 0x04: // extended linear address
		if count == 2 {
			d.base = (uint32(data[0])<<8 | uint32(data[1])) << 16
			d.baseKnown, d.baseSet = true, true
		}
	}
	return nil
}

// skip leaves a line out and notes why.
func (d *decoder) skip(l string, reason string) error {
	d.notes.Skip(reason)
	d.log.Warn("skipping line of the hex file: "+reason, "line", l)
	return nil
}

// lines processes all lines of text.
func (d *decoder) lines(text string) error {
	for len(text) > 0 {
		var l string
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			l, text = text[:i], text[i+1:]
		} else {
			l, text = text, ""
		}
		if err := d.line(l); err != nil {
			return err
		}
	}
	return nil
}

// parallelMinSize is the text size from which decodeText uses several goroutines.
var parallelMinSize = 1 << 20

// dataHint estimates the number of data bytes in n bytes of record text.
func dataHint(n int) int {
	return n / 2
}

// decodeText decodes text, split into line aligned chunks for at most
// workers goroutines when it is large, and reports skipped lines to log.
// Each chunk is decoded on its own; the address base a chunk starts
// with is the last base of the chunks before it, so data a chunk reads before
// its first address record is shifted once all chunks are done. The result
// is identical to a sequential decode.
func decodeText(text string, workers int, log *slog.Logger) (*memory.Image, error) {
	if workers < 2 || len(text) < parallelMinSize {
		d := newDecoder(log)
		d.b.SetHint(dataHint(len(text)))
		if err := d.lines(text); err != nil {
			return nil, err
		}
		return d.notes.Image(&d.b)
	}
	chunks := memory.SplitLines(text, workers)
	ds := make([]*decoder, len(chunks))
	errs := make([]error, len(chunks))
	var wg sync.WaitGroup
	for i := range chunks {
		d := newDecoder(log)
		d.baseKnown = i == 0
		d.b.SetHint(dataHint(len(chunks[i])))
		ds[i] = d
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = ds[i].lines(chunks[i])
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	var all memory.Builder
	var notes memory.Notes
	var base uint32
	for _, d := range ds {
		d.head.Shift(base)
		all.Append(&d.head)
		all.Append(&d.b)
		notes.Append(&d.notes)
		if d.baseSet {
			base = d.base
		}
	}
	return notes.Image(&all)
}
