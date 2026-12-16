package a2l

import (
	"errors"
	"strconv"

)

type frame struct {
	name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	scalingUnit       uint16
	scalingUnitSet    bool
	rate              uint32
	rateSet           bool
	frameMeasurement  frameMeasurement
	ifData            []IfData
}

func parseFrame(tok *tokenGenerator) (frame, error) {
	f := frame{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case frameMeasurementToken:
			f.frameMeasurement, err = parseFrameMeasurement(tok)
			if err != nil {
				break forLoop
			}
			log.Debug("frame frameMeasurement successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				break forLoop
			}
			f.ifData = append(f.ifData, buf)
			log.Debug("frame ifData successfully parsed")
		default:
			if tok.current() == emptyToken {
				break forLoop
			} else if tok.current() == endFrameToken {
				if !f.rateSet {
					err = missing(endFrameToken, f.name, required{"Name", f.nameSet}, required{"LongIdentifier", f.longIdentifierSet}, required{"ScalingUnit", f.scalingUnitSet}, required{"Rate", f.rateSet})
					log.Error("frame could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("frame could not be parsed", "err", err)
				break forLoop
			} else if !f.nameSet {
				f.name = tok.current()
				f.nameSet = true
			} else if !f.longIdentifierSet {
				f.longIdentifier = tok.current()
				f.longIdentifierSet = true
			} else if !f.scalingUnitSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 16)
				if err != nil {
					log.Error("attribute scalingUnit could not be parsed", "err", err)
					break forLoop
				}
				f.scalingUnit = uint16(buf)
				f.scalingUnitSet = true
			} else if !f.rateSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 32)
				if err != nil {
					log.Error("attribute rate could not be parsed", "err", err)
					break forLoop
				}
				f.rate = uint32(buf)
				f.rateSet = true
			}
		}
	}
	return f, err
}
