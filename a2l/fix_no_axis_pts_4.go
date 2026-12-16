package a2l

import (
	"errors"
	"strconv"

)

type FixNoAxisPts4 struct {
	NumberOfAxisPoints    uint16
	NumberOfAxisPointsSet bool
}

func parseFixNoAxisPts4(tok *tokenGenerator) (FixNoAxisPts4, error) {
	fnap := FixNoAxisPts4{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("fixNoAxisPts4 could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("fixNoAxisPts4 could not be parsed", "err", err)
	} else if !fnap.NumberOfAxisPointsSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("fixNoAxisPts4 numberOfAxisPoints could not be parsed", "err", err)
		}
		fnap.NumberOfAxisPoints = uint16(buf)
		fnap.NumberOfAxisPointsSet = true
		log.Debug("fixNoAxisPts4 numberOfAxisPoints successfully parsed")
	}
	return fnap, err
}
