package a2l

import (
	"errors"
	"strconv"
)

// OffsetZ is OFFSET_Z of a record layout: where the record keeps, and in which
// data type, the first point of a fixed axis Z. The next points follow at
// the distance of DIST_OP_Z or at the power of two of SHIFT_OP_Z.
type OffsetZ struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseOffsetZ(tok *tokenGenerator) (OffsetZ, error) {
	oz := OffsetZ{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("offsetz could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("offsetZ could not be parsed", "err", err)
			break forLoop
		} else if !oz.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("offsetz position could not be parsed", "err", err)
				break forLoop
			}
			oz.Position = uint16(buf)
			oz.PositionSet = true
			log.Debug("offsetz position successfully parsed")
		} else if !oz.DatatypeSet {
			oz.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("offsetz datatype could not be parsed", "err", err)
				break forLoop
			}
			oz.DatatypeSet = true
			log.Debug("offsetz datatype successfully parsed")
			break forLoop
		}
	}
	return oz, err
}
