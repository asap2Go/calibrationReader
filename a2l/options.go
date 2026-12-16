package a2l

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/internal/options"
)

// Option changes how ReadFile and ParseFromFile read a file. Without
// options they log to the logger set with SetLogger and use the number of
// goroutines set with SetParallelism.
type Option struct {
	apply func(*options.Settings)
}

// WithLogger has the call log to l instead of the logger set with
// SetLogger. Errors are logged at error level, what the parser put right at
// warn level, and every keyword it parsed at debug level. nil logs
// nothing.
func WithLogger(l *slog.Logger) Option {
	return Option{func(s *options.Settings) { s.SetLogger(l) }}
}

// WithParallelism sets the number of goroutines that share the tokenizing
// and the parsing of the module, for example to use less memory. n <= 0
// keeps the default of SetParallelism.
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
