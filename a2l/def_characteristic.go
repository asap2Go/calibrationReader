package a2l

import (
	"errors"

)

type defCharacteristic struct {
	identifier    []string
	identifierSet bool
}

func parseDefCharacteristic(tok *tokenGenerator) (defCharacteristic, error) {
	dc := defCharacteristic{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("defCharacteristic could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endDefCharacteristicToken {
			dc.identifierSet = true
			log.Debug("defCharacteristic identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("defCharacteristic could not be parsed", "err", err)
			break forLoop
		} else if !dc.identifierSet {
			dc.identifier = append(dc.identifier, tok.current())
		}
	}
	return dc, err
}
