package a2l

import (
	"errors"

)

type refMemorySegment struct {
	name    string
	nameSet bool
}

func parseRefMemorySegment(tok *tokenGenerator) (refMemorySegment, error) {
	rms := refMemorySegment{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("refMemorySegment: could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("refMemorySegment could not be parsed", "err", err)
	} else if !rms.nameSet {
		rms.name = tok.current()
		rms.nameSet = true
		log.Debug("refMemorySegment name successfully parsed")
	}
	return rms, err
}
