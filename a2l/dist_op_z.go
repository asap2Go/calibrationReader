package a2l

import (
	"errors"
	"strconv"
)

// DistOpZ is DIST_OP_Z of a record layout: where the record keeps, and in which
// data type, the distance between neighbouring points of a fixed axis Z.
// The points start at the offset (OFFSET_Z) and lie that far apart.
type DistOpZ struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseDistOpZ(tok *tokenGenerator) (DistOpZ, error) {
	doz := DistOpZ{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("distOpz could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("distOpZ could not be parsed", "err", err)
			break forLoop
		} else if !doz.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("distOpz position could not be parsed", "err", err)
				break forLoop
			}
			doz.Position = uint16(buf)
			doz.PositionSet = true
			log.Debug("distOpz position successfully parsed")
		} else if !doz.DatatypeSet {
			doz.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("distOpz datatype could not be parsed", "err", err)
				break forLoop
			}
			doz.DatatypeSet = true
			log.Debug("distOpz datatype successfully parsed")
			break forLoop
		}
	}
	return doz, err
}
