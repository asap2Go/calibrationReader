package a2l

import (
	"errors"

)

type refUnit struct {
	unit    string
	unitSet bool
}

func parseRefUnit(tok *tokenGenerator) (refUnit, error) {
	ru := refUnit{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("refUnit could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("refUnit could not be parsed", "err", err)
	} else if !ru.unitSet {
		ru.unit = tok.current()
		ru.unitSet = true
		log.Debug("refUnit unit successfully parsed")
	}
	return ru, err
}
