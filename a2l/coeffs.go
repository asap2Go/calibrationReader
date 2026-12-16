package a2l

import (
	"errors"
	"strconv"

)

type Coeffs struct {
	A    float64
	ASet bool
	B    float64
	BSet bool
	C    float64
	CSet bool
	D    float64
	DSet bool
	E    float64
	ESet bool
	F    float64
	FSet bool
}

func parseCoeffs(tok *tokenGenerator) (Coeffs, error) {
	co := Coeffs{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("coeffs could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("coeffs could not be parsed", "err", err)
			break forLoop
		} else if !co.ASet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffs a could not be parsed", "err", err)
				break forLoop
			}
			co.A = buf
			co.ASet = true
			log.Debug("coeffs a successfully parsed")
		} else if !co.BSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffs b could not be parsed", "err", err)
				break forLoop
			}
			co.B = buf
			co.BSet = true
			log.Debug("coeffs b successfully parsed")
		} else if !co.CSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffs c could not be parsed", "err", err)
				break forLoop
			}
			co.C = buf
			co.CSet = true
			log.Debug("coeffs c successfully parsed")
		} else if !co.DSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffs d could not be parsed", "err", err)
				break forLoop
			}
			co.D = buf
			co.DSet = true
			log.Debug("coeffs d successfully parsed")
		} else if !co.ESet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffs e could not be parsed", "err", err)
				break forLoop
			}
			co.E = buf
			co.ESet = true
			log.Debug("coeffs e successfully parsed")
		} else if !co.FSet {
			var buf float64
			buf, err = strconv.ParseFloat(tok.current(), 64)
			if err != nil {
				log.Error("coeffs f could not be parsed", "err", err)
				break forLoop
			}
			co.F = buf
			co.FSet = true
			log.Debug("coeffs f successfully parsed")
			break forLoop
		}
	}
	return co, err
}
