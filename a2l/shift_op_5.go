package a2l

import (
	"errors"
	"strconv"
)

// ShiftOp5 is SHIFT_OP_5 of a record layout: where the record keeps, and in which
// data type, the exponent of the step of a fixed axis 5. Neighbouring points
// lie 2 to the power of this value apart, starting at the offset (OFFSET_5).
type ShiftOp5 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseShiftOp5(tok *tokenGenerator) (ShiftOp5, error) {
	so5 := ShiftOp5{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("shiftOp5 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("shiftOp5 could not be parsed", "err", err)
			break forLoop
		} else if !so5.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("shiftOp5 position could not be parsed", "err", err)
				break forLoop
			}
			so5.Position = uint16(buf)
			so5.PositionSet = true
			log.Debug("shiftOp5 position successfully parsed")
		} else if !so5.DatatypeSet {
			so5.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("shiftOp5 datatype could not be parsed", "err", err)
				break forLoop
			}
			so5.DatatypeSet = true
			log.Debug("shiftOp5 datatype successfully parsed")
			break forLoop
		}
	}
	return so5, err
}
