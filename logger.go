package calibrationReader

import (
	"io"
	"log/slog"
	"os"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/cdfx"
	"github.com/asap2Go/calibrationReader/v2/ihex32"
	"github.com/asap2Go/calibrationReader/v2/internal/logging"
	"github.com/asap2Go/calibrationReader/v2/srec19"
)

// defaultLog is the logger of the calls that bring none with WithLogger.
// It discards everything until SetLogger or LogToFile is called.
var defaultLog logging.Default

// SetLogger sets the logger of this package and of the reader packages
// (a2l, ihex32, srec19, cdfx) for the calls that do not bring one with
// WithLogger. By default nothing is logged: the library never writes to
// stderr or to a file on its own and leaves the default logger of log/slog
// alone.
//
// The level is that of the handler of the logger passed in. Errors of the
// parsers are logged at error level and returned as well, what a parser put
// right or left out at warn level, and everything else at debug level: the
// A2L parser reports every parsed keyword there, which is a lot of output
// for real files. For normal use:
//
//	h := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})
//	calibrationReader.SetLogger(slog.New(h))
//
// The parsers log from several goroutines. The handlers of log/slog are made
// for that, whatever they write to.
//
// It may be called at any time, also while files are being read in other
// goroutines: a file that is being read keeps the logger it started with.
// nil switches logging off again.
func SetLogger(l *slog.Logger) {
	defaultLog.Set(l)
	a2l.SetLogger(l)
	ihex32.SetLogger(l)
	srec19.SetLogger(l)
	cdfx.SetLogger(l)
}

// LogToFile logs warnings and errors to the given file (created or
// truncated) and to stderr, as lines of key=value pairs with the time and
// the place in the source. It returns the file so that it can be closed when
// logging is no longer needed.
func LogToFile(path string) (*os.File, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	options := &slog.HandlerOptions{Level: slog.LevelWarn, AddSource: true}
	SetLogger(slog.New(slog.NewTextHandler(io.MultiWriter(file, os.Stderr), options)))
	return file, nil
}
