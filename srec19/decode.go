package srec19

import (
	"errors"
	"runtime"
	"strings"
	"sync"

	"github.com/asap2Go/calibrationReader/memory"
	"github.com/rs/zerolog/log"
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
	b   memory.Builder
	buf [256]byte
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

// line processes one S-record. S1/S2/S3 carry data; S0, S5/S6 and S7-S9 are
// checked but carry no data. Malformed lines are skipped with a warning,
// checksum errors and overlapping addresses abort the parse.
func (d *decoder) line(l string) error {
	l = strings.TrimSpace(l)
	if len(l) == 0 {
		return nil
	}
	if len(l) < 4 || l[0] != beginLineToken[0] || len(l)%2 != 0 {
		log.Warn().Str("line", l).Msg("skipping invalid S-record")
		return nil
	}
	al := addressLength(l[1])
	n := (len(l) - 2) / 2 // count + address + data + checksum
	if al == 0 || n > len(d.buf) || n < al+2 {
		log.Warn().Str("line", l).Msg("skipping invalid S-record")
		return nil
	}
	rec := d.buf[:n]
	if !decodeHexBytes(rec, l[2:]) {
		log.Warn().Str("line", l).Msg("skipping S-record with invalid characters")
		return nil
	}
	if int(rec[0]) != n-1 {
		log.Warn().Str("line", l).Msg("skipping S-record with wrong byte count")
		return nil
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
		return d.b.Image()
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
	for _, d := range ds {
		all.Append(&d.b)
	}
	return all.Image()
}
