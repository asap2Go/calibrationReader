package a2l

import (
	"errors"
	"strconv"

)

type StepSize struct {
	stepSize    float64
	stepSizeSet bool
}

func parseStepSize(tok *tokenGenerator) (StepSize, error) {
	ss := StepSize{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("stepSize could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("stepSize could not be parsed", "err", err)
	} else if !ss.stepSizeSet {
		var buf float64
		buf, err = strconv.ParseFloat(tok.current(), 64)
		if err != nil {
			log.Error("stepSize stepSize could not be parsed", "err", err)
		}
		ss.stepSize = buf
		ss.stepSizeSet = true
		log.Debug("stepSize stepSize successfully parsed")
	}
	return ss, err
}
