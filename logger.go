package calibrationReader

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/asap2Go/calibrationReader/a2l"
	"github.com/asap2Go/calibrationReader/ihex32"
	"github.com/asap2Go/calibrationReader/srec19"
	"github.com/rs/zerolog"
)

// log is the logger of this package. It discards everything until SetLogger
// or LogToFile is called.
var log = zerolog.Nop()

// SetLogger sets the logger of this package and of the parser packages
// (a2l, ihex32, srec19). By default nothing is logged: the library never
// writes to stderr or to a file on its own and leaves zerolog's global
// logger and level alone.
//
// The level is that of the logger passed in. The A2L parser reports every
// parsed keyword at info level, which is a lot of output for real files;
// zerolog.WarnLevel is the level meant for normal use:
//
//	calibrationReader.SetLogger(zerolog.New(os.Stderr).Level(zerolog.WarnLevel).With().Timestamp().Logger())
//
// The parsers log from several goroutines. The writer of the logger must
// therefore be safe for concurrent use: os.Stderr and files are, anything
// else (a bytes.Buffer, for example) has to be wrapped in zerolog.SyncWriter.
//
// Call it before ReadCalibration, not while files are being parsed.
// zerolog.Nop() switches logging off again.
func SetLogger(l zerolog.Logger) {
	log = l
	a2l.SetLogger(l)
	ihex32.SetLogger(l)
	srec19.SetLogger(l)
}

// LogToFile logs warnings and errors to the given file (created or
// truncated) and to stderr, in the console format of zerolog. It returns the
// file so that it can be closed when logging is no longer needed.
func LogToFile(path string) (*os.File, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	level := func(i interface{}) string {
		return strings.ToUpper(fmt.Sprintf("| %s |", i))
	}
	fileWriter := zerolog.ConsoleWriter{Out: file, NoColor: true, TimeFormat: time.StampMicro, FormatLevel: level}
	consoleWriter := zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.StampMicro, FormatLevel: level}
	SetLogger(zerolog.New(zerolog.MultiLevelWriter(fileWriter, consoleWriter)).Level(zerolog.WarnLevel).With().Timestamp().Caller().Logger())
	return file, nil
}
