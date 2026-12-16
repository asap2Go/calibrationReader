package a2l

import (
	"errors"

)

type physUnit struct {
	unit    string
	unitSet bool
}

func parsePhysUnit(tok *tokenGenerator) (physUnit, error) {
	pu := physUnit{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("physUnit could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("physUnit could not be parsed", "err", err)
	} else if !pu.unitSet {
		pu.unit = tok.current()
		pu.unitSet = true
		log.Debug("physUnit unit successfully parsed")
	}
	return pu, err
}
