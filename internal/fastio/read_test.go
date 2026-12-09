package fastio

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestReadFileMatchesOS(t *testing.T) {
	old := parallelMinSize
	parallelMinSize = 0
	defer func() { parallelMinSize = old }()
	dir := t.TempDir()
	r := rand.New(rand.NewSource(1))
	for _, n := range []int{0, 1, partSize - 1, partSize, 3*partSize + 7, 9*partSize + 123} {
		data := make([]byte, n)
		r.Read(data)
		p := filepath.Join(dir, "f")
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := ReadFile(p)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("size %d: err %v, equal %v", n, err, bytes.Equal(got, data))
		}
	}
	if _, err := ReadFile(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing file not reported")
	}
}
