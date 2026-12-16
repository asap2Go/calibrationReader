package a2l

import (
	"errors"

)

type subFunction struct {
	identifier    []string
	identifierSet bool
}

func parseSubFunction(tok *tokenGenerator) (subFunction, error) {
	sf := subFunction{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("subFunction could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endSubFunctionToken {
			sf.identifierSet = true
			log.Debug("subFunction identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("subFunction could not be parsed", "err", err)
			break forLoop
		} else if !sf.identifierSet {
			sf.identifier = append(sf.identifier, tok.current())
		}
	}
	return sf, err
}
