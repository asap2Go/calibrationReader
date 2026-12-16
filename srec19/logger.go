package srec19

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/internal/logging"
)

// defaultLog is the logger of the calls that bring none with WithLogger.
// It writes nothing until SetLogger is called, so that the package stays
// silent inside other programs.
var defaultLog logging.Default

// SetLogger sets the logger of the calls that do not bring one with
// WithLogger; nil switches logging off again. It may be called at any
// time: a file that is being read keeps the logger it started with.
func SetLogger(l *slog.Logger) {
	defaultLog.Set(l)
}
