package a2l

import (
	"errors"
	"strconv"

)

type MaxRefresh struct {
	scalingUnit    uint16
	scalingUnitSet bool
	rate           uint32
	rateSet        bool
}

func parseMaxRefresh(tok *tokenGenerator) (MaxRefresh, error) {
	mr := MaxRefresh{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("maxRefresh could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("maxRefresh could not be parsed", "err", err)
			break forLoop
		} else if !mr.scalingUnitSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("maxRefresh scalingUnit could not be parsed", "err", err)
				break forLoop
			}
			mr.scalingUnit = uint16(buf)
			mr.scalingUnitSet = true
			log.Debug("maxRefresh scalingUnit successfully parsed")
		} else if !mr.rateSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 32)
			if err != nil {
				log.Error("maxRefresh rate could not be parsed", "err", err)
				break forLoop
			}
			mr.rate = uint32(buf)
			mr.rateSet = true
			log.Debug("maxRefresh rate successfully parsed")
			break forLoop
		}
	}
	return mr, err
}
