package a2l

import (
	"errors"
	"strconv"

)

type CoeffsLinear struct {
	A    float64
	ASet bool
	B    float64
	BSet bool
}

func parseCoeffsLinear(tok *tokenGenerator) (CoeffsLinear, error) {
	cl := CoeffsLinear{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("coeffsLinear could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("coeffsLinear could not be parsed", "err", err)
			break forLoop
		} else if !cl.ASet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffsLinear a could not be parsed", "err", err)
				break forLoop
			}
			cl.A = buf
			cl.ASet = true
			log.Debug("coeffsLinear a successfully parsed")
		} else if !cl.BSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffsLinear b could not be parsed", "err", err)
				break forLoop
			}
			cl.B = buf
			cl.BSet = true
			log.Debug("coeffsLinear b successfully parsed")
			break forLoop
		}
	}
	return cl, err
}
