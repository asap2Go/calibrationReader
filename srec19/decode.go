package srec19

import (
	"errors"
	"fmt"
	"strings"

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
	h   map[uint32]byte
	buf [256]byte
}

func newDecoder(estimatedBytes int) *decoder {
	return &decoder{h: make(map[uint32]byte, estimatedBytes)}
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
	for i, b := range rec[1+al : n-1] {
		a := addr + uint32(i)
		if old, exists := d.h[a]; exists {
			return errors.New("colliding address values at address " + fmt.Sprint(a) + " value1 " + fmt.Sprint(old) + " and value2 " + fmt.Sprint(b))
		}
		d.h[a] = b
	}
	return nil
}

func decodeText(text string) (map[uint32]byte, error) {
	d := newDecoder(len(text) / 3)
	for len(text) > 0 {
		var l string
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			l, text = text[:i], text[i+1:]
		} else {
			l, text = text, ""
		}
		if err := d.line(l); err != nil {
			return d.h, err
		}
	}
	return d.h, nil
}
