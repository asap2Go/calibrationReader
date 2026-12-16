package a2l

import (
	"errors"

)

type curveAxisRef struct {
	curveAxis    string
	curveAxisSet bool
}

func parseCurveAxisRef(tok *tokenGenerator) (curveAxisRef, error) {
	car := curveAxisRef{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("curveAxisRef could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("curveAxisRef could not be parsed", "err", err)
	} else if !car.curveAxisSet {
		car.curveAxis = tok.current()
		car.curveAxisSet = true
		log.Debug("curveAxisRef curveAxis successfully parsed")
	}
	return car, err
}
