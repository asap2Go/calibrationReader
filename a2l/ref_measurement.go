package a2l

import (
	"errors"

)

type refMeasurement struct {
	identifier    []string
	identifierSet bool
}

func parseRefMeasurement(tok *tokenGenerator) (refMeasurement, error) {
	rm := refMeasurement{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("refMeasurement could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endRefMeasurementToken {
			rm.identifierSet = true
			log.Debug("refMeasurement identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("refMeasurement could not be parsed", "err", err)
			break forLoop
		} else if !rm.identifierSet {
			rm.identifier = append(rm.identifier, tok.current())
		}
	}
	return rm, err
}
