package a2l

import (
	"errors"
	"strconv"

)

type MaxGrad struct {
	maxGradient    float64
	maxGradientSet bool
}

func parseMaxGrad(tok *tokenGenerator) (MaxGrad, error) {
	mg := MaxGrad{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("maxGrad could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("maxGrad could not be parsed", "err", err)
	} else if !mg.maxGradientSet {
		var buf float64
		buf, err = strconv.ParseFloat(tok.current(), 64)
		if err != nil {
			log.Error("maxGrad maxGradient could not be parsed", "err", err)
		}
		mg.maxGradient = buf
		mg.maxGradientSet = true
		log.Debug("maxGrad maxGradient successfully parsed")
	}
	return mg, err
}
