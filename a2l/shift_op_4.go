package a2l

import (
	"errors"
	"strconv"
)

// ShiftOp4 is SHIFT_OP_4 of a record layout: where the record keeps, and in which
// data type, the exponent of the step of a fixed axis 4. Neighbouring points
// lie 2 to the power of this value apart, starting at the offset (OFFSET_4).
type ShiftOp4 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseShiftOp4(tok *tokenGenerator) (ShiftOp4, error) {
	so4 := ShiftOp4{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("shiftOp4 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("shiftOp4 could not be parsed", "err", err)
			break forLoop
		} else if !so4.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("shiftOp4 position could not be parsed", "err", err)
				break forLoop
			}
			so4.Position = uint16(buf)
			so4.PositionSet = true
			log.Debug("shiftOp4 position successfully parsed")
		} else if !so4.DatatypeSet {
			so4.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("shiftOp4 datatype could not be parsed", "err", err)
				break forLoop
			}
			so4.DatatypeSet = true
			log.Debug("shiftOp4 datatype successfully parsed")
			break forLoop
		}
	}
	return so4, err
}
