package a2l

import (
	"errors"

)

type epk struct {
	identifier    string
	identifierSet bool
}

func parseEpk(tok *tokenGenerator) (epk, error) {
	e := epk{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("epk could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("epk could not be parsed", "err", err)
	} else if !e.identifierSet {
		e.identifier = tok.current()
		e.identifierSet = true
		log.Debug("epk identifier successfully parsed")
	}
	return e, err
}
