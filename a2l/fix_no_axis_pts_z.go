package a2l

import (
	"errors"
	"strconv"

)

type FixNoAxisPtsZ struct {
	NumberOfAxisPoints    uint16
	NumberOfAxisPointsSet bool
}

func parseFixNoAxisPtsZ(tok *tokenGenerator) (FixNoAxisPtsZ, error) {
	fnapz := FixNoAxisPtsZ{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("fixNoAxisPtsz could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("fixNoAxisPtsZ could not be parsed", "err", err)
	} else if !fnapz.NumberOfAxisPointsSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("fixNoAxisPtsz numberOfAxisPoints could not be parsed", "err", err)
		}
		fnapz.NumberOfAxisPoints = uint16(buf)
		fnapz.NumberOfAxisPointsSet = true
		log.Debug("fixNoAxisPtsz numberOfAxisPoints successfully parsed")
	}
	return fnapz, err
}
