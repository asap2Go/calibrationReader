package a2l

import (
	"errors"
	"strconv"
)

// RipAddrZ is RIP_ADDR_Z of a record layout: where the record keeps, and in
// which data type, the intermediate result of the last interpolation of
// the ECU along axis Z. The value says how far the current input lies
// between its two neighbouring axis points. The ECU writes it; it is no
// value to calibrate.
type RipAddrZ struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseRipAddrZ(tok *tokenGenerator) (RipAddrZ, error) {
	raz := RipAddrZ{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("ripAddrz could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("ripAddrZ could not be parsed", "err", err)
			break forLoop
		} else if !raz.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("ripAddrz position could not be parsed", "err", err)
				break forLoop
			}
			raz.Position = uint16(buf)
			raz.PositionSet = true
			log.Debug("ripAddrz position successfully parsed")
		} else if !raz.DatatypeSet {
			raz.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("ripAddrz datatype could not be parsed", "err", err)
				break forLoop
			}
			raz.DatatypeSet = true
			log.Debug("ripAddrz datatype successfully parsed")
			break forLoop
		}
	}
	return raz, err
}
