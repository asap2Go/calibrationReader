package logging

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
)

// The logger that writes nothing is enabled for no level, also behind
// attributes and groups, and nil stands for it.
func TestDiscard(t *testing.T) {
	for name, l := range map[string]*slog.Logger{"Discard": Discard(), "Or(nil)": Or(nil), "with attributes": Discard().With("a", 1), "in a group": Discard().WithGroup("g")} {
		for _, level := range []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError, slog.LevelError + 4} {
			if l.Enabled(context.Background(), level) {
				t.Errorf("%s is enabled for %v", name, level)
			}
		}
		l.Error("nothing", "err", "none")
	}
	if err := Discard().Handler().Handle(context.Background(), slog.Record{}); err != nil {
		t.Errorf("a record given to the handler all the same: %v", err)
	}
	var out bytes.Buffer
	given := slog.New(slog.NewTextHandler(&out, nil))
	if Or(given) != given {
		t.Error("a logger that is given is not the one that is used")
	}
}
