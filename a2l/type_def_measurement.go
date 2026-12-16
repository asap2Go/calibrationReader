package a2l

import (
	"errors"
	"strconv"

)

type typeDefMeasurement struct {
	name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	datatype          DataTypeEnum
	datatypeSet       bool
	conversion        string
	conversionSet     bool
	resolution        uint16
	resolutionSet     bool
	accuracy          float64
	accuracySet       bool
	lowerLimit        float64
	lowerLimitSet     bool
	upperLimit        float64
	upperLimitSet     bool
	addressType       AddrTypeEnum
	addressTypeSet    bool
	bitMask           bitMask
	bitOperation      bitOperation
	byteOrder         ByteOrder
	discrete          discreteKeyword
	errorMask         errorMask
	format            format
	layout            layout
	matrixDim         MatrixDim
	physUnit          physUnit
}

func parseTypeDefMeasurement(tok *tokenGenerator) (typeDefMeasurement, error) {
	tdm := typeDefMeasurement{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case addressTypeToken:
			tok.next()
			tdm.addressType, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("typeDefMeasurement addressType could not be parsed", "err", err)
				break forLoop
			}
			tdm.addressTypeSet = true
			log.Debug("typeDefMeasurement addressType successfully parsed")
		case bitMaskToken:
			tdm.bitMask, err = parseBitMask(tok)
			if err != nil {
				log.Error("typeDefMeasurement bitMask could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement bitMask successfully parsed")
		case beginBitOperationToken:
			tdm.bitOperation, err = parseBitOperation(tok)
			if err != nil {
				log.Error("typeDefMeasurement bitOperation could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement bitOperation successfully parsed")
		case byteOrderToken:
			tdm.byteOrder, err = parseByteOrder(tok)
			if err != nil {
				log.Error("typeDefMeasurement byteOrder could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement byteOrder successfully parsed")
		case discreteToken:
			tdm.discrete, err = parseDiscrete(tok)
			if err != nil {
				log.Error("typeDefMeasurement discrete could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement discrete successfully parsed")
		case errorMaskToken:
			tdm.errorMask, err = parseErrorMask(tok)
			if err != nil {
				log.Error("typeDefMeasurement errorMask could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement errorMask successfully parsed")
		case formatToken:
			tdm.format, err = parseFormat(tok)
			if err != nil {
				log.Error("typeDefMeasurement format could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement format successfully parsed")
		case layoutToken:
			tdm.layout, err = parseLayout(tok)
			if err != nil {
				log.Error("typeDefMeasurement layout could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement layout successfully parsed")
		case matrixDimToken:
			tdm.matrixDim, err = parseMatrixDim(tok)
			if err != nil {
				log.Error("typeDefMeasurement matrixDim could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement matrixDim successfully parsed")
			log.Debug("typeDefMeasurement current token:", "current token", tok.current())
		case physUnitToken:
			tdm.physUnit, err = parsePhysUnit(tok)
			if err != nil {
				log.Error("typeDefMeasurement physUnit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefMeasurement physUnit successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("typeDefMeasurement could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endTypeDefMeasurementToken {
				if !tdm.upperLimitSet {
					err = missing(endTypeDefMeasurementToken, tdm.name, required{"Name", tdm.nameSet}, required{"LongIdentifier", tdm.longIdentifierSet}, required{"Datatype", tdm.datatypeSet}, required{"Conversion", tdm.conversionSet}, required{"Resolution", tdm.resolutionSet}, required{"Accuracy", tdm.accuracySet}, required{"LowerLimit", tdm.lowerLimitSet}, required{"UpperLimit", tdm.upperLimitSet})
					log.Error("typeDefMeasurement could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("typeDefMeasurement could not be parsed", "err", err)
				break forLoop
			} else if !tdm.nameSet {
				tdm.name = tok.current()
				tdm.nameSet = true
				log.Debug("typeDefMeasurement name successfully parsed")
			} else if !tdm.longIdentifierSet {
				tdm.longIdentifier = tok.current()
				tdm.longIdentifierSet = true
				log.Debug("typeDefMeasurement longIdentifier successfully parsed")
			} else if !tdm.datatypeSet {
				tdm.datatype, err = parseDataTypeEnum(tok)
				if err != nil {
					log.Error("typeDefMeasurement datatype could not be parsed", "err", err)
					break forLoop
				}
				log.Debug("typeDefMeasurement datatype successfully parsed")
				tdm.datatypeSet = true
				log.Debug("typeDefMeasurement datatype successfully parsed")
			} else if !tdm.conversionSet {
				tdm.conversion = tok.current()
				tdm.conversionSet = true
			} else if !tdm.resolutionSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 16)
				if err != nil {
					log.Error("typeDefMeasurement resolution could not be parsed", "err", err)
					break forLoop
				}
				tdm.resolution = uint16(buf)
				tdm.resolutionSet = true
				log.Debug("typeDefMeasurement resolution successfully parsed")
			} else if !tdm.accuracySet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("typeDefMeasurement accuracy could not be parsed", "err", err)
					break forLoop
				}
				tdm.accuracy = buf
				tdm.accuracySet = true
				log.Debug("typeDefMeasurement accuracy successfully parsed")
			} else if !tdm.lowerLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("typeDefMeasurement lowerLimit could not be parsed", "err", err)
					break forLoop
				}
				tdm.lowerLimit = buf
				tdm.lowerLimitSet = true
				log.Debug("typeDefMeasurement lowerLimit successfully parsed")
			} else if !tdm.upperLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("typeDefMeasurement upperLimit could not be parsed", "err", err)
					break forLoop
				}
				tdm.upperLimit = buf
				tdm.upperLimitSet = true
				log.Debug("typeDefMeasurement upperLimit successfully parsed")
			}
		}
	}
	return tdm, err
}
