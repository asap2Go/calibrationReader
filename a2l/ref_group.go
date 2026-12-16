package a2l

import (
	"errors"

)

type refGroup struct {
	identifier    []string
	identifierSet bool
}

func parseRefGroup(tok *tokenGenerator) (refGroup, error) {
	rg := refGroup{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("refGroup could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endRefGroupToken {
			rg.identifierSet = true
			log.Debug("refGroup identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("refGroup could not be parsed", "err", err)
			break forLoop
		} else if !rg.identifierSet {
			rg.identifier = append(rg.identifier, tok.current())
		}
	}
	return rg, err
}
