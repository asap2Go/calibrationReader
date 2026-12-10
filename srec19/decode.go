package srec19

import (
	"errors"
	"runtime"
	"strings"
	"sync"

	"github.com/asap2Go/calibrationReader/memory"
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

func decodeHexBytes(dst []byte, src string) bool {
	for i := 0; i < len(dst); i++ {
		hi, lo := nibble[src[2*i]], nibble[src[2*i+1]]
		if hi > 15 || lo > 15 {
			return false
		}
		dst[i] = hi<<4 | lo
	}
	return true
}

// decoder turns Motorola S-records into the address → byte map in a single pass.
type decoder struct {
	b     memory.Builder
	notes memory.Notes // the lines that were skipped
	buf   [256]byte
}

func newDecoder() *decoder {
	return &decoder{}
}

// addressLength returns the number of address bytes of an S-record type.
func addressLength(t byte) int {
	switch t {
	case '0', '1', '5', '9':
		return 2
	case '2', '6', '8':
		return 3
	case '3', '7':
		return 4
	}
	return 0
}

// endOfFile is the character some tools write behind the last line of a
// text file (Ctrl-Z, the end of file of DOS); the ASAM demo ends with it.
const endOfFile = "\x1a"

// line processes one S-record. S1/S2/S3 carry data; S0, S5/S6 and S7-S9 are
// checked but carry no data. Malformed lines are skipped and noted as a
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
	if len(l) < 4 {
		return d.skip(l, "too short for a record")
	}
	if len(l)%2 != 0 {
		return d.skip(l, "its digits do not come in pairs")
	}
	al := addressLength(l[1])
	n := (len(l) - 2) / 2 // count + address + data + checksum
	if al == 0 {
		return d.skip(l, "unknown type of record")
	}
	if n > len(d.buf) {
		return d.skip(l, "too long for a record")
	}
	if n < al+2 {
		return d.skip(l, "too short for a record")
	}
	rec := d.buf[:n]
	if !decodeHexBytes(rec, l[2:]) {
		return d.skip(l, "characters that are no hexadecimal digits")
	}
	if int(rec[0]) != n-1 {
		return d.skip(l, "its byte count does not fit its length")
	}
	if validateChecksums {
		var sum byte
		for _, b := range rec {
			sum += b
		}
		if sum != 0xFF {
			return errors.New("invalid checksums detected")
		}
	}
	if l[1] < '1' || l[1] > '3' {
		return nil
	}
	var addr uint32
	for _, b := range rec[1 : 1+al] {
		addr = addr<<8 | uint32(b)
	}
	d.b.Add(addr, rec[1+al:n-1])
	return nil
}

// skip leaves a line out and notes why.
func (d *decoder) skip(l string, reason string) error {
	d.notes.Skip(reason)
	log.Warn().Str("line", l).Msg("skipping line of the S19 file: " + reason)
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

func decodeText(text string) (*memory.Image, error) {
	return decodeTextWorkers(text, runtime.GOMAXPROCS(0))
}

// decodeTextWorkers decodes text, split into line aligned chunks for large
// inputs. S-records carry absolute addresses, so the chunks are independent.
func decodeTextWorkers(text string, workers int) (*memory.Image, error) {
	if workers < 2 || len(text) < parallelMinSize {
		d := newDecoder()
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
		ds[i] = newDecoder()
		ds[i].b.SetHint(dataHint(len(chunks[i])))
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
	for _, d := range ds {
		all.Append(&d.b)
		notes.Append(&d.notes)
	}
	return notes.Image(&all)
}
