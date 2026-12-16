package a2l

import (
	"errors"

)

type varSeparator struct {
	separator    string
	separatorSet bool
}

func parseVarSeparator(tok *tokenGenerator) (varSeparator, error) {
	vs := varSeparator{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("varSeparator could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("varSeparator could not be parsed", "err", err)
	} else if !vs.separatorSet {
		vs.separator = tok.current()
		vs.separatorSet = true
		log.Debug("varSeparator separator successfully parsed")
	}
	return vs, err
}
