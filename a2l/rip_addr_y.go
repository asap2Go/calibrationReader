package a2l

import (
	"errors"
	"strconv"
)

// RipAddrY is RIP_ADDR_Y of a record layout: where the record keeps, and in
// which data type, the intermediate result of the last interpolation of
// the ECU along axis Y. The value says how far the current input lies
// between its two neighbouring axis points. The ECU writes it; it is no
// value to calibrate.
type RipAddrY struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseRipAddrY(tok *tokenGenerator) (RipAddrY, error) {
	ray := RipAddrY{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("ripAddry could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("ripAddrY could not be parsed", "err", err)
			break forLoop
		} else if !ray.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("ripAddry position could not be parsed", "err", err)
				break forLoop
			}
			ray.Position = uint16(buf)
			ray.PositionSet = true
			log.Debug("ripAddry position successfully parsed")
		} else if !ray.DatatypeSet {
			ray.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("ripAddry datatype could not be parsed", "err", err)
				break forLoop
			}
			ray.DatatypeSet = true
			log.Debug("ripAddry datatype successfully parsed")
			break forLoop
		}
	}
	return ray, err
}
