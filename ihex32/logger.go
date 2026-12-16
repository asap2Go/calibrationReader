package ihex32

import (
	"log/slog"

	"github.com/asap2Go/calibrationReader/v2/internal/logging"
)

// log is the logger of this package. It discards everything until SetLogger
// is called, so that the package stays silent inside other programs.
var log = logging.Discard()

// SetLogger sets the logger of this package; nil switches logging off again.
// Call it before parsing; it must not be called while a parser is running.
func SetLogger(l *slog.Logger) {
	log = logging.Or(l)
}
