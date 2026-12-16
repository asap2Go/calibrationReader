package a2l

import (
	"errors"

)

type DefaultValue struct {
	DisplayString    string
	DisplayStringSet bool
}

func parseDefaultValue(tok *tokenGenerator) (DefaultValue, error) {
	dv := DefaultValue{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("defaultValue could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("defaultValue could not be parsed", "err", err)
	} else if !dv.DisplayStringSet {
		dv.DisplayString = tok.current()
		dv.DisplayStringSet = true
		log.Debug("defaultValue displayString successfully parsed")
	}
	return dv, err
}
