package calibrationReader

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/asap2Go/calibrationReader/v2/ihex32"
	"github.com/asap2Go/calibrationReader/v2/memory"
	"github.com/asap2Go/calibrationReader/v2/srec19"
)

// SaveData writes the memory image, including all changes made to it, as a
// copy of the data file it was read from. The original file is taken record
// by record: only records whose data bytes changed are rewritten (with a new
// record checksum), everything else stays byte for byte as it was, including
// record lengths, order and line endings.
//
// outPath must not be the original file. The written file is read back and
// compared with the image before SaveData returns. It returns the number of
// records that were rewritten.
//
// Checksums the ECU software keeps over its calibration data are not part of
// the description file and are not updated.
func (cd *CalibrationData) SaveData(originalPath, outPath string) (int, error) {
	if cd.Memory == nil {
		return 0, errors.New("no data file loaded")
	}
	src, err := os.ReadFile(originalPath)
	if err != nil {
		return 0, err
	}
	if oi, err := os.Stat(originalPath); err == nil {
		if ni, err := os.Stat(outPath); err == nil && os.SameFile(oi, ni) {
			return 0, fmt.Errorf("refusing to overwrite the original data file %s", originalPath)
		}
	}
	out, changed, err := patchDataFile(src, cd.Memory)
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(outPath, out, 0o644); err != nil {
		return 0, err
	}
	// read back: the file must hold exactly the image
	var check *memory.Image
	if firstRecordChar(out) == ':' {
		check, err = ihex32.ParseFromFile(outPath)
	} else {
		check, err = srec19.ParseFromFile(outPath)
	}
	if err != nil {
		return changed, fmt.Errorf("written file %s cannot be read back: %w", outPath, err)
	}
	if !sameImage(check, cd.Memory) {
		return changed, fmt.Errorf("written file %s does not match the memory image", outPath)
	}
	return changed, nil
}

func sameImage(a, b *memory.Image) bool {
	if len(a.Segments) != len(b.Segments) {
		return false
	}
	for i := range a.Segments {
		if a.Segments[i].Start != b.Segments[i].Start || !bytes.Equal(a.Segments[i].Data, b.Segments[i].Data) {
			return false
		}
	}
	return true
}

func firstRecordChar(src []byte) byte {
	for _, c := range src {
		if c == ':' || c == 'S' || c == 's' {
			return c
		}
		if c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			break
		}
	}
	return 0
}

type byteReader interface {
	ReadBytes(addr uint32, n uint32) ([]byte, error)
}

// patchDataFile returns src (Intel HEX or Motorola S-record text) with the
// data bytes of mem and the number of rewritten records.
func patchDataFile(src []byte, mem byteReader) ([]byte, int, error) {
	var patch func(rec []byte, st *patchState) (uint32, []byte, bool)
	switch firstRecordChar(src) {
	case ':':
		patch = intelHexData
	case 'S', 's':
		patch = sRecordData
	default:
		return nil, 0, errors.New("data file is neither Intel HEX nor Motorola S-record")
	}
	var out bytes.Buffer
	out.Grow(len(src))
	st := &patchState{}
	changed := 0
	for len(src) > 0 {
		line := src
		if i := bytes.IndexByte(src, '\n'); i >= 0 {
			line, src = src[:i+1], src[i+1:]
		} else {
			src = nil
		}
		body := bytes.TrimRight(line, "\r\n")
		eol := line[len(body):]
		trimmed := bytes.TrimSpace(body)
		rec, ok := decodeHexRecord(trimmed)
		if !ok {
			out.Write(line)
			continue
		}
		addr, data, isData := patch(rec, st)
		if !isData || len(data) == 0 {
			out.Write(line)
			continue
		}
		cur, err := mem.ReadBytes(addr, uint32(len(data)))
		if err != nil || bytes.Equal(cur, data) {
			out.Write(line) // unchanged, or not part of the image
			continue
		}
		copy(data, cur)
		st.fixChecksum(rec)
		lead := body[:bytes.Index(body, trimmed)]
		out.Write(lead)
		out.WriteByte(trimmed[0])
		if trimmed[0] != ':' {
			out.WriteByte(trimmed[1]) // record type digit of an S-record
		}
		out.WriteString(encodeHexLike(rec, trimmed))
		out.Write(eol)
		changed++
	}
	return out.Bytes(), changed, nil
}

