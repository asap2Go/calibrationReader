package a2l

import (
	"errors"
	"strconv"
)

// DistOp4 is DIST_OP_4 of a record layout: where the record keeps, and in which
// data type, the distance between neighbouring points of a fixed axis 4.
// The points start at the offset (OFFSET_4) and lie that far apart.
type DistOp4 struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseDistOp4(tok *tokenGenerator) (DistOp4, error) {
	do := DistOp4{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("distOp4 could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("distOp4 could not be parsed", "err", err)
			break forLoop
		} else if !do.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("distOp4 position could not be parsed", "err", err)
				break forLoop
			}
			do.Position = uint16(buf)
			do.PositionSet = true
			log.Debug("distOp4 position successfully parsed")
		} else if !do.DatatypeSet {
			do.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("distOp4 datatype could not be parsed", "err", err)
				break forLoop
			}
			do.DatatypeSet = true
			log.Debug("distOp4 datatype successfully parsed")
			break forLoop
		}
	}
	return do, err
}
