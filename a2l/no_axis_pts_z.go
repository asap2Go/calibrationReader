package a2l

import (
	"errors"
	"strconv"

)

type NoAxisPtsZ struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseNoAxisPtsZ(tok *tokenGenerator) (NoAxisPtsZ, error) {
	napz := NoAxisPtsZ{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("noAxisPtsz could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("noAxisPtsZ could not be parsed", "err", err)
			break forLoop
		} else if !napz.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("noAxisPtsz position could not be parsed", "err", err)
				break forLoop
			}
			napz.Position = uint16(buf)
			napz.PositionSet = true
			log.Debug("noAxisPtsz position successfully parsed")
		} else if !napz.DatatypeSet {
			napz.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("noAxisPtsz datatype could not be parsed", "err", err)
				break forLoop
			}
			napz.DatatypeSet = true
			log.Debug("noAxisPtsz datatype successfully parsed")
			break forLoop
		}
	}
	return napz, err
}
