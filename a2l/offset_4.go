package a2l

import (
	"errors"
	"strconv"
)

// Offset4 is OFFSET_4 of a record layout: where the record keeps, and in which
// data type, the first point of a fixed axis 4. The next points follow at
// the distance of DIST_OP_4 or at the power of two of SHIFT_OP_4.
type Offset4 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseOffset4(tok *tokenGenerator) (Offset4, error) {
	o4 := Offset4{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("offset4 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("offset4 could not be parsed", "err", err)
			break forLoop
		} else if !o4.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("offset4 position could not be parsed", "err", err)
				break forLoop
			}
			o4.Position = uint16(buf)
			o4.PositionSet = true
			log.Debug("offset4 position successfully parsed")
		} else if !o4.DatatypeSet {
			o4.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("offset4 datatype could not be parsed", "err", err)
				break forLoop
			}
			o4.DatatypeSet = true
			log.Debug("offset4 datatype successfully parsed")
			break forLoop
		}
	}
	return o4, err
}
