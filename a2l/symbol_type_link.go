package a2l

import (
	"errors"

)

type symbolTypeLink struct {
	symbolName string
}

func parseSymbolTypeLink(tok *tokenGenerator) (symbolTypeLink, error) {
	var err error
	stl := symbolTypeLink{}
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("symbolLink could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("symbolTypeLink could not be parsed", "err", err)
	} else {
		stl.symbolName = tok.current()
		log.Debug("symbolTypeLink symbolName successfully parsed")
	}
	return stl, err
}
