package a2l

import (
	"errors"
	"strconv"

)

type FixNoAxisPtsX struct {
	NumberOfAxisPoints    uint16
	NumberOfAxisPointsSet bool
}

func parseFixNoAxisPtsX(tok *tokenGenerator) (FixNoAxisPtsX, error) {
	fnapx := FixNoAxisPtsX{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("fixNoAxisPtsx could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("fixNoAxisPtsX could not be parsed", "err", err)
	} else if !fnapx.NumberOfAxisPointsSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("fixNoAxisPtsx numberOfAxisPoints could not be parsed", "err", err)
		}
		fnapx.NumberOfAxisPoints = uint16(buf)
		fnapx.NumberOfAxisPointsSet = true
		log.Debug("fixNoAxisPtsx numberOfAxisPoints successfully parsed")
	}
	return fnapx, err
}
