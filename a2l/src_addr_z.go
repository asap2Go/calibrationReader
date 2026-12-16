package a2l

import (
	"errors"
	"strconv"

)

// srcAddrZ is the description of the address of the input quantity in an adjustable object
type srcAddrZ struct {
	position    uint16
	positionSet bool
	datatype    DataTypeEnum
	datatypeSet bool
}

func parseSrcAddrZ(tok *tokenGenerator) (srcAddrZ, error) {
	saz := srcAddrZ{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("srcAddrZ could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("srcAddrZ could not be parsed", "err", err)
			break forLoop
		} else if !saz.positionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("srcAddrZ position could not be parsed", "err", err)
				break forLoop
			}
			saz.position = uint16(buf)
			saz.positionSet = true
			log.Debug("srcAddrZ position successfully parsed")
		} else if !saz.datatypeSet {
			saz.datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("srcAddrZ datatype could not be parsed", "err", err)
				break forLoop
			}
			saz.datatypeSet = true
			log.Debug("srcAddrZ datatype successfully parsed")
			break forLoop
		}
	}
	return saz, err
}
