package cdfx

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/internal/logging"
	"github.com/asap2Go/calibrationReader/v2/internal/options"
)

// defaultLog is the logger of the calls that bring none with WithLogger.
// It writes nothing until SetLogger is called, so that the package stays
// silent inside other programs.
var defaultLog logging.Default

// SetLogger sets the logger of the calls that do not bring one with
// WithLogger; nil switches logging off again. It may be called at any
// time.
func SetLogger(l *slog.Logger) {
	defaultLog.Set(l)
}

// Option changes how ReadFile and Parse read a file. Without options they
// log to the logger set with SetLogger.
type Option struct {
	apply func(*options.Settings)
}

// WithLogger has the call log to l instead of the logger set with
// SetLogger: a file that cannot be read at error level, instances of which
// only the first variant is read at warn level, and the number of
// instances at debug level. nil logs nothing.
func WithLogger(l *slog.Logger) Option {
	return Option{func(s *options.Settings) { s.SetLogger(l) }}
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
