package a2l

import (
	"errors"
	"strconv"
)

// DistOpX is DIST_OP_X of a record layout: where the record keeps, and in which
// data type, the distance between neighbouring points of a fixed axis X.
// The points start at the offset (OFFSET_X) and lie that far apart.
type DistOpX struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseDistOpX(tok *tokenGenerator) (DistOpX, error) {
	dox := DistOpX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("distOpx could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("distOpX could not be parsed", "err", err)
			break forLoop
		} else if !dox.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("distOpx position could not be parsed", "err", err)
				break forLoop
			}
			dox.Position = uint16(buf)
			dox.PositionSet = true
			log.Debug("distOpx position successfully parsed")
		} else if !dox.DatatypeSet {
			dox.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("distOpx datatype could not be parsed", "err", err)
				break forLoop
			}
			dox.DatatypeSet = true
			log.Debug("distOpx datatype successfully parsed")
			break forLoop
		}
	}
	return dox, err
}
