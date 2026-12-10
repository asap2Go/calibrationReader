package srec19

import "github.com/rs/zerolog"

// log is the logger of this package. It discards everything until SetLogger
// is called, so that the package stays silent inside other programs.
var log = zerolog.Nop()

// SetLogger sets the logger of this package. Call it before parsing; it must
// not be called while a parser is running.
func SetLogger(l zerolog.Logger) {
	log = l
}
