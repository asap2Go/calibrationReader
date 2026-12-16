package a2l

import (
	"errors"
	"strconv"

)

/*
DistOpY
uint Position Position of the distance operand in the deposit structure.
datatype Datatype Data type of the distance operand.
Description:
Description of the distance operand in the deposit structure to compute the axis points for
fixed characteristic curves and fixed characteristic maps (see also keyword
FIX_AXIS_PAR_DIST). The axis points distribution for fixed characteristic curves or fixed
characteristic maps is derived from the two 'offset' and 'distance' parameters as follows:
Xi = Offset + (i - 1)*Distance i = { 1...numberofaxispts }
or
Yk = Offset + (k - 1)* Distance k = { 1...numberofaxispts }
or
Zm = Offset + (m - 1)* Distance m = { 1...numberofaxispts }
or
Z4n = Offset + (n - 1)* Distance n = { 1...numberofaxispts }
or
Z5o = Offset + (o - 1)* Distance o = { 1...numberofaxispts }
*/
type DistOpY struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseDistOpY(tok *tokenGenerator) (DistOpY, error) {
	doy := DistOpY{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("distOpy could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("distOpY could not be parsed", "err", err)
			break forLoop
		} else if !doy.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("distOpy position could not be parsed", "err", err)
				break forLoop
			}
			doy.Position = uint16(buf)
			doy.PositionSet = true
			log.Debug("distOpy position successfully parsed")
		} else if !doy.DatatypeSet {
			doy.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("distOpy datatype could not be parsed", "err", err)
				break forLoop
			}
			doy.DatatypeSet = true
			log.Debug("distOpy datatype successfully parsed")
			break forLoop
		}
	}
	return doy, err
}
