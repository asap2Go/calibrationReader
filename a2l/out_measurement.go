package a2l

import (
	"errors"

)

type outMeasurement struct {
	identifier    []string
	identifierSet bool
}

func parseOutMeasurement(tok *tokenGenerator) (outMeasurement, error) {
	om := outMeasurement{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("outMeasurement could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endOutMeasurementToken {
			om.identifierSet = true
			log.Debug("outMeasurement identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("outMeasurement could not be parsed", "err", err)
			break forLoop
		} else if !om.identifierSet {
			om.identifier = append(om.identifier, tok.current())
		}
	}
	return om, err
}
