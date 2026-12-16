package a2l

import (
	"errors"
	"strconv"

)

type NoAxisPtsX struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseNoAxisPtsX(tok *tokenGenerator) (NoAxisPtsX, error) {
	napx := NoAxisPtsX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("noAxisPtsx could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("noAxisPtsX could not be parsed", "err", err)
			break forLoop
		} else if !napx.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("noAxisPtsx position could not be parsed", "err", err)
				break forLoop
			}
			napx.Position = uint16(buf)
			napx.PositionSet = true
			log.Debug("noAxisPtsx position successfully parsed")
		} else if !napx.DatatypeSet {
			napx.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("noAxisPtsx datatype could not be parsed", "err", err)
				break forLoop
			}
			napx.DatatypeSet = true
			log.Debug("noAxisPtsx datatype successfully parsed")
			break forLoop
		}
	}
	return napx, err
}
