package a2l

import (
	"errors"

)

type FunctionList struct {
	name    []string
	nameSet bool
}

func parseFunctionList(tok *tokenGenerator) (FunctionList, error) {
	fl := FunctionList{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("functionList could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endFunctionListToken {
			fl.nameSet = true
			log.Debug("functionList name successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("functionList could not be parsed", "err", err)
			break forLoop
		} else if !fl.nameSet {
			fl.name = append(fl.name, tok.current())
		}
	}
	return fl, err
}
