package a2l

import (
	"errors"
	"strconv"
)

// RipAddr5 is RIP_ADDR_5 of a record layout: where the record keeps, and in
// which data type, the intermediate result of the last interpolation of
// the ECU along axis 5. The value says how far the current input lies
// between its two neighbouring axis points. The ECU writes it; it is no
// value to calibrate.
type RipAddr5 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseRipAddr5(tok *tokenGenerator) (RipAddr5, error) {
	ra5 := RipAddr5{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("ripAddr5 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("ripAddr5 could not be parsed", "err", err)
			break forLoop
		} else if !ra5.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("ripAddr5 position could not be parsed", "err", err)
				break forLoop
			}
			ra5.Position = uint16(buf)
			ra5.PositionSet = true
			log.Debug("ripAddr5 position successfully parsed")
		} else if !ra5.DatatypeSet {
			ra5.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("ripAddr5 datatype could not be parsed", "err", err)
				break forLoop
			}
			ra5.DatatypeSet = true
			log.Debug("ripAddr5 datatype successfully parsed")
			break forLoop
		}
	}
	return ra5, err
}
