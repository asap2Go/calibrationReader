package a2l

import (
	"errors"
	"strconv"
)

// OffsetX is OFFSET_X of a record layout: where the record keeps, and in which
// data type, the first point of a fixed axis X. The next points follow at
// the distance of DIST_OP_X or at the power of two of SHIFT_OP_X.
type OffsetX struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseOffsetX(tok *tokenGenerator) (OffsetX, error) {
	ox := OffsetX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("offsetx could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("offsetX could not be parsed", "err", err)
			break forLoop
		} else if !ox.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("offsetx position could not be parsed", "err", err)
				break forLoop
			}
			ox.Position = uint16(buf)
			ox.PositionSet = true
			log.Debug("offsetx position successfully parsed")
		} else if !ox.DatatypeSet {
			ox.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("offsetx datatype could not be parsed", "err", err)
				break forLoop
			}
			ox.DatatypeSet = true
			log.Debug("offsetx datatype successfully parsed")
			break forLoop
		}
	}
	return ox, err
}
