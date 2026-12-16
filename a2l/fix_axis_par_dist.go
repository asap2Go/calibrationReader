package a2l

import (
	"errors"
	"strconv"

)

type fixAxisParDist struct {
	offset       int16
	offsetSet    bool
	distance     int16
	distanceSet  bool
	numberapo    uint16
	numberapoSet bool
}

func parseFixAxisParDist(tok *tokenGenerator) (fixAxisParDist, error) {
	fapd := fixAxisParDist{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("fixAxisParDist could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("fixAxisParDist could not be parsed", "err", err)
			break forLoop
		} else if !fapd.offsetSet {
			var buf int64
			buf, err = strconv.ParseInt(tok.current(), 10, 16)
			if err != nil {
				log.Error("fixAxisParDist offset could not be parsed", "err", err)
				break forLoop
			}
			fapd.offset = int16(buf)
			fapd.offsetSet = true
			log.Debug("fixAxisParDist offset successfully parsed")
		} else if !fapd.distanceSet {
			var buf int64
			buf, err = strconv.ParseInt(tok.current(), 10, 16)
			if err != nil {
				log.Error("fixAxisParDist distance could not be parsed", "err", err)
				break forLoop
			}
			fapd.distance = int16(buf)
			fapd.distanceSet = true
			log.Debug("fixAxisParDist distance successfully parsed")
		} else if !fapd.numberapoSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("fixAxisParDist numberapo could not be parsed", "err", err)
				break forLoop
			}
			fapd.numberapo = uint16(buf)
			fapd.numberapoSet = true
			log.Debug("fixAxisParDist numberapo successfully parsed")
			break forLoop
		}
	}
	return fapd, err
}
