package a2l

import (
	"errors"
	"strconv"

)

// srcAddrY is the description of the address of the input quantity in an adjustable object
type srcAddrY struct {
	position    uint16
	positionSet bool
	datatype    DataTypeEnum
	datatypeSet bool
}

func parseSrcAddrY(tok *tokenGenerator) (srcAddrY, error) {
	say := srcAddrY{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("srcAddrY could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("srcAddrY could not be parsed", "err", err)
			break forLoop
		} else if !say.positionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("srcAddrY position could not be parsed", "err", err)
				break forLoop
			}
			say.position = uint16(buf)
			say.positionSet = true
			log.Debug("srcAddrY position successfully parsed")
		} else if !say.datatypeSet {
			say.datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("srcAddrY datatype could not be parsed", "err", err)
				break forLoop
			}
			say.datatypeSet = true
			log.Debug("srcAddrY datatype successfully parsed")
			break forLoop
		}
	}
	return say, err
}
