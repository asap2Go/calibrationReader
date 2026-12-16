package a2l

import (
	"errors"
	"strconv"

)

type AxisPtsX struct {
	//Position of the axis point values in the deposit structure(description of sequence of elements in the data record).
	//If the Alternate option is used with FNC_VALUES, the Position parameter determines the order of values and axis points.
	Position      uint16
	PositionSet   bool
	Datatype      DataTypeEnum
	DatatypeSet   bool
	IndexIncr     indexOrderEnum
	IndexIncrSet  bool
	Addressing    AddrTypeEnum
	AddressingSet bool
	Values        interface{}
	ValuesSet     bool
}

func parseAxisPtsX(tok *tokenGenerator) (AxisPtsX, error) {
	apX := AxisPtsX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("axisPtsX could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("axisPtsX could not be parsed", "err", err)
			break forLoop
		} else if !apX.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("axisPtsX position could not be parsed", "err", err)
				break forLoop
			}
			apX.Position = uint16(buf)
			apX.PositionSet = true
			log.Debug("axisPtsX position successfully parsed")
		} else if !apX.DatatypeSet {
			apX.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("axisPtsX datatype could not be parsed", "err", err)
				break forLoop
			}
			apX.DatatypeSet = true
			log.Debug("axisPtsX datatype successfully parsed")
		} else if !apX.IndexIncrSet {
			apX.IndexIncr, err = parseIndexOrderEnum(tok)
			if err != nil {
				log.Error("axisPtsX indexIncr could not be parsed", "err", err)
				break forLoop
			}
			apX.IndexIncrSet = true
			log.Debug("axisPtsX indexIncr successfully parsed")
		} else if !apX.AddressingSet {
			apX.Addressing, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("axisPtsX addressing could not be parsed", "err", err)
				break forLoop
			}
			apX.AddressingSet = true
			log.Debug("axisPtsX addressing successfully parsed")
			break forLoop
		}
	}
	return apX, err
}
