package srec19

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The logger of a call gets what the reader reports, the default logger
// gets it from the calls without one, and nil keeps a call silent. The
// number of goroutines does not change the result.
func TestOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skipped.s19")
	if err := os.WriteFile(path, []byte("S107100001020304DE\nthis is no record\nS9030000FC\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var given, fallback bytes.Buffer
	SetLogger(slog.New(slog.NewTextHandler(&fallback, nil)))
	defer SetLogger(nil)

	im, err := ReadFile(path, WithLogger(slog.New(slog.NewTextHandler(&given, nil))), WithParallelism(1))
	if err != nil {
		t.Fatal(err)
	}
	if len(im.Warnings) != 1 {
		t.Errorf("warnings %q", im.Warnings)
	}
	if !strings.Contains(given.String(), "not a record") || fallback.Len() != 0 {
		t.Errorf("the logger of the call got %q, the default %q", given.String(), fallback.String())
	}
	given.Reset()
	if _, err := ParseFromFile(path, WithParallelism(4)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fallback.String(), "not a record") || given.Len() != 0 {
		t.Errorf("without a logger of the call the default got %q", fallback.String())
	}
	fallback.Reset()
	if _, err := ReadFile(path, WithLogger(nil), WithParallelism(-1), Option{}); err != nil {
		t.Fatal(err)
	}
	if fallback.Len() != 0 {
		t.Errorf("WithLogger(nil) did not keep the call silent: %q", fallback.String())
	}
	if _, err := ReadFile(filepath.Join(t.TempDir(), "none.s19"), WithLogger(slog.New(slog.NewTextHandler(&given, nil)))); err == nil || !strings.Contains(given.String(), "could not read file") {
		t.Errorf("a file that is not there: %v, logged %q", err, given.String())
	}
}
