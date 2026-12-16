package a2l

import (
	"errors"

)

type cpuType struct {
	cpu    string
	cpuSet bool
}

func parseCpuType(tok *tokenGenerator) (cpuType, error) {
	ct := cpuType{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("cpuType could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("cpuType could not be parsed", "err", err)
	} else if !ct.cpuSet {
		ct.cpu = tok.current()
		ct.cpuSet = true
		log.Debug("cpuType cpu successfully parsed")
	}
	return ct, err
}
