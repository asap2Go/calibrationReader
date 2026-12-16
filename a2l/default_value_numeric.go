package a2l

import (
	"errors"
	"strconv"

)

type DefaultValueNumeric struct {
	DisplayValue    float64
	DisplayValueSet bool
}

func parseDefaultValueNumeric(tok *tokenGenerator) (DefaultValueNumeric, error) {
	dvn := DefaultValueNumeric{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("defaultValueNumeric could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("defaultValueNumeric could not be parsed", "err", err)
	} else if !dvn.DisplayValueSet {
		var buf float64
		buf, err = strconv.ParseFloat(tok.current(), 64)
		if err != nil {
			log.Error("attribute displayValue could not be parsed", "err", err)
		}
		dvn.DisplayValue = buf
		dvn.DisplayValueSet = true
		log.Debug("defaultValueNumeric displayValue successfully parsed")
	}
	return dvn, err
}
