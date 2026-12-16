package ihex32

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/internal/options"
)

// Option changes how ReadFile reads a file. Without options it logs to the
// logger set with SetLogger and uses one goroutine per processor for a
// large file.
type Option struct {
	apply func(*options.Settings)
}

// WithLogger has the call log to l instead of the logger set with
// SetLogger: lines that are no valid records at warn level, errors at error
// level. nil logs nothing.
func WithLogger(l *slog.Logger) Option {
	return Option{func(s *options.Settings) { s.SetLogger(l) }}
}

// WithParallelism sets the number of goroutines that share the decoding of
// a large file; 1 decodes it in one piece. n <= 0 keeps the default, one
// per processor (GOMAXPROCS).
func WithParallelism(n int) Option {
	return Option{func(s *options.Settings) { s.SetParallelism(n) }}
}

// settingsOf collects what the options set.
func settingsOf(opts []Option) options.Settings {
	var s options.Settings
	for _, o := range opts {
		if o.apply != nil {
			o.apply(&s)
		}
	}
	return s
}
