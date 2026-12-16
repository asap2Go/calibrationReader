package a2l

import (
	"errors"

)

type locMeasurement struct {
	identifier    []string
	identifierSet bool
}

func parseLocMeasurement(tok *tokenGenerator) (locMeasurement, error) {
	lm := locMeasurement{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("locMeasurement could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endLocMeasurementToken {
			lm.identifierSet = true
			log.Debug("locMeasurement identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("locMeasurement could not be parsed", "err", err)
			break forLoop
		} else if !lm.identifierSet {
			lm.identifier = append(lm.identifier, tok.current())
		}
	}
	return lm, err
}
