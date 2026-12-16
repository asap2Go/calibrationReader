package a2l

import (
	"errors"

)

type virtual struct {
	measuringChannel    []string
	measuringChannelSet bool
}

func parseVirtual(tok *tokenGenerator) (virtual, error) {
	v := virtual{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("virtual could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endVirtualToken {
			v.measuringChannelSet = true
			log.Debug("virtual measuringChannel successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("virtual could not be parsed", "err", err)
			break forLoop
		} else if !v.measuringChannelSet {
			v.measuringChannel = append(v.measuringChannel, tok.current())
		}
	}
	return v, err
}
