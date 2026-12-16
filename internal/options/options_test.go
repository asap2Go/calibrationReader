package options

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/internal/logging"
)

// A logger given to a call wins over the default, also when it is nil;
// without one the default is used.
func TestLog(t *testing.T) {
	var def logging.Default
	fallback := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	def.Set(fallback)
	var s Settings
	if s.Log(&def) != fallback {
		t.Error("without a logger of its own the call does not use the default")
	}
	given := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	s.SetLogger(given)
	if s.Log(&def) != given {
		t.Error("the logger of the call is not used")
	}
	s.SetLogger(nil)
	if s.Log(&def) != logging.Discard() {
		t.Error("nil given to the call does not switch logging off")
	}
}

// A negative number of goroutines means the default, as 0 does.
func TestSetParallelism(t *testing.T) {
	var s Settings
	s.SetParallelism(3)
	if s.Parallelism != 3 {
		t.Errorf("parallelism %d", s.Parallelism)
	}
	s.SetParallelism(-1)
	if s.Parallelism != 0 {
		t.Errorf("parallelism %d after a negative value", s.Parallelism)
	}
}
