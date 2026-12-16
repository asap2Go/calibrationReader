package a2l

import (
	"errors"

)

type ecu struct {
	controlUnit    string
	controlUnitSet bool
}

func parseEcu(tok *tokenGenerator) (ecu, error) {
	e := ecu{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("ecu could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("ecu could not be parsed", "err", err)
	} else if !e.controlUnitSet {
		e.controlUnit = tok.current()
		e.controlUnitSet = true
		log.Debug("ecu controlUnit successfully parsed")
	}
	return e, err
}
