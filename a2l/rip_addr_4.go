package a2l

import (
	"errors"
	"strconv"
)

// RipAddr4 is RIP_ADDR_4 of a record layout: where the record keeps, and in
// which data type, the intermediate result of the last interpolation of
// the ECU along axis 4. The value says how far the current input lies
// between its two neighbouring axis points. The ECU writes it; it is no
// value to calibrate.
type RipAddr4 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseRipAddr4(tok *tokenGenerator) (RipAddr4, error) {
	ra4 := RipAddr4{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("ripAddr4 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("ripAddr4 could not be parsed", "err", err)
			break forLoop
		} else if !ra4.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("ripAddr4 position could not be parsed", "err", err)
				break forLoop
			}
			ra4.Position = uint16(buf)
			ra4.PositionSet = true
			log.Debug("ripAddr4 position successfully parsed")
		} else if !ra4.DatatypeSet {
			ra4.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("ripAddr4 datatype could not be parsed", "err", err)
				break forLoop
			}
			ra4.DatatypeSet = true
			log.Debug("ripAddr4 datatype successfully parsed")
			break forLoop
		}
	}
	return ra4, err
}
