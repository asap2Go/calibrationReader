package ihex32

import (
	"errors"
	"strings"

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
	buf  [256 + 5]byte
}

func newDecoder() *decoder {
	return &decoder{}
}

// line processes one line; malformed lines are skipped with a warning,
// checksum errors and overlapping addresses abort the parse.
func (d *decoder) line(l string) error {
	l = strings.TrimSpace(l)
	if len(l) < 11 {
		return nil
	}
	if l[0] != beginLineToken[0] || (len(l)-1)%2 != 0 {
		log.Warn().Str("line", l).Msg("skipping invalid hex record")
		return nil
	}
	n := (len(l) - 1) / 2
	if n > len(d.buf) {
		log.Warn().Str("line", l).Msg("skipping overlong hex record")
		return nil
	}
	rec := d.buf[:n]
	if !decodeHexBytes(rec, l[1:]) {
		log.Warn().Str("line", l).Msg("skipping hex record with invalid characters")
		return nil
	}
	count := int(rec[0])
	if count+5 != n {
		log.Warn().Str("line", l).Msg("skipping hex record with wrong byte count")
		return nil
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
		d.b.Add(d.base+addr, data)
	case 0x02: // extended segment address
		if count == 2 {
			d.base = (uint32(data[0])<<8 | uint32(data[1])) << 4
		}
	case 0x04: // extended linear address
		if count == 2 {
			d.base = (uint32(data[0])<<8 | uint32(data[1])) << 16
		}
	}
	return nil
}

func decodeText(text string) (*memory.Image, error) {
	d := newDecoder()
	for len(text) > 0 {
		var l string
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			l, text = text[:i], text[i+1:]
		} else {
			l, text = text, ""
		}
		if err := d.line(l); err != nil {
			return nil, err
		}
	}
	return d.b.Image()
}
