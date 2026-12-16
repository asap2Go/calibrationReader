package a2l

import (
	"errors"
	"strconv"

)

type Characteristic struct {
	Name              string
	nameSet           bool
	LongIdentifier    string
	longIdentifierSet bool
	Type              TypeEnum
	TypeSet           bool
	Address           string
	AddressUint32     uint32
	addressSet        bool
	//Deposit is the identifier of the corresponding record layout
	Deposit       string
	DepositSet    bool
	encoding      encodingEnum
	maxDiff       float64
	maxDiffSet    bool
	conversion    string
	conversionSet bool
	lowerLimit    float64
	lowerLimitSet bool
	upperLimit    float64
	upperLimitSet bool
	annotation    []annotation
	axisDescr     []axisDescr
	bitMask       bitMask
	//byteOrder can be used to overwrite the standard byte order defined in mod par
	byteOrder               ByteOrder
	calibrationAccess       calibrationAccessEnum
	comparisonQuantity      comparisonQuantity
	dependentCharacteristic []DependentCharacteristic
	discrete                discreteKeyword
	displayIdentifier       DisplayIdentifier
	ecuAddressExtension     ecuAddressExtension
	extendedLimits          extendedLimits
	format                  format
	functionList            []FunctionList
	guardRails              guardRailsKeyword
	ifData                  []IfData
	mapList                 []MapList
	MatrixDim               MatrixDim
	maxRefresh              MaxRefresh
	modelLink               modelLink
	number                  Number
	physUnit                physUnit
	readOnly                readOnlyKeyword
	// readWrite is set when the block holds READ_WRITE. The standard has the
	// keyword at MEASUREMENT and INSTANCE only; description files that mark a
	// CHARACTERISTIC with it are read, the module notes it (see Warnings).
	readWrite               readWriteKeyword
	refMemorySegment        refMemorySegment
	stepSize                StepSize
	symbolLink              symbolLink
	virtualCharacteristic   []VirtualCharacteristic
}

