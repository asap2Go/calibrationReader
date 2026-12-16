package a2l

import (
	"errors"

)

type varMeasurement struct {
	name    string
	nameSet bool
}

func parseVarMeasurement(tok *tokenGenerator) (varMeasurement, error) {
	vm := varMeasurement{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("varMeasurement could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("varMeasurement could not be parsed", "err", err)
	} else if !vm.nameSet {
		vm.name = tok.current()
		vm.nameSet = true
		log.Debug("varMeasurement name successfully parsed")
	}
	return vm, err
}
