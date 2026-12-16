package a2l

import (
	"errors"
	"strconv"
)

// DistOpY is DIST_OP_Y of a record layout: where the record keeps, and in which
// data type, the distance between neighbouring points of a fixed axis Y.
// The points start at the offset (OFFSET_Y) and lie that far apart.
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
