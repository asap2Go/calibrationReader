package a2l

import (
	"errors"
	"fmt"
	"strconv"
)

// The errors that a program may want to tell apart. errors.Is finds them
// in what the functions of this package return, also below an ObjectError.
var (
	// ErrNotFound: an object that a call names, or one that it refers to
	// (record layout, conversion method, conversion table, axis, ...),
	// does not exist. An ObjectError whose Err is ErrNotFound itself says
	// that the object it names does not exist.
	ErrNotFound = errors.New("not found")
	// ErrReadOnly: the object is marked READ_ONLY. WriteOptions.IgnoreReadOnly
	// writes it all the same.
	ErrReadOnly = errors.New("object is READ_ONLY")
	// ErrOutOfLimits: a value is outside the limits of its object.
	// WriteOptions.IgnoreLimits writes it all the same.
	ErrOutOfLimits = errors.New("value outside the limits of the object")
	// ErrNotMonotonic: axis points do not rise or fall as their axis
	// declares. WriteOptions.IgnoreMonotony writes them all the same.
	ErrNotMonotonic = errors.New("axis points without the monotony of their axis")
)

// ObjectError is an error about one object of a module, so that a program
// can tell which object it is about without reading the text. Kind is the
// keyword of the object (CHARACTERISTIC, AXIS_PTS, BLOB, MEASUREMENT,
// INSTANCE, ...) and Name its identifier. Err says what is wrong; it may be
// an ObjectError itself, about an object the first one refers to.
//
// The text is Kind, Name and the text of Err ("CHARACTERISTIC KF: element
// 0: 300 is outside the limits [0, 256]"), and for an object that does not
// exist (Err is ErrNotFound) the quoted name ("CHARACTERISTIC "KF" not
// found"). An error about one axis of an object names the axis behind the
// object ("CHARACTERISTIC KF axis X: ...").
type ObjectError struct {
	Kind string
	Name string
	Err  error
}

func (e *ObjectError) Error() string {
	switch {
	case e.Err == nil:
		return e.Kind + " " + e.Name
	case e.Err == ErrNotFound:
		return e.Kind + " " + strconv.Quote(e.Name) + " not found"
	}
	if _, ok := e.Err.(*partError); ok {
		return e.Kind + " " + e.Name + " " + e.Err.Error()
	}
	return e.Kind + " " + e.Name + ": " + e.Err.Error()
}

// Unwrap returns Err.
func (e *ObjectError) Unwrap() error {
	return e.Err
}

// objectError returns err as an error about an object.
func objectError(kind, name string, err error) error {
	return &ObjectError{Kind: kind, Name: name, Err: err}
}

// objectErrorf returns an error about an object with the given text; %w
// wraps an error as fmt.Errorf does.
func objectErrorf(kind, name, format string, a ...interface{}) error {
	return &ObjectError{Kind: kind, Name: name, Err: fmt.Errorf(format, a...)}
}

// notFound returns the error for an object that does not exist.
func notFound(kind, name string) error {
	return &ObjectError{Kind: kind, Name: name, Err: ErrNotFound}
}

// partError is the error of a part of an object: an axis. Its text starts
// with the part, and an ObjectError writes it right behind the name of the
// object.
type partError struct {
	part string
	err  error
}

func (e *partError) Error() string { return e.part + ": " + e.err.Error() }
func (e *partError) Unwrap() error { return e.err }

// axisError returns err as an error about an axis of a CHARACTERISTIC.
func axisError(name, axis string, err error) error {
	return objectError("CHARACTERISTIC", name, &partError{part: "axis " + axis, err: err})
}

// reasonError is an error with a text of its own that is one of the errors
// above: errors.Is finds that one.
type reasonError struct {
	text string
	is   error
}

func (e *reasonError) Error() string { return e.text }
func (e *reasonError) Unwrap() error { return e.is }

// because returns an error with the given text that is the error is.
func because(is error, format string, a ...interface{}) error {
	return &reasonError{text: fmt.Sprintf(format, a...), is: is}
}
