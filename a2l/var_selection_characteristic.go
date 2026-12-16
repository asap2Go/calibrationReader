package a2l

import (
	"errors"

)

type varSelectionCharacteristic struct {
	name    string
	nameSet bool
}

func parseVarSelectionCharacteristic(tok *tokenGenerator) (varSelectionCharacteristic, error) {
	vsc := varSelectionCharacteristic{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("varSelectionCharacteristic could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("varSelectionCharacteristic could not be parsed", "err", err)
	} else if !vsc.nameSet {
		vsc.name = tok.current()
		vsc.nameSet = true
		log.Debug("varSelectionCharacteristic name successfully parsed")
	}
	return vsc, err
}
