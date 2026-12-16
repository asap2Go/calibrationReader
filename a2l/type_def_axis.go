package a2l

import (
	"errors"
	"strconv"

)

type typeDefAxis struct {
	name              string
	nameSet           bool
	LongIdentifier    string
	longIdentifierSet bool
	inputQuantity     string
	inputQuantitySet  bool
	recordLayout      string
	recordLayoutSet   bool
	maxDiff           float64
	maxDiffSet        bool
	conversion        string
	conversionSet     bool
	maxAxisPoints     uint16
	maxAxisPointsSet  bool
	lowerLimit        float64
	lowerLimitSet     bool
	upperLimit        float64
	upperLimitSet     bool
	byteOrder         ByteOrder
	deposit           deposit
	extendedLimits    extendedLimits
	format            format
	monotony          Monotony
	physUnit          physUnit
	stepSize          StepSize
}

func parseTypeDefAxis(tok *tokenGenerator) (typeDefAxis, error) {
	tda := typeDefAxis{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case byteOrderToken:
			tda.byteOrder, err = parseByteOrder(tok)
			if err != nil {
				log.Error("typeDefAxis byteOrder could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefAxis byteOrder successfully parsed")
		case depositToken:
			tda.deposit, err = parseDeposit(tok)
			if err != nil {
				log.Error("typeDefAxis deposit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefAxis deposit successfully parsed")
		case extendedLimitsToken:
			tda.extendedLimits, err = parseExtendedLimits(tok)
			if err != nil {
				log.Error("typeDefAxis extendedLimits could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefAxis extendedLimits successfully parsed")
		case formatToken:
			tda.format, err = parseFormat(tok)
			if err != nil {
				log.Error("typeDefAxis format could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefAxis format successfully parsed")
		case monotonyToken:
			tda.monotony, err = parseMonotony(tok)
			if err != nil {
				log.Error("typeDefAxis monotony could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefAxis monotony successfully parsed")
		case physUnitToken:
			tda.physUnit, err = parsePhysUnit(tok)
			if err != nil {
				log.Error("typeDefAxis physUnit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefAxis physUnit successfully parsed")
		case stepSizeToken:
			tda.stepSize, err = parseStepSize(tok)
			if err != nil {
				log.Error("typeDefAxis stepSize could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefAxis stepSize successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("typeDefAxis could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endTypeDefAxisToken {
				if !tda.upperLimitSet {
					err = missing(endTypeDefAxisToken, tda.name, required{"Name", tda.nameSet}, required{"LongIdentifier", tda.longIdentifierSet}, required{"InputQuantity", tda.inputQuantitySet}, required{"RecordLayout", tda.recordLayoutSet}, required{"MaxDiff", tda.maxDiffSet}, required{"Conversion", tda.conversionSet}, required{"MaxAxisPoints", tda.maxAxisPointsSet}, required{"LowerLimit", tda.lowerLimitSet}, required{"UpperLimit", tda.upperLimitSet})
					log.Error("typeDefAxis could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("typeDefAxis could not be parsed", "err", err)
				break forLoop
			} else if !tda.nameSet {
				tda.name = tok.current()
				tda.nameSet = true
				log.Debug("typeDefAxis name successfully parsed")
			} else if !tda.longIdentifierSet {
				tda.LongIdentifier = tok.current()
				tda.longIdentifierSet = true
				log.Debug("typeDefAxis longIdentifier successfully parsed")
			} else if !tda.inputQuantitySet {
				tda.inputQuantity = tok.current()
				tda.inputQuantitySet = true
				log.Debug("typeDefAxis inputQuantity successfully parsed")
			} else if !tda.recordLayoutSet {
				tda.recordLayout = tok.current()
				tda.recordLayoutSet = true
				log.Debug("typeDefAxis recordLayout successfully parsed")
			} else if !tda.maxDiffSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("typeDefAxis maxDiff could not be parsed", "err", err)
					break forLoop
				}
				tda.maxDiff = buf
				tda.maxDiffSet = true
				log.Debug("typeDefAxis maxDiff successfully parsed")
			} else if !tda.conversionSet {
				tda.conversion = tok.current()
				tda.conversionSet = true
				log.Debug("typeDefAxis conversion successfully parsed")
			} else if !tda.maxAxisPointsSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 16)
				if err != nil {
					log.Error("typeDefAxis maxAxisPoints could not be parsed", "err", err)
					break forLoop
				}
				tda.maxAxisPoints = uint16(buf)
				tda.maxAxisPointsSet = true
				log.Debug("typeDefAxis maxAxisPoints successfully parsed")
			} else if !tda.lowerLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("typeDefAxis lowerLimit could not be parsed", "err", err)
					break forLoop
				}
				tda.lowerLimit = buf
				tda.lowerLimitSet = true
				log.Debug("typeDefAxis lowerLimit successfully parsed")
			} else if !tda.upperLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("typeDefAxis upperLimit could not be parsed", "err", err)
					break forLoop
				}
				tda.upperLimit = buf
				tda.upperLimitSet = true
				log.Debug("typeDefAxis upperLimit successfully parsed")
			}
		}
	}
	return tda, err
}
