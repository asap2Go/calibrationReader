package a2l

import (
	"errors"
	"strconv"
)

// offsetY is OFFSET_Y of a record layout: where the record keeps, and in which
// data type, the first point of a fixed axis Y. The next points follow at
// the distance of DIST_OP_Y or at the power of two of SHIFT_OP_Y.
type offsetY struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseOffsetY(tok *tokenGenerator) (offsetY, error) {
	oy := offsetY{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("offsety could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("offsetY could not be parsed", "err", err)
			break forLoop
		} else if !oy.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("offsety position could not be parsed", "err", err)
				break forLoop
			}
			oy.Position = uint16(buf)
			oy.PositionSet = true
			log.Debug("offsety position successfully parsed")
		} else if !oy.DatatypeSet {
			oy.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("offsety datatype could not be parsed", "err", err)
				break forLoop
			}
			oy.DatatypeSet = true
			log.Debug("offsety datatype successfully parsed")
			break forLoop
		}
	}
	return oy, err
}
