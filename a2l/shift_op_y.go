package a2l

import (
	"errors"
	"strconv"
)

// ShiftOpY is SHIFT_OP_Y of a record layout: where the record keeps, and in which
// data type, the exponent of the step of a fixed axis Y. Neighbouring points
// lie 2 to the power of this value apart, starting at the offset (OFFSET_Y).
type ShiftOpY struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseShiftOpY(tok *tokenGenerator) (ShiftOpY, error) {
	soy := ShiftOpY{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("shiftOpY could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("shiftOpY could not be parsed", "err", err)
			break forLoop
		} else if !soy.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("shiftOpY position could not be parsed", "err", err)
				break forLoop
			}
			soy.Position = uint16(buf)
			soy.PositionSet = true
			log.Debug("shiftOpY position successfully parsed")
		} else if !soy.DatatypeSet {
			soy.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("shiftOpY datatype could not be parsed", "err", err)
				break forLoop
			}
			soy.DatatypeSet = true
			log.Debug("shiftOpY datatype successfully parsed")
			break forLoop
		}
	}
	return soy, err
}
