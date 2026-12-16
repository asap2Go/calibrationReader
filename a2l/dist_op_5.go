package a2l

import (
	"errors"
	"strconv"
)

// DistOp5 is DIST_OP_5 of a record layout: where the record keeps, and in which
// data type, the distance between neighbouring points of a fixed axis 5.
// The points start at the offset (OFFSET_5) and lie that far apart.
type DistOp5 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseDistOp5(tok *tokenGenerator) (DistOp5, error) {
	do := DistOp5{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("distOp5 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("distOp5 could not be parsed", "err", err)
			break forLoop
		} else if !do.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("distOp5 position could not be parsed", "err", err)
				break forLoop
			}
			do.Position = uint16(buf)
			do.PositionSet = true
			log.Debug("distOp5 position successfully parsed")
		} else if !do.DatatypeSet {
			do.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("distOp5 datatype could not be parsed", "err", err)
				break forLoop
			}
			do.DatatypeSet = true
			log.Debug("distOp5 datatype successfully parsed")
			break forLoop
		}
	}
	return do, err
}
