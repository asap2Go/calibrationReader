package a2l

import (
	"errors"
	"strconv"

)

type Number struct {
	number    uint16
	numberSet bool
}

func parseNumber(tok *tokenGenerator) (Number, error) {
	n := Number{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("number could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("number could not be parsed", "err", err)
	} else if !n.numberSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("number number could not be parsed", "err", err)
		}
		n.number = uint16(buf)
		n.numberSet = true
		log.Debug("number number successfully parsed")
	}
	return n, err
}
