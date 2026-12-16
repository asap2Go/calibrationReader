// Package options holds what the options of the readers of this module
// set. Every package has an Option type of its own, so that its
// documentation shows the options it takes; they all fill in Settings.
package options

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/internal/logging"
)

// Settings are the options of one call of a reader.
type Settings struct {
	// Logger is the logger of the call; LoggerSet says that one was given,
	// as nil is a valid choice that logs nothing.
	Logger    *slog.Logger
	LoggerSet bool
	// Parallelism is the number of goroutines that share the work; 0
	// leaves it to the default of the package.
	Parallelism int
}

// SetLogger notes the logger of the call.
func (s *Settings) SetLogger(l *slog.Logger) {
	s.Logger, s.LoggerSet = l, true
}

// SetParallelism notes the number of goroutines; n <= 0 keeps the default.
func (s *Settings) SetParallelism(n int) {
	if n < 0 {
		n = 0
	}
	s.Parallelism = n
}

// Log returns the logger of the call: the one given, or the default of the
// package.
func (s Settings) Log(def *logging.Default) *slog.Logger {
	if s.LoggerSet {
		return logging.Or(s.Logger)
	}
	return def.Get()
}
