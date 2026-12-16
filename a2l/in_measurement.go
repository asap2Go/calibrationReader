package a2l

import (
	"errors"

)

type inMeasurement struct {
	identifier    []string
	identifierSet bool
}

func parseInMeasurement(tok *tokenGenerator) (inMeasurement, error) {
	im := inMeasurement{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("inMeasurement could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endInMeasurementToken {
			im.identifierSet = true
			log.Debug("inMeasurement identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("inMeasurement could not be parsed", "err", err)
			break forLoop
		} else if !im.identifierSet {
			im.identifier = append(im.identifier, tok.current())
		}
	}
	return im, err
}
