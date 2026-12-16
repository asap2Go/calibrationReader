package a2l

import (
	"errors"
	"strconv"
)

// NoRescaleX is NO_RESCALE_X of a record layout: where the record keeps the
// number of pairs a rescale axis actually has, and in which data type.
type NoRescaleX struct {
	Position    uint16
	PositionSet bool
	Datatype    DataTypeEnum
	DatatypeSet bool
}

func parseNoRescaleX(tok *tokenGenerator) (NoRescaleX, error) {
	nrx := NoRescaleX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("noRescalex could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("noRescaleX could not be parsed", "err", err)
			break forLoop
		} else if !nrx.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("noRescalex position could not be parsed", "err", err)
				break forLoop
			}
			nrx.Position = uint16(buf)
			nrx.PositionSet = true
			log.Debug("noRescalex position successfully parsed")
		} else if !nrx.DatatypeSet {
			nrx.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("noRescalex datatype could not be parsed", "err", err)
				break forLoop
			}
			nrx.DatatypeSet = true
			log.Debug("noRescalex datatype successfully parsed")
			break forLoop
		}
	}
	return nrx, err
}
