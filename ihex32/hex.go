package ihex32

import (
	"encoding/hex"
	"errors"
	"unsafe"

	"github.com/asap2Go/calibrationReader/v2/internal/fastio"
	"github.com/asap2Go/calibrationReader/v2/memory"
)

var (
	//validateChecksums controls whether checksum validation will be executed or skipped.
	//in case checksum validation encounters an incorrect checksum it will stop the parser and throw an error.
	validateChecksums = true
)

// parseHex parses a hex-file given as an slice of strings and return a hex struct containing the data in byte form with all the addresses attached.
func parseHex(lines []string) (*memory.Image, error) {
	d := newDecoder()
	for _, l := range lines {
		if err := d.line(l); err != nil {
			return nil, err
		}
	}
	return d.notes.Image(&d.b)
}

// readFileToString returns a string by reading a document from a given filepath.
func readFileToString(filepath string) (string, error) {
	bytesString, err := fastio.ReadFile(filepath)
	if err != nil {
		log.Error("could not read file", "path", filepath, "err", err)
		err = errors.New("could not read file")
	}
	//view the bytes as string without copying the whole file
	return bytesToString(bytesString), err
}

// bytesToString returns a string sharing the memory of b (no copy).
// b must not be modified afterwards.
func bytesToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return *(*string)(unsafe.Pointer(&b))
}

// ParseFromFile parses a hex file from a given filepath and return a hex struct containing all data as bytes with their addresses.
func ParseFromFile(filepath string) (*memory.Image, error) {
	text, err := readFileToString(filepath)
	if err != nil {
		log.Error("hex test-file could not be read", "err", err)
		return nil, err
	}
	h, err := decodeText(text)
	if err != nil {
		log.Error("failed parsing with error", "err", err)
		return h, err
	}
	return h, nil
}

// HexToByteSlice converts a string of hexadecimal digits, two for each byte,
// to the bytes. It fails for a string with an odd number of digits or with
// a character that is no hexadecimal digit. The reader itself does not use
// it; it is kept for programs that do.
func HexToByteSlice(hexVal string) ([]byte, error) {
	decoded, err := hex.DecodeString(hexVal)
	if err != nil {
		log.Error("no hexadecimal digits", "err", err, "text", hexVal)
	}
	return decoded, err
}
