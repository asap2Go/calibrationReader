package a2l

import (
	"errors"

)

type errorMask struct {
	mask    string
	maskSet bool
}

func parseErrorMask(tok *tokenGenerator) (errorMask, error) {
	em := errorMask{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("errorMask could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("errorMask could not be parsed", "err", err)
	} else if !em.maskSet {
		em.mask = tok.current()
		em.maskSet = true
		log.Debug("errorMask mask successfully parsed")
	}
	return em, err
}
