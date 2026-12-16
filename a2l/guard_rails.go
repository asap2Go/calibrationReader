package a2l

import (
	"errors"

)

type guardRailsKeyword struct {
	value    bool
	valueSet bool
}

func parseGuardRails(tok *tokenGenerator) (guardRailsKeyword, error) {
	gr := guardRailsKeyword{}
	var err error
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("guardRails could not be parsed: unexpected end of file", "err", err)
	} else if !gr.valueSet {
		gr.value = true
		gr.valueSet = true
		log.Debug("guardRails value successfully parsed")
	}
	return gr, err
}
