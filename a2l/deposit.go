package a2l

import (
	"errors"

)

type deposit struct {
	mode    modeEnum
	modeSet bool
}

func parseDeposit(tok *tokenGenerator) (deposit, error) {
	d := deposit{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("deposit could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("deposit could not be parsed", "err", err)
	} else if !d.modeSet {
		d.mode, err = parseModeEnum(tok)
		if err != nil {
			log.Error("deposit could not be parsed", "err", err)
		}
		d.modeSet = true
		log.Debug("deposit mode successfully parsed")
	}
	return d, err
}
