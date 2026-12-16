package a2l

import (
	"errors"
	"strconv"
)

// Identification is IDENTIFICATION of a record layout: where the record
// keeps an identifier of the object, and in which data type.
type Identification struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseIdentification(tok *tokenGenerator) (Identification, error) {
	i := Identification{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("identification could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("identification could not be parsed", "err", err)
			break forLoop
		} else if !i.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("identification position could not be parsed", "err", err)
				break forLoop
			}
			i.Position = uint16(buf)
			i.PositionSet = true
			log.Debug("identification position successfully parsed")
		} else if !i.DatatypeSet {
			i.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("identification position could not be parsed", "err", err)
				break forLoop
			}
			i.DatatypeSet = true
			log.Debug("identification datatype successfully parsed")
			break forLoop
		}
	}
	return i, err
}
