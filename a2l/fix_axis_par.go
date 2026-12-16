package a2l

import (
	"errors"
	"strconv"

)

type fixAxisPar struct {
	offset       int16
	offsetSet    bool
	shift        int16
	shiftSet     bool
	numberapo    uint16
	numberapoSet bool
}

func parseFixAxisPar(tok *tokenGenerator) (fixAxisPar, error) {
	fap := fixAxisPar{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("fixAxisPar could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("fixAxisPar could not be parsed", "err", err)
			break forLoop
		} else if !fap.offsetSet {
			var buf int64
			buf, err = strconv.ParseInt(tok.current(), 10, 16)
			if err != nil {
				log.Error("fixAxisPar offset could not be parsed", "err", err)
				break forLoop
			}
			fap.offset = int16(buf)
			fap.offsetSet = true
			log.Debug("fixAxisPar offset successfully parsed")
		} else if !fap.shiftSet {
			var buf int64
			buf, err = strconv.ParseInt(tok.current(), 10, 16)
			if err != nil {
				log.Error("fixAxisPar shift could not be parsed", "err", err)
				break forLoop
			}
			fap.shift = int16(buf)
			fap.shiftSet = true
			log.Debug("fixAxisPar shift successfully parsed")
		} else if !fap.numberapoSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("fixAxisPar numberapo could not be parsed", "err", err)
				break forLoop
			}
			fap.numberapo = uint16(buf)
			fap.numberapoSet = true
			log.Debug("fixAxisPar numberapo successfully parsed")
			break forLoop
		}
	}
	return fap, err
}
