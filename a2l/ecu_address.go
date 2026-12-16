package a2l

import (
	"errors"

)

type ecuAddress struct {
	address    string
	addressSet bool
}

func parseEcuAddress(tok *tokenGenerator) (ecuAddress, error) {
	ea := ecuAddress{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("ecuAddress could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("ecuAddress could not be parsed", "err", err)
	} else if !ea.addressSet {
		ea.address = tok.current()
		ea.addressSet = true
		log.Debug("ecuAddress address successfully parsed")
	}
	return ea, err
}
