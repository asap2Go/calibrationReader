package a2l

import (
	"errors"

)

type Monotony struct {
	monotony    monotonyTypeEnum
	monotonySet bool
}

func parseMonotony(tok *tokenGenerator) (Monotony, error) {
	m := Monotony{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("monotony could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("monotony could not be parsed", "err", err)
	} else if !m.monotonySet {
		m.monotony, err = parseMonotonyTypeEnum(tok)
		if err != nil {
			log.Error("monotony monotony could not be parsed", "err", err)
		}
		m.monotonySet = true
		log.Debug("monotony monotony successfully parsed")
	}
	return m, err
}
