package a2l

import (
	"errors"
	"strconv"
)

// RipAddrW is RIP_ADDR_W of a record layout: where the record keeps, and in
// which data type, the value the ECU interpolated from the table last. The
// ECU writes it; it is no value to calibrate.
type RipAddrW struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseRipAddrW(tok *tokenGenerator) (RipAddrW, error) {
	raw := RipAddrW{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("ripAddrw could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("ripAddrW could not be parsed", "err", err)
			break forLoop
		} else if !raw.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("ripAddrw position could not be parsed", "err", err)
				break forLoop
			}
			raw.Position = uint16(buf)
			raw.PositionSet = true
			log.Debug("ripAddrw position successfully parsed")
		} else if !raw.DatatypeSet {
			raw.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("ripAddrw datatype could not be parsed", "err", err)
				break forLoop
			}
			raw.DatatypeSet = true
			log.Debug("ripAddrw datatype successfully parsed")
			break forLoop
		}
	}
	return raw, err
}
