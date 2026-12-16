package a2l

import (
	"errors"
	"strconv"

)

type measurement struct {
	name                string
	nameSet             bool
	longIdentifier      string
	longIdentifierSet   bool
	datatype            DataTypeEnum
	datatypeSet         bool
	conversion          string
	conversionSet       bool
	resolution          uint16
	resolutionSet       bool
	accuracy            float64
	accuracySet         bool
	lowerLimit          float64
	lowerLimitSet       bool
	upperLimit          float64
	upperLimitSet       bool
	annotation          []annotation
	addressType         AddrTypeEnum
	addressTypeSet      bool
	arraySize           arraySize
	bitMask             bitMask
	bitOperation        bitOperation
	byteOrder           ByteOrder
	discrete            discreteKeyword
	displayIdentifier   DisplayIdentifier
	ecuAddress          ecuAddress
	ecuAddressExtension ecuAddressExtension
	errorMask           errorMask
	format              format
	functionList        FunctionList
	ifData              []IfData
	layout              layout
	matrixDim           MatrixDim
	maxRefresh          MaxRefresh
	modelLink           modelLink
	physUnit            physUnit
	readWrite           readWriteKeyword
	refMemorySegment    refMemorySegment
	symbolLink          symbolLink
	virtual             virtual
}

func parseMeasurement(tok *tokenGenerator) (measurement, error) {
	m := measurement{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAnnotationToken:
			var buf annotation
			buf, err = parseAnnotation(tok)
			if err != nil {
				log.Error("measurement annotation could not be parsed", "err", err)
				break forLoop
			}
			m.annotation = append(m.annotation, buf)
			log.Debug("measurement annotation successfully parsed")
		case addressTypeToken:
			tok.next()
			m.addressType, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("measurement addressType could not be parsed", "err", err)
				break forLoop
			}
			m.addressTypeSet = true
			log.Debug("measurement addressType successfully parsed")
		case arraySizeToken:
			m.arraySize, err = parseArraySize(tok)
			if err != nil {
				log.Error("measurement arraySize could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement arraySize successfully parsed")
		case bitMaskToken:
			m.bitMask, err = parseBitMask(tok)
			if err != nil {
				log.Error("measurement bitMask could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement bitMask successfully parsed")
		case beginBitOperationToken:
			m.bitOperation, err = parseBitOperation(tok)
			if err != nil {
				log.Error("measurement bitOperation could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement bitOperation successfully parsed")
		case byteOrderToken:
			m.byteOrder, err = parseByteOrder(tok)
			if err != nil {
				log.Error("measurement byteOrder could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement byteOrder successfully parsed")
		case discreteToken:
			m.discrete, err = parseDiscrete(tok)
			if err != nil {
				log.Error("measurement discrete could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement discrete successfully parsed")
		case displayIdentifierToken:
			m.displayIdentifier, err = parseDisplayIdentifier(tok)
			if err != nil {
				log.Error("measurement displayIdentifier could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement displayIdentifier successfully parsed")
		case ecuAddressToken:
			m.ecuAddress, err = parseEcuAddress(tok)
			if err != nil {
				log.Error("measurement ecuAddress could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement ecuAddress successfully parsed")
		case ecuAddressExtensionToken:
			m.ecuAddressExtension, err = parseECUAddressExtension(tok)
			if err != nil {
				log.Error("measurement ecuAddressExtension could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement ecuAddressExtension successfully parsed")
		case errorMaskToken:
			m.errorMask, err = parseErrorMask(tok)
			if err != nil {
				log.Error("measurement errorMask could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement errorMask successfully parsed")
		case formatToken:
			m.format, err = parseFormat(tok)
			if err != nil {
				log.Error("measurement format could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement format successfully parsed")
		case beginFunctionListToken:
			m.functionList, err = parseFunctionList(tok)
			if err != nil {
				log.Error("measurement functionList could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement functionList successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("measurement ifData could not be parsed", "err", err)
				break forLoop
			}
			m.ifData = append(m.ifData, buf)
			log.Debug("measurement ifData successfully parsed")
		case layoutToken:
			m.layout, err = parseLayout(tok)
			if err != nil {
				log.Error("measurement layout could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement layout successfully parsed")
		case matrixDimToken:
			m.matrixDim, err = parseMatrixDim(tok)
			if err != nil {
				log.Error("measurement matrixDim could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement matrixDim successfully parsed")
			log.Debug("measurement current token:", "current token", tok.current())
		case maxRefreshToken:
			m.maxRefresh, err = parseMaxRefresh(tok)
			if err != nil {
				log.Error("measurement maxRefresh could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement maxRefresh successfully parsed")
		case modelLinkToken:
			m.modelLink, err = parseModelLink(tok)
			if err != nil {
				log.Error("measurement modelLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement modelLink successfully parsed")
		case physUnitToken:
			m.physUnit, err = parsePhysUnit(tok)
			if err != nil {
				log.Error("measurement physUnit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement physUnit successfully parsed")
		case readWriteToken:
			m.readWrite, err = parseReadWrite(tok)
			if err != nil {
				log.Error("measurement readWrite could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement readWrite successfully parsed")
		case refMemorySegmentToken:
			m.refMemorySegment, err = parseRefMemorySegment(tok)
			if err != nil {
				log.Error("measurement refMemorySegment could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement refMemorySegment successfully parsed")
		case symbolLinkToken:
			m.symbolLink, err = parseSymbolLink(tok)
			if err != nil {
				log.Error("measurement symbolLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement symbolLink successfully parsed")
		case beginVirtualToken:
			m.virtual, err = parseVirtual(tok)
			if err != nil {
				log.Error("measurement virtual could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement virtual successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("measurement could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endMeasurementToken {
				if !m.upperLimitSet {
					err = missing(endMeasurementToken, m.name, required{"Name", m.nameSet}, required{"LongIdentifier", m.longIdentifierSet}, required{"Datatype", m.datatypeSet}, required{"Conversion", m.conversionSet}, required{"Resolution", m.resolutionSet}, required{"Accuracy", m.accuracySet}, required{"LowerLimit", m.lowerLimitSet}, required{"UpperLimit", m.upperLimitSet})
					log.Error("measurement could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("measurement could not be parsed", "err", err)
				break forLoop
			} else if !m.nameSet {
				m.name = tok.current()
				m.nameSet = true
				log.Debug("measurement name successfully parsed")
			} else if !m.longIdentifierSet {
				m.longIdentifier = tok.current()
				m.longIdentifierSet = true
				log.Debug("measurement longIdentifier successfully parsed")
			} else if !m.datatypeSet {
				m.datatype, err = parseDataTypeEnum(tok)
				if err != nil {
					log.Error("measurement datatype could not be parsed", "err", err)
					break forLoop
				}
				log.Debug("measurement datatype successfully parsed")
				m.datatypeSet = true
				log.Debug("measurement datatype successfully parsed")
			} else if !m.conversionSet {
				m.conversion = tok.current()
				m.conversionSet = true
			} else if !m.resolutionSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 16)
				if err != nil {
					log.Error("measurement resolution could not be parsed", "err", err)
					break forLoop
				}
				m.resolution = uint16(buf)
				m.resolutionSet = true
				log.Debug("measurement resolution successfully parsed")
			} else if !m.accuracySet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("measurement accuracy could not be parsed", "err", err)
					break forLoop
				}
				m.accuracy = buf
				m.accuracySet = true
				log.Debug("measurement accuracy successfully parsed")
			} else if !m.lowerLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("measurement lowerLimit could not be parsed", "err", err)
					break forLoop
				}
				m.lowerLimit = buf
				m.lowerLimitSet = true
				log.Debug("measurement lowerLimit successfully parsed")
			} else if !m.upperLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("measurement upperLimit could not be parsed", "err", err)
					break forLoop
				}
				m.upperLimit = buf
				m.upperLimitSet = true
				log.Debug("measurement upperLimit successfully parsed")
			}
		}
	}
	return m, err
}
