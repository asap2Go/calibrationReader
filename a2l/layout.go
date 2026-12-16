package a2l

import (
	"errors"

)

type layout struct {
	indexMode    indexModeEnum
	indexModeSet bool
}

func parseLayout(tok *tokenGenerator) (layout, error) {
	l := layout{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("layout could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("layout could not be parsed", "err", err)
	} else if !l.indexModeSet {
		l.indexMode, err = parseIndexModeEnum(tok)
		if err != nil {
			log.Error("layout indexMode could not be parsed", "err", err)
		}
		l.indexModeSet = true
		log.Debug("layout indexMode successfully parsed")
	}
	return l, err
}
