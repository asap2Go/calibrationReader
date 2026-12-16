package a2l

import (
	"errors"
	"strconv"
)

// ShiftOpZ is SHIFT_OP_Z of a record layout: where the record keeps, and in which
// data type, the exponent of the step of a fixed axis Z. Neighbouring points
// lie 2 to the power of this value apart, starting at the offset (OFFSET_Z).
type ShiftOpZ struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseShiftOpZ(tok *tokenGenerator) (ShiftOpZ, error) {
	soz := ShiftOpZ{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("shiftOpz could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("shiftOpZ could not be parsed", "err", err)
			break forLoop
		} else if !soz.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("shiftOpz position could not be parsed", "err", err)
				break forLoop
			}
			soz.Position = uint16(buf)
			soz.PositionSet = true
			log.Debug("shiftOpz position successfully parsed")
		} else if !soz.DatatypeSet {
			soz.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("shiftOpz datatype could not be parsed", "err", err)
				break forLoop
			}
			soz.DatatypeSet = true
			log.Debug("shiftOpz datatype successfully parsed")
			break forLoop
		}
	}
	return soz, err
}
