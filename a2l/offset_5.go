package a2l

import (
	"errors"
	"strconv"
)

// Offset5 is OFFSET_5 of a record layout: where the record keeps, and in which
// data type, the first point of a fixed axis 5. The next points follow at
// the distance of DIST_OP_5 or at the power of two of SHIFT_OP_5.
type Offset5 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseOffset5(tok *tokenGenerator) (Offset5, error) {
	o5 := Offset5{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("offset5 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("offset5 could not be parsed", "err", err)
			break forLoop
		} else if !o5.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("offset5 position could not be parsed", "err", err)
				break forLoop
			}
			o5.Position = uint16(buf)
			o5.PositionSet = true
			log.Debug("offset5 position successfully parsed")
		} else if !o5.DatatypeSet {
			o5.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("offset5 datatype could not be parsed", "err", err)
				break forLoop
			}
			o5.DatatypeSet = true
			log.Debug("offset5 datatype successfully parsed")
			break forLoop
		}
	}
	return o5, err
}
