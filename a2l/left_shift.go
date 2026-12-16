package a2l

import (
	"errors"
	"strconv"

)

type LeftShift struct {
	bitcount    uint32
	bitcountSet bool
}

func parseLeftShift(tok *tokenGenerator) (LeftShift, error) {
	ls := LeftShift{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("leftShift could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("leftShift could not be parsed", "err", err)
	} else if !ls.bitcountSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 32)
		if err != nil {
			log.Error("leftShift bitcount could not be parsed", "err", err)
		}
		ls.bitcount = uint32(buf)
		ls.bitcountSet = true
		log.Debug("leftShift bitcount successfully parsed")
	}
	return ls, err
}