func parseCharacteristic(tok *tokenGenerator) (Characteristic, error) {
	c := Characteristic{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAnnotationToken:
			var buf annotation
			buf, err = parseAnnotation(tok)
			if err != nil {
				log.Error("characteristic annotation could not be parsed", "err", err)
				break forLoop
			}
			c.annotation = append(c.annotation, buf)
			log.Debug("characteristic annotation successfully parsed")
		case beginAxisDescrToken:
			var buf axisDescr
			buf, err = parseAxisDescr(tok)
			if err != nil {
				log.Error("characteristic axisDescr could not be parsed", "err", err)
				break forLoop
			}
			c.axisDescr = append(c.axisDescr, buf)
			log.Debug("characteristic axisDescr successfully parsed")
		case bitMaskToken:
			c.bitMask, err = parseBitMask(tok)
			if err != nil {
				log.Error("characteristic bitMask could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic bitMask successfully parsed")
		case byteOrderToken:
			c.byteOrder, err = parseByteOrder(tok)
			if err != nil {
				log.Error("characteristic byteOrder could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic byteOrder successfully parsed")
		case calibrationAccessToken:
			c.calibrationAccess, err = parseCalibrationAccessEnum(tok)
			if err != nil {
				log.Error("characteristic calibrationAccess could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic calibrationAccess successfully parsed")
		case comparisonQuantityToken:
			c.comparisonQuantity, err = parseComparisonQuantity(tok)
			if err != nil {
				log.Error("characteristic comparisonQuantity could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic comparisonQuantity successfully parsed")
		case beginDependentCharacteristicToken:
			var buf DependentCharacteristic
			buf, err = parseDependentCharacteristic(tok)
			if err != nil {
				log.Error("characteristic dependentCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			c.dependentCharacteristic = append(c.dependentCharacteristic, buf)
			log.Debug("characteristic dependentCharacteristic successfully parsed")
		case discreteToken:
			c.discrete, err = parseDiscrete(tok)
			if err != nil {
				log.Error("characteristic discrete could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic discrete successfully parsed")
		case displayIdentifierToken:
			c.displayIdentifier, err = parseDisplayIdentifier(tok)
			if err != nil {
				log.Error("characteristic displayIdentifier could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic displayIdentifier successfully parsed")
		case encodingToken:
			tok.next()
			c.encoding, err = parseEncodingEnum(tok)
			if err != nil {
				log.Error("characteristic encoding could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic encoding successfully parsed")
		case ecuAddressExtensionToken:
			c.ecuAddressExtension, err = parseECUAddressExtension(tok)
			if err != nil {
				log.Error("characteristic ecuAddressExtension could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic ecuAddressExtension successfully parsed")
		case extendedLimitsToken:
			c.extendedLimits, err = parseExtendedLimits(tok)
			if err != nil {
				log.Error("characteristic bufExtendedLimits could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic extendedLimits successfully parsed")
		case formatToken:
			c.format, err = parseFormat(tok)
			if err != nil {
				log.Error("characteristic format could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic format successfully parsed")
		case beginFunctionListToken:
			var buf FunctionList
			buf, err = parseFunctionList(tok)
			if err != nil {
				log.Error("characteristic functionList could not be parsed", "err", err)
				break forLoop
			}
			c.functionList = append(c.functionList, buf)
			log.Debug("characteristic functionList successfully parsed")
		case guardRailsToken:
			c.guardRails, err = parseGuardRails(tok)
			if err != nil {
				log.Error("characteristic guardRails could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic guardRails successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("characteristic ifData could not be parsed", "err", err)
				break forLoop
			}
			c.ifData = append(c.ifData, buf)
			log.Debug("characteristic ifData successfully parsed")
		case beginMapListToken:
			var buf MapList
			buf, err = parseMapList(tok)
			if err != nil {
				log.Error("characteristic mapList could not be parsed", "err", err)
				break forLoop
			}
			c.mapList = append(c.mapList, buf)
			log.Debug("characteristic mapList successfully parsed")
		case matrixDimToken:
			c.MatrixDim, err = parseMatrixDim(tok)
			if err != nil {
				log.Error("characteristic matrixDim could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic matrixDim successfully parsed")
		case maxRefreshToken:
			c.maxRefresh, err = parseMaxRefresh(tok)
			if err != nil {
				log.Error("characteristic maxRefresh could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic maxRefresh successfully parsed")
		case modelLinkToken:
			c.modelLink, err = parseModelLink(tok)
			if err != nil {
				log.Error("measurement modelLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("measurement modelLink successfully parsed")
		case numberToken:
			c.number, err = parseNumber(tok)
			if err != nil {
				log.Error("characteristic number could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic number successfully parsed")
		case physUnitToken:
			c.physUnit, err = parsePhysUnit(tok)
			if err != nil {
				log.Error("characteristic physUnit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic physUnit successfully parsed")
		case readOnlyToken:
			c.readOnly, err = parseReadOnly(tok)
			if err != nil {
				log.Error("characteristic readOnly could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic readOnly successfully parsed")
		case readWriteToken:
			c.readWrite, err = parseReadWrite(tok)
			if err != nil {
				log.Error("characteristic readWrite could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic readWrite successfully parsed")
		case refMemorySegmentToken:
			c.refMemorySegment, err = parseRefMemorySegment(tok)
			if err != nil {
				log.Error("characteristic refMemorySegment could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic refMemorySegment successfully parsed")
		case stepSizeToken:
			c.stepSize, err = parseStepSize(tok)
			if err != nil {
				log.Error("characteristic stepSize could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic stepSize successfully parsed")
		case symbolLinkToken:
			c.symbolLink, err = parseSymbolLink(tok)
			if err != nil {
				log.Error("characteristic symbolLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("characteristic symbolLink successfully parsed")
		case beginVirtualCharacteristicToken:
			var buf VirtualCharacteristic
			buf, err = parseVirtualCharacteristic(tok)
			if err != nil {
				log.Error("characteristic virtualCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			c.virtualCharacteristic = append(c.virtualCharacteristic, buf)
			log.Debug("characteristic virtualCharacteristic successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("characteristic could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endCharacteristicToken {
				if !c.upperLimitSet {
					err = missing(endCharacteristicToken, c.Name, required{"Name", c.nameSet}, required{"LongIdentifier", c.longIdentifierSet}, required{"Type", c.TypeSet}, required{"Address", c.addressSet}, required{"Deposit", c.DepositSet}, required{"MaxDiff", c.maxDiffSet}, required{"Conversion", c.conversionSet}, required{"LowerLimit", c.lowerLimitSet}, required{"UpperLimit", c.upperLimitSet})
					log.Error("characteristic could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("characteristic could not be parsed", "err", err)
				break forLoop
			} else if !c.nameSet {
				c.Name = tok.current()
				c.nameSet = true
				log.Debug("characteristic name successfully parsed")
			} else if !c.longIdentifierSet {
				c.LongIdentifier = tok.current()
				c.longIdentifierSet = true
				log.Debug("characteristic longIdentifier successfully parsed")
			} else if !c.TypeSet {
				c.Type, err = parseTypeEnum(tok)
				if err != nil {
					log.Error("characteristic type could not be parsed", "err", err)
					break forLoop
				}
				c.TypeSet = true
				log.Debug("characteristic type successfully parsed")
			} else if !c.addressSet {
				c.Address = tok.current()
				c.addressSet = true
				log.Debug("characteristic Address successfully parsed")
			} else if !c.DepositSet {
				c.Deposit = tok.current()
				c.DepositSet = true
				log.Debug("characteristic deposit successfully parsed")
			} else if !c.maxDiffSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("characteristic maxDiff could not be parsed", "err", err)
					break forLoop
				}
				c.maxDiff = buf
				c.maxDiffSet = true
				log.Debug("characteristic maxDiff successfully parsed")
			} else if !c.conversionSet {
				c.conversion = tok.current()
				c.conversionSet = true
				log.Debug("characteristic conversion successfully parsed")
			} else if !c.lowerLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("characteristic lowerLimit could not be parsed", "err", err)
					break forLoop
				}
				c.lowerLimit = buf
				c.lowerLimitSet = true
				log.Debug("characteristic lowerLimit successfully parsed")
			} else if !c.upperLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("characteristic upperLimit could not be parsed", "err", err)
					break forLoop
				}
				c.upperLimit = buf
				c.upperLimitSet = true
				log.Debug("characteristic upperLimit successfully parsed")
			}
		}
	}
	return c, err
}
