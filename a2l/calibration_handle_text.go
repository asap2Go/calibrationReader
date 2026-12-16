package a2l

import (
	"errors"

)

type calibrationHandleText struct {
	text    string
	textSet bool
}

func parseCalibrationHandleText(tok *tokenGenerator) (calibrationHandleText, error) {
	cht := calibrationHandleText{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("calibrationHandleText could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("calibrationHandleText could not be parsed", "err", err)
	} else if !cht.textSet {
		cht.text = tok.current()
		cht.textSet = true
		log.Debug("calibrationHandleText text successfully parsed")
	}
	return cht, err
}
