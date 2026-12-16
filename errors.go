package calibrationReader

import "errors"

// The errors of this package that a program may want to tell apart;
// errors.Is finds them in what the functions return. The errors about the
// objects of the description file are those of package a2l: a2l.ObjectError,
// a2l.ErrNotFound, a2l.ErrReadOnly, a2l.ErrOutOfLimits and
// a2l.ErrNotMonotonic.
var (
	// ErrNoDataFile: values are asked for, or saved, but no data file is
	// loaded (CalibrationData.Memory is nil).
	ErrNoDataFile = errors.New("no data file loaded")
	// ErrUnsupportedFile: a data file is neither Intel HEX nor Motorola S19,
	// by the extension of its name (ReadDataFile) or by its content
	// (SaveData).
	ErrUnsupportedFile = errors.New("unsupported hex file type")
)

// reasonError is an error with a text of its own that is one of the errors
// above: errors.Is finds that one.
type reasonError struct {
	text string
	is   error
}

func (e *reasonError) Error() string { return e.text }
func (e *reasonError) Unwrap() error { return e.is }
