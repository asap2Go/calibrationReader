package a2l

import (
	"errors"

)

type subGroup struct {
	identifier    []string
	identifierSet bool
}

func parseSubGroup(tok *tokenGenerator) (subGroup, error) {
	sg := subGroup{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("subGroup could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endSubGroupToken {
			sg.identifierSet = true
			log.Debug("subGroup identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("subGroup could not be parsed", "err", err)
			break forLoop
		} else if !sg.identifierSet {
			sg.identifier = append(sg.identifier, tok.current())
		}
	}
	return sg, err
}
