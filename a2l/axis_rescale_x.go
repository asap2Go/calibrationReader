package a2l

import (
	"errors"
	"strconv"
)

// AxisRescaleX is AXIS_RESCALE_X of a record layout: where the record keeps
// the pairs of a rescale axis, in which data type, how many pairs there
// are at most, in which order and how they are addressed. Each pair maps
// an axis point to a point of a virtual axis that the ECU divides into
// equal steps to index its table; between two pairs the mapping is linear.
// The reader turns the pairs into the points of the axis, see rescaleAxis.
type AxisRescaleX struct {
	// Position is the place of the pairs among the elements of the record.
	Position                   uint16
	PositionSet                bool
	Datatype                   DataTypeEnum
	DatatypeSet                bool
	MaxNumberOfRescalePairs    uint16
	MaxNumberOfRescalePairsSet bool
	IndexIncr                  indexOrderEnum
	IndexIncrSet               bool
	Adressing                  AddrTypeEnum
	AdressingSet               bool
}

func parseAxisRescaleX(tok *tokenGenerator) (AxisRescaleX, error) {
	arX := AxisRescaleX{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("axisRescaleX could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("axisRescaleX could not be parsed", "err", err)
			break forLoop
		} else if !arX.PositionSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("axisRescaleX position could not be parsed", "err", err)
				break forLoop
			}
			arX.Position = uint16(buf)
			arX.PositionSet = true
			log.Debug("axisRescaleX position successfully parsed")
		} else if !arX.DatatypeSet {
			arX.Datatype, err = parseDataTypeEnum(tok)
			if err != nil {
				log.Error("axisRescaleX datatype could not be parsed", "err", err)
				break forLoop
			}
			arX.DatatypeSet = true
			log.Debug("axisRescaleX datatype successfully parsed")
		} else if !arX.MaxNumberOfRescalePairsSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("axisRescaleX maxNumberOfRescalePairs could not be parsed", "err", err)
				break forLoop
			}
			arX.MaxNumberOfRescalePairs = uint16(buf)
			arX.MaxNumberOfRescalePairsSet = true
			log.Debug("axisRescaleX maxNumberOfRescalePairs successfully parsed")
		} else if !arX.IndexIncrSet {
			arX.IndexIncr, err = parseIndexOrderEnum(tok)
			if err != nil {
				log.Error("axisRescaleX indexIncr could not be parsed", "err", err)
				break forLoop
			}
			arX.IndexIncrSet = true
			log.Debug("axisRescaleX indexIncr successfully parsed")
		} else if !arX.AdressingSet {
			arX.Adressing, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("axisRescaleX adressing could not be parsed", "err", err)
				break forLoop
			}
			arX.AdressingSet = true
			log.Debug("axisRescaleX adressing successfully parsed")
			break forLoop
		}
	}
	return arX, err
}
