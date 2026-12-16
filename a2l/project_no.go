package a2l

import (
	"errors"

)

type projectNo struct {
	projectNumber    string
	projectNumberSet bool
}

func parseProjectNo(tok *tokenGenerator) (projectNo, error) {
	pn := projectNo{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("projectNo could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("projectNo could not be parsed", "err", err)
	} else if !pn.projectNumberSet {
		pn.projectNumber = tok.current()
		pn.projectNumberSet = true
		log.Debug("projectNo projectNumber successfully parsed")
	}
	return pn, err
}
