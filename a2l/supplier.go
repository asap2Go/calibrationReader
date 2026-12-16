package a2l

import (
	"errors"

)

type supplier struct {
	manufacturer    string
	manufacturerSet bool
}

func parseSupplier(tok *tokenGenerator) (supplier, error) {
	s := supplier{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("supplier could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("supplier could not be parsed", "err", err)
	} else if !s.manufacturerSet {
		s.manufacturer = tok.current()
		s.manufacturerSet = true
		log.Debug("supplier manufacturer successfully parsed")
	}
	return s, err
}
