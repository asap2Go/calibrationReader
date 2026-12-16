package ihex32

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func record(addr uint16, typ byte, data []byte) string {
	sum := byte(len(data)) + byte(addr>>8) + byte(addr) + typ
	var b strings.Builder
	fmt.Fprintf(&b, ":%02X%04X%02X", len(data), addr, typ)
	for _, x := range data {
		fmt.Fprintf(&b, "%02X", x)
		sum += x
	}
	fmt.Fprintf(&b, "%02X\r\n", byte(-sum))
	return b.String()
}

// randomHex writes data records with address records (02 and 04) at
// irregular places, including long stretches without any address record.
func randomHex(r *rand.Rand, lines int) string {
	var b strings.Builder
	used := map[uint32]bool{}
	var base uint32
	addr := uint16(0)
	for i := 0; i < lines; i++ {
		switch r.Intn(40) {
		case 0:
			seg := uint16(r.Intn(0x800)) << 4
			base = uint32(seg) << 4
			b.WriteString(record(0, 2, []byte{byte(seg >> 8), byte(seg)}))
		case 1, 2:
			hi := uint16(r.Intn(0x100))
			base = uint32(hi) << 16
			b.WriteString(record(0, 4, []byte{byte(hi >> 8), byte(hi)}))
		case 3:
			addr = uint16(r.Intn(0x10000)) &^ 0xF
		case 4:
			b.WriteString("\r\n") // empty line
		}
		n := 1 + r.Intn(32)
		if int(addr)+n > 0x10000 {
			addr = 0
		}
		data := make([]byte, n)
		r.Read(data)
		ok := true
		for k := 0; k < n; k++ {
			if used[base+uint32(addr)+uint32(k)] {
				ok = false
			}
		}
		if ok {
			for k := 0; k < n; k++ {
				used[base+uint32(addr)+uint32(k)] = true
			}
			b.WriteString(record(addr, 0, data))
		}
		addr += uint16(n)
	}
	b.WriteString(":00000001FF\r\n")
	return b.String()
}

func TestParallelDecodeMatchesSequential(t *testing.T) {
	old := parallelMinSize
	parallelMinSize = 0
	defer func() { parallelMinSize = old }()
	r := rand.New(rand.NewSource(1))
	for round := 0; round < 20; round++ {
		text := randomHex(r, 50+r.Intn(3000))
		want, err := decodeText(text, 1, nil)
		if err != nil {
			t.Fatal(err)
		}
		for w := 2; w <= 17; w++ {
			got, err := decodeText(text, w, nil)
			if err != nil {
				t.Fatalf("round %d workers %d: %v", round, w, err)
			}
			if !reflect.DeepEqual(got.Segments, want.Segments) {
				t.Fatalf("round %d workers %d: %d segments, want %d", round, w, len(got.Segments), len(want.Segments))
			}
		}
	}
}

func TestParallelDecodeErrors(t *testing.T) {
	old := parallelMinSize
	parallelMinSize = 0
	defer func() { parallelMinSize = old }()
	r := rand.New(rand.NewSource(2))
	text := randomHex(r, 2000)
	lines := strings.SplitAfter(text, "\n")
	// corrupt the checksum of a late data record
	for i := len(lines) - 10; i > 0; i-- {
		if strings.HasPrefix(lines[i], ":") && lines[i][7:9] == "00" {
			l := strings.TrimRight(lines[i], "\r\n")
			lines[i] = l[:len(l)-2] + "00\r\n"
			if l[len(l)-2:] == "00" {
				lines[i] = l[:len(l)-2] + "01\r\n"
			}
			break
		}
	}
	bad := strings.Join(lines, "")
	for w := 1; w <= 9; w++ {
		if _, err := decodeText(bad, w, nil); err == nil {
			t.Fatalf("workers %d: bad checksum not detected", w)
		}
	}
	// overlap across chunks
	dup := text[:len(text)-len(":00000001FF\r\n")] + text
	for w := 1; w <= 9; w++ {
		if _, err := decodeText(dup, w, nil); err == nil {
			t.Fatalf("workers %d: overlap not detected", w)
		}
	}
}

// Real files from the repository's test data, if present.
func TestParallelDecodeRealFiles(t *testing.T) {
	files, _ := filepath.Glob("../testing/*.hex")
	more, _ := filepath.Glob("../testing/*.HEX")
	files = append(files, more...)
	if dir := os.Getenv("REAL_HEX_DIR"); dir != "" {
		m, _ := filepath.Glob(filepath.Join(dir, "*", "*.[hH][eE][xX]"))
		if len(m) > 40 && os.Getenv("REAL_HEX_ALL") == "" {
			m = m[:40]
		}
		files = append(files, m...)
	}
	for _, f := range files {
		text, err := readFileToString(f, defaultLog.Get())
		if err != nil {
			t.Fatal(err)
		}
		want, err1 := decodeText(text, 1, nil)
		for _, w := range []int{2, 7, 24} {
			got, err2 := decodeText(text, w, nil)
			if (err1 == nil) != (err2 == nil) {
				t.Fatalf("%s workers %d: error %v vs %v", f, w, err2, err1)
			}
			if err1 == nil && !reflect.DeepEqual(got.Segments, want.Segments) {
				t.Fatalf("%s workers %d: segments differ", f, w)
			}
		}
	}
	t.Logf("%d files", len(files))
}
