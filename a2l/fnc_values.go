package a2l

import (
	"errors"
	"strconv"
)

// FncValues is FNC_VALUES of a record layout: where and how the record keeps
// the values of the object.
type FncValues struct {
	// Position is the place of the values among the elements of the record.
	Position    uint16
	PositionSet bool
	// Datatype is the data type of the values.
	Datatype    DataTypeEnum
	DatatypeSet bool
	// IndexMode says how the values of a curve, map or block lie in memory:
	// row by row, column by column, or alternating with the axis points.
	IndexMode    indexModeEnum
	IndexModeSet bool
	// Addresstype says whether the record holds the first value itself
	// (DIRECT, the others follow it) or a pointer of 1, 2, 4 or 8 bytes to
	// each value (PBYTE, PWORD, PLONG, PLONGLONG).
	Addresstype    AddrTypeEnum
	AddresstypeSet bool
}

func parseFncValues(tok *tokenGenerator) (FncValues, error) {
	fv := FncValues{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("fncValues could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("fncValues could not be parsed", "err", err)
			break forLoop
		} else if !fv.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("fncValues position could not be parsed", "err", err)
				break forLoop
			}
			fv.Position = uint16(buf)
			fv.PositionSet = true
			log.Debug("fncValues position successfully parsed")
		} else if !fv.DatatypeSet {
			fv.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("fncValues datatype could not be parsed", "err", err)
				break forLoop
			}
			fv.DatatypeSet = true
			log.Debug("fncValues datatype successfully parsed")
		} else if !fv.IndexModeSet {
			fv.IndexMode, err = parseIndexModeEnum(tok)
			if err != nil {
				log.Error("fncValues indexMode could not be parsed", "err", err)
				break forLoop
			}
			fv.IndexModeSet = true
			log.Debug("fncValues indexMode successfully parsed")
		} else if !fv.AddresstypeSet {
			fv.Addresstype, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("fncValues addresstype could not be parsed", "err", err)
				break forLoop
			}
			fv.AddresstypeSet = true
			log.Debug("fncValues addresstype successfully parsed")
			break forLoop
		}
	}
	return fv, err
}
