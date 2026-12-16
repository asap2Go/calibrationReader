package a2l

import (
	"errors"
)

// axisPtsRef is AXIS_PTS_REF: the AXIS_PTS object that holds the points of
// a common or rescale axis.
type axisPtsRef struct {
	// axisPoints is the name of the AXIS_PTS object: for an element of an
	// instance the name built as at INSTANCE, and inside a structure type
	// THIS.<component> for a component of the same structure.
	axisPoints    string
	axisPointsSet bool
}

func parseAxisPtsRef(tok *tokenGenerator) (axisPtsRef, error) {
	apr := axisPtsRef{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("axisPtsRef could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("axisPtsRef could not be parsed", "err", err)
	} else if !apr.axisPointsSet {
		apr.axisPoints = tok.current()
		apr.axisPointsSet = true
		log.Debug("axisPtsRef axisPoints successfully parsed")
	}
	return apr, err
}