type patchState struct {
	base     uint32 // Intel HEX: extended segment / linear address
	checksum func(rec []byte)
}

func (st *patchState) fixChecksum(rec []byte) { st.checksum(rec) }

// decodeHexRecord decodes the hex digits of a record: everything after ':'
// for Intel HEX, everything after "S<type>" for S-records.
func decodeHexRecord(l []byte) ([]byte, bool) {
	var digits []byte
	switch {
	case len(l) >= 11 && l[0] == ':':
		digits = l[1:]
	case len(l) >= 10 && (l[0] == 'S' || l[0] == 's') && l[1] >= '0' && l[1] <= '9':
		digits = l[2:]
	default:
		return nil, false
	}
	if len(digits)%2 != 0 {
		return nil, false
	}
	rec := make([]byte, len(digits)/2+1)
	rec[0] = l[1] // S-record type; unused for Intel HEX
	for i := 0; i < len(digits); i += 2 {
		hi, ok1 := hexVal(digits[i])
		lo, ok2 := hexVal(digits[i+1])
		if !ok1 || !ok2 {
			return nil, false
		}
		rec[1+i/2] = hi<<4 | lo
	}
	return rec, true
}

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	}
	return 0, false
}

// encodeHexLike writes the record bytes (without the leading type slot) in
// the letter case of the original line.
func encodeHexLike(rec []byte, original []byte) string {
	digits := "0123456789ABCDEF"
	if bytes.ContainsAny(original[1:], "abcdef") {
		digits = "0123456789abcdef"
	}
	var b strings.Builder
	for _, x := range rec[1:] {
		b.WriteByte(digits[x>>4])
		b.WriteByte(digits[x&15])
	}
	return b.String()
}

// intelHexData handles one Intel HEX record: LL AAAA TT data CC.
func intelHexData(rec []byte, st *patchState) (uint32, []byte, bool) {
	r := rec[1:]
	count := int(r[0])
	if count+5 != len(r) {
		return 0, nil, false
	}
	data := r[4 : 4+count]
	switch r[3] {
	case 0x00:
		st.checksum = func(rec []byte) {
			r := rec[1:]
			var sum byte
			for _, b := range r[:len(r)-1] {
				sum += b
			}
			r[len(r)-1] = -sum
		}
		return st.base + (uint32(r[1])<<8 | uint32(r[2])), data, true
	case 0x02:
		if count == 2 {
			st.base = (uint32(data[0])<<8 | uint32(data[1])) << 4
		}
	case 0x04:
		if count == 2 {
			st.base = (uint32(data[0])<<8 | uint32(data[1])) << 16
		}
	}
	return 0, nil, false
}

// sRecordData handles one S-record: count, address (2/3/4 bytes for
// S1/S2/S3), data, checksum.
func sRecordData(rec []byte, st *patchState) (uint32, []byte, bool) {
	var alen int
	switch rec[0] {
	case '1':
		alen = 2
	case '2':
		alen = 3
	case '3':
		alen = 4
	default:
		return 0, nil, false
	}
	r := rec[1:]
	count := int(r[0])
	if count+1 != len(r) || count < alen+1 {
		return 0, nil, false
	}
	var addr uint32
	for _, b := range r[1 : 1+alen] {
		addr = addr<<8 | uint32(b)
	}
	st.checksum = func(rec []byte) {
		r := rec[1:]
		var sum byte
		for _, b := range r[:len(r)-1] {
			sum += b
		}
		r[len(r)-1] = ^sum
	}
	return addr, r[1+alen : len(r)-1], true
}
