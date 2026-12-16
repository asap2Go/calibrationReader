package calibrationReader

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/ihex32"
	"github.com/asap2Go/calibrationReader/v2/internal/options"
	"github.com/asap2Go/calibrationReader/v2/srec19"
)

// Option changes how ReadCalibration, ReadDescription and ReadDataFile
// read their files. Without options they log to the logger set with
// SetLogger and use the number of goroutines the reader packages choose.
type Option struct {
	apply func(*options.Settings)
}

// WithLogger has the call log to l instead of the logger set with
// SetLogger, for the description file and for the data file. nil logs
// nothing.
func WithLogger(l *slog.Logger) Option {
	return Option{func(s *options.Settings) { s.SetLogger(l) }}
}

// WithParallelism sets the number of goroutines that share the reading of
// each file: the tokenizer and module parser of the description file, the
// decoding of the data file. n <= 0 keeps the defaults of the reader
// packages (see a2l.SetParallelism).
func WithParallelism(n int) Option {
	return Option{func(s *options.Settings) { s.SetParallelism(n) }}
}

// settings are the options of one call, with what they mean for the
// reader packages.
type settings struct {
	options.Settings
}

func settingsOf(opts []Option) settings {
	var s settings
	for _, o := range opts {
		if o.apply != nil {
			o.apply(&s.Settings)
		}
	}
	return s
}

// log returns the logger of the call.
func (s settings) log() *slog.Logger {
	return s.Log(&defaultLog)
}

func (s settings) a2l() []a2l.Option {
	var o []a2l.Option
	if s.LoggerSet {
		o = append(o, a2l.WithLogger(s.Logger))
	}
	if s.Parallelism > 0 {
		o = append(o, a2l.WithParallelism(s.Parallelism))
	}
	return o
}

func (s settings) ihex32() []ihex32.Option {
	var o []ihex32.Option
	if s.LoggerSet {
		o = append(o, ihex32.WithLogger(s.Logger))
	}
	if s.Parallelism > 0 {
		o = append(o, ihex32.WithParallelism(s.Parallelism))
	}
	return o
}

func (s settings) srec19() []srec19.Option {
	var o []srec19.Option
	if s.LoggerSet {
		o = append(o, srec19.WithLogger(s.Logger))
	}
	if s.Parallelism > 0 {
		o = append(o, srec19.WithParallelism(s.Parallelism))
	}
	return o
}
