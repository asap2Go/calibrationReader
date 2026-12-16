package a2l

import (
	"errors"
	"strconv"

)

type FixNoAxisPtsY struct {
	NumberOfAxisPoints    uint16
	NumberOfAxisPointsSet bool
}

func parseFixNoAxisPtsY(tok *tokenGenerator) (FixNoAxisPtsY, error) {
	fnapy := FixNoAxisPtsY{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("fixNoAxisPtsy could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("fixNoAxisPtsY could not be parsed", "err", err)
	} else if !fnapy.NumberOfAxisPointsSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("fixNoAxisPtsy numberOfAxisPoints could not be parsed", "err", err)
		}
		fnapy.NumberOfAxisPoints = uint16(buf)
		fnapy.NumberOfAxisPointsSet = true
		log.Debug("fixNoAxisPtsy numberOfAxisPoints successfully parsed")
	}
	return fnapy, err
}
