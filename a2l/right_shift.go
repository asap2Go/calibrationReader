package a2l

import (
	"errors"
	"strconv"

)

type RightShift struct {
	bitcount    uint32
	bitcountSet bool
}

func parseRightShift(tok *tokenGenerator) (RightShift, error) {
	rs := RightShift{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("rightShift could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("rightShift could not be parsed", "err", err)
	} else if !rs.bitcountSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 32)
		if err != nil {
			log.Error("rightShift bitcount could not be parsed", "err", err)
		}
		rs.bitcount = uint32(buf)
		rs.bitcountSet = true
		log.Debug("rightShift bitcount successfully parsed")
	}
	return rs, err
}
