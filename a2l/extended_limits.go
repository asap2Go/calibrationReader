package a2l

import (
	"errors"
	"strconv"

)

type extendedLimits struct {
	lowerLimit    float64
	lowerLimitSet bool
	upperLimit    float64
	upperLimitSet bool
}

func parseExtendedLimits(tok *tokenGenerator) (extendedLimits, error) {
	el := extendedLimits{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("extendedLimits could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("extendedLimits could not be parsed", "err", err)
			break forLoop
		} else if !el.lowerLimitSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("extendedLimits lowerLimit could not be parsed", "err", err)
				break forLoop
			}
			el.lowerLimit = buf
			el.lowerLimitSet = true
			log.Debug("extendedLimits lowerLimit successfully parsed")
		} else if !el.upperLimitSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("extendedLimits upperLimit could not be parsed", "err", err)
				break forLoop
			}
			el.upperLimit = buf
			el.upperLimitSet = true
			log.Debug("extendedLimits upperLimit successfully parsed")
			break forLoop
		}
	}
	return el, err
}
