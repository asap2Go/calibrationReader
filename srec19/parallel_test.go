package srec19

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func srecord(typ byte, addr uint32, data []byte) string {
	al := map[byte]int{'0': 2, '1': 2, '2': 3, '3': 4, '5': 2, '6': 3, '7': 4, '8': 3, '9': 2}[typ]
	n := al + len(data) + 1
	sum := byte(n)
	var b strings.Builder
	fmt.Fprintf(&b, "S%c%02X", typ, n)
	for k := al - 1; k >= 0; k-- {
		x := byte(addr >> (8 * k))
		fmt.Fprintf(&b, "%02X", x)
		sum += x
	}
	for _, x := range data {
		fmt.Fprintf(&b, "%02X", x)
		sum += x
	}
	fmt.Fprintf(&b, "%02X\r\n", ^sum)
	return b.String()
}

func TestParallelDecodeMatchesSequential(t *testing.T) {
	old := parallelMinSize
	parallelMinSize = 0
	defer func() { parallelMinSize = old }()
	r := rand.New(rand.NewSource(3))
	for round := 0; round < 20; round++ {
		var b strings.Builder
		b.WriteString("S00600004844521B\r\n")
		addr := uint32(0x80000000)
		for i := 0; i < 50+r.Intn(3000); i++ {
			if r.Intn(30) == 0 {
				addr += uint32(r.Intn(1 << 16))
			}
			n := 1 + r.Intn(32)
			data := make([]byte, n)
			r.Read(data)
			b.WriteString(srecord('3', addr, data))
			addr += uint32(n)
		}
		b.WriteString("S70500000000FA\r\n")
		text := b.String()
		want, err := decodeText(text, 1, nil)
		if err != nil {
			t.Fatal(err)
		}
		for w := 2; w <= 17; w++ {
			got, err := decodeText(text, w, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Segments, want.Segments) {
				t.Fatalf("round %d workers %d differ", round, w)
			}
		}
	}
}

func TestParallelDecodeRealFiles(t *testing.T) {
	files, _ := filepath.Glob("../testing/*.s19")
	if dir := os.Getenv("REAL_HEX_DIR"); dir != "" {
		m, _ := filepath.Glob(filepath.Join(dir, "*", "*.[sS]19"))
		files = append(files, m...)
	}
	for _, f := range files {
		text, err := readFileToString(f, defaultLog.Get())
		if err != nil {
			t.Fatal(err)
		}
		want, err := decodeText(text, 1, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []int{2, 7, 24} {
			got, err := decodeText(text, w, nil)
			if err != nil || !reflect.DeepEqual(got.Segments, want.Segments) {
				t.Fatalf("%s workers %d differ (%v)", f, w, err)
			}
		}
	}
	t.Logf("%d files", len(files))
}
