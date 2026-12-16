package a2l

import (
	"errors"
	"strconv"
)

// ripAddrX is RIP_ADDR_X of a record layout: where the record keeps, and in
// which data type, the intermediate result of the last interpolation of
// the ECU along axis X. The value says how far the current input lies
// between its two neighbouring axis points. The ECU writes it; it is no
// value to calibrate.
type ripAddrX struct {
	position    uint16
	positionSet bool
	datatype    DataTypeEnum
	datatypeSet bool
}

func parseRipAddrX(tok *tokenGenerator) (ripAddrX, error) {
	rax := ripAddrX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("ripAddrx could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("ripAddrX could not be parsed", "err", err)
			break forLoop
		} else if !rax.positionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("ripAddrx position could not be parsed", "err", err)
				break forLoop
			}
			rax.position = uint16(buf)
			rax.positionSet = true
			log.Debug("ripAddrx position successfully parsed")
		} else if !rax.datatypeSet {
			rax.datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("ripAddrx datatype could not be parsed", "err", err)
				break forLoop
			}
			rax.datatypeSet = true
			log.Debug("ripAddrx datatype successfully parsed")
			break forLoop
		}
	}
	return rax, err
}
