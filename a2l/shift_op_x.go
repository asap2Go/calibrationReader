package a2l

import (
	"errors"
	"strconv"
)

// ShiftOpX is SHIFT_OP_X of a record layout: where the record keeps, and in which
// data type, the exponent of the step of a fixed axis X. Neighbouring points
// lie 2 to the power of this value apart, starting at the offset (OFFSET_X).
type ShiftOpX struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseShiftOpX(tok *tokenGenerator) (ShiftOpX, error) {
	sox := ShiftOpX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("shiftOpx could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("shiftOpX could not be parsed", "err", err)
			break forLoop
		} else if !sox.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("shiftOpx position could not be parsed", "err", err)
				break forLoop
			}
			sox.Position = uint16(buf)
			sox.PositionSet = true
			log.Debug("shiftOpx position successfully parsed")
		} else if !sox.DatatypeSet {
			sox.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("shiftOpx datatype could not be parsed", "err", err)
				break forLoop
			}
			sox.DatatypeSet = true
			log.Debug("shiftOpx datatype successfully parsed")
			break forLoop
		}
	}
	return sox, err
}
