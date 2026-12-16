package a2l

import (
	"errors"
	"strconv"

)

type FixNoAxisPts5 struct {
	NumberOfAxisPoints    uint16
	NumberOfAxisPointsSet bool
}

func parseFixNoAxisPts5(tok *tokenGenerator) (FixNoAxisPts5, error) {
	fnap := FixNoAxisPts5{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("fixNoAxisPts5 could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("fixNoAxisPts5 could not be parsed", "err", err)
	} else if !fnap.NumberOfAxisPointsSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("fixNoAxisPts5 numberOfAxisPoints could not be parsed", "err", err)
		}
		fnap.NumberOfAxisPoints = uint16(buf)
		fnap.NumberOfAxisPointsSet = true
		log.Debug("fixNoAxisPts5 numberOfAxisPoints successfully parsed")
	}
	return fnap, err
}
