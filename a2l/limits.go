package a2l

import (
	"errors"
	"strconv"

)

type limits struct {
	lowerLimit    float64
	lowerLimitSet bool
	upperLimit    float64
	upperLimitSet bool
}

func parseLimits(tok *tokenGenerator) (limits, error) {
	l := limits{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("limits could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("limits could not be parsed", "err", err)
			break forLoop
		} else if !l.lowerLimitSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("limits lowerLimit could not be parsed", "err", err)
				break forLoop
			}
			l.lowerLimit = buf
			l.lowerLimitSet = true
			log.Debug("limits lowerLimit successfully parsed")
		} else if !l.upperLimitSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("limits upperLimit could not be parsed", "err", err)
				break forLoop
			}
			l.upperLimit = buf
			l.upperLimitSet = true
			log.Debug("limits upperLimit successfully parsed")
			break forLoop
		}
	}
	return l, err
}
