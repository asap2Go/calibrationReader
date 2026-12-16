package a2l

import (
	"errors"
	"strconv"

)

type NoAxisPtsY struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseNoAxisPtsY(tok *tokenGenerator) (NoAxisPtsY, error) {
	napy := NoAxisPtsY{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("noAxisPtsy could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("noAxisPtsY could not be parsed", "err", err)
			break forLoop
		} else if !napy.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("noAxisPtsy position could not be parsed", "err", err)
				break forLoop
			}
			napy.Position = uint16(buf)
			napy.PositionSet = true
			log.Debug("noAxisPtsy position successfully parsed")
		} else if !napy.DatatypeSet {
			napy.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("noAxisPtsy datatype could not be parsed", "err", err)
				break forLoop
			}
			napy.DatatypeSet = true
			log.Debug("noAxisPtsy datatype successfully parsed")
			break forLoop
		}
	}
	return napy, err
}
