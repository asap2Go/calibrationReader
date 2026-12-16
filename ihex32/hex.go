package ihex32

import (
	"encoding/hex"
	"fmt"
	"log/slog"
	"runtime"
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
	d := newDecoder(nil)
	for _, l := range lines {
		if err := d.line(l); err != nil {
			return nil, err
		}
	}
	return d.notes.Image(&d.b)
}

// readFileToString returns a string by reading a document from a given filepath.
func readFileToString(filepath string, log *slog.Logger) (string, error) {
	bytesString, err := fastio.ReadFile(filepath)
	if err != nil {
		log.Error("could not read file", "path", filepath, "err", err)
		err = fmt.Errorf("could not read file: %w", err)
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

// ReadFile reads an Intel HEX file and returns its data as a memory image.
// Lines that are no valid records are skipped and listed in the Warnings of
// the image; a wrong checksum and data for the same address twice are
// errors.
func ReadFile(path string, opts ...Option) (*memory.Image, error) {
	s := settingsOf(opts)
	log := s.Log(&defaultLog)
	text, err := readFileToString(path, log)
	if err != nil {
		return nil, err
	}
	workers := s.Parallelism
	if workers == 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	h, err := decodeText(text, workers, log)
	if err != nil {
		log.Error("failed parsing with error", "err", err)
		return nil, err
	}
	return h, nil
}

// ParseFromFile does what ReadFile does; it is the name the function has
// in version 1.
func ParseFromFile(filepath string, opts ...Option) (*memory.Image, error) {
	return ReadFile(filepath, opts...)
}

// HexToByteSlice converts a string of hexadecimal digits, two for each byte,
// to the bytes. It fails for a string with an odd number of digits or with
// a character that is no hexadecimal digit. The reader itself does not use
// it; it is kept for programs that do.
func HexToByteSlice(hexVal string) ([]byte, error) {
	decoded, err := hex.DecodeString(hexVal)
	if err != nil {
		defaultLog.Get().Error("no hexadecimal digits", "err", err, "text", hexVal)
	}
	return decoded, err
}
