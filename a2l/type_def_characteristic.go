package a2l

import (
	"errors"
	"strconv"

)

type typeDefCharacteristic struct {
	name              string
	nameSet           bool
	LongIdentifier    string
	longIdentifierSet bool
	Type              TypeEnum
	TypeSet           bool
	recordLayout      string
	recordLayoutSet   bool
	maxDiff           float64
	maxDiffSet        bool
	conversion        string
	conversionSet     bool
	lowerLimit        float64
	lowerLimitSet     bool
	upperLimit        float64
	upperLimitSet     bool
	axisDescr         []axisDescr
	bitMask           bitMask
	byteOrder         ByteOrder
	discrete          discreteKeyword
	encoding          encodingEnum
	extendedLimits    extendedLimits
	format            format
	matrixDim         MatrixDim
	number            Number
	physUnit          physUnit
	stepSize          StepSize
}

func parseTypeDefCharacteristic(tok *tokenGenerator) (typeDefCharacteristic, error) {
	tdc := typeDefCharacteristic{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAxisDescrToken:
			var buf axisDescr
			buf, err = parseAxisDescr(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic axisDescr could not be parsed")
				break forLoop
			}
			tdc.axisDescr = append(tdc.axisDescr, buf)
			log.Info().Msg("typeDefCharacteristic axisDescr successfully parsed")
		case bitMaskToken:
			tdc.bitMask, err = parseBitMask(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic bitMask could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic bitMask successfully parsed")
		case byteOrderToken:
			tdc.byteOrder, err = parseByteOrder(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic byteOrder could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic byteOrder successfully parsed")
		case discreteToken:
			tdc.discrete, err = parseDiscrete(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic discrete could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic discrete successfully parsed")
		case displayIdentifierToken:
			// not part of TYPEDEF_CHARACTERISTIC in the standard; consumed to stay tolerant
			_, err = parseDisplayIdentifier(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic displayIdentifier could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic displayIdentifier successfully parsed")
		case encodingToken:
			tok.next()
			tdc.encoding, err = parseEncodingEnum(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic encoding could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic encoding successfully parsed")
		case extendedLimitsToken:
			tdc.extendedLimits, err = parseExtendedLimits(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic bufExtendedLimits could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic extendedLimits successfully parsed")
		case formatToken:
			tdc.format, err = parseFormat(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic format could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic format successfully parsed")
		case matrixDimToken:
			tdc.matrixDim, err = parseMatrixDim(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic matrixDim could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic matrixDim successfully parsed")
		case numberToken:
			tdc.number, err = parseNumber(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic number could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic number successfully parsed")
		case physUnitToken:
			tdc.physUnit, err = parsePhysUnit(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic physUnit could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic physUnit successfully parsed")
		case stepSizeToken:
			tdc.stepSize, err = parseStepSize(tok)
			if err != nil {
				log.Err(err).Msg("typeDefCharacteristic stepSize could not be parsed")
				break forLoop
			}
			log.Info().Msg("typeDefCharacteristic stepSize successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Err(err).Msg("typeDefCharacteristic could not be parsed")
				break forLoop
			} else if tok.current() == endTypeDefCharacteristicToken {
				if !tdc.upperLimitSet {
					err = missing(endTypeDefCharacteristicToken, tdc.name, required{"Name", tdc.nameSet}, required{"LongIdentifier", tdc.longIdentifierSet}, required{"Type", tdc.TypeSet}, required{"RecordLayout", tdc.recordLayoutSet}, required{"MaxDiff", tdc.maxDiffSet}, required{"Conversion", tdc.conversionSet}, required{"LowerLimit", tdc.lowerLimitSet}, required{"UpperLimit", tdc.upperLimitSet})
					log.Err(err).Msg("typeDefCharacteristic could not be parsed")
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Err(err).Msg("typeDefCharacteristic could not be parsed")
				break forLoop
			} else if !tdc.nameSet {
				tdc.name = tok.current()
				tdc.nameSet = true
				log.Info().Msg("typeDefCharacteristic name successfully parsed")
			} else if !tdc.longIdentifierSet {
				tdc.LongIdentifier = tok.current()
				tdc.longIdentifierSet = true
				log.Info().Msg("typeDefCharacteristic longIdentifier successfully parsed")
			} else if !tdc.TypeSet {
				tdc.Type, err = parseTypeEnum(tok)
				if err != nil {
					log.Err(err).Msg("typeDefCharacteristic type could not be parsed")
					break forLoop
				}
				tdc.TypeSet = true
				log.Info().Msg("typeDefCharacteristic type successfully parsed")
			} else if !tdc.recordLayoutSet {
				tdc.recordLayout = tok.current()
				tdc.recordLayoutSet = true
				log.Info().Msg("typeDefCharacteristic recordLayout successfully parsed")
			} else if !tdc.maxDiffSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Err(err).Msg("typeDefCharacteristic maxDiff could not be parsed")
					break forLoop
				}
				tdc.maxDiff = buf
				tdc.maxDiffSet = true
				log.Info().Msg("typeDefCharacteristic maxDiff successfully parsed")
			} else if !tdc.conversionSet {
				tdc.conversion = tok.current()
				tdc.conversionSet = true
				log.Info().Msg("typeDefCharacteristic conversion successfully parsed")
			} else if !tdc.lowerLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Err(err).Msg("typeDefCharacteristic lowerLimit could not be parsed")
					break forLoop
				}
				tdc.lowerLimit = buf
				tdc.lowerLimitSet = true
				log.Info().Msg("typeDefCharacteristic lowerLimit successfully parsed")
			} else if !tdc.upperLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Err(err).Msg("typeDefCharacteristic upperLimit could not be parsed")
					break forLoop
				}
				tdc.upperLimit = buf
				tdc.upperLimitSet = true
				log.Info().Msg("typeDefCharacteristic upperLimit successfully parsed")
			}
		}
	}
	return tdc, err
}
