package a2l

import (
	"errors"

)

type varNaming struct {
	tag    tagEnum
	tagSet bool
}

func parseVarNaming(tok *tokenGenerator) (varNaming, error) {
	vn := varNaming{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("varNaming could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("varNaming could not be parsed", "err", err)
	} else if !vn.tagSet {
		vn.tag, err = parseTagEnum(tok)
		if err != nil {
			log.Error("varNaming tag could not be parsed", "err", err)
		}
		vn.tagSet = true
		log.Debug("varNaming tag successfully parsed")
	}
	return vn, err
}
