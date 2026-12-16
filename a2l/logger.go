package a2l

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/internal/logging"
)

// defaultLog is the logger of the calls that bring none with WithLogger.
// It writes nothing until SetLogger is called, so that the package stays
// silent inside other programs.
var defaultLog logging.Default

// log is the logger of the file being parsed. Like the tokens it belongs
// to the one parse that holds the lock parsing; ParseFromFile sets it.
var log = logging.Discard()

// SetLogger sets the logger of the calls that do not bring one with
// WithLogger; nil switches logging off again. It may be called at any
// time: a file that is being parsed keeps the logger it started with.
func SetLogger(l *slog.Logger) {
	defaultLog.Set(l)
}
