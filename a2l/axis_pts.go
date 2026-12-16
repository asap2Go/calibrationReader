package a2l

import (
	"errors"
	"strconv"

)

/*
AXIS_PTS and AXIS_DESCR define the same parameters.
Which parameters are dominate is described at AXIS_DESCR.
*/
type axisPts struct {
	/*The name has to be unique within all measure and adjustable objects of the MODULE,
	i.e. there must	not be another AXIS_PTS, MEASUREMENT, CHARACTERISTIC, BLOB or INSTANCE object
	with an equal identifier in the same MODULE. Furthermore it is not allowed to have a structure
	component with equal name in the MODULE. (Rules for building the full identifiers of structure
	components: see at INSTANCE).*/
	name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	//address of the adjustable object in the emulation memory
	address    string //uint32
	addressSet bool
	/*inputQuantity references the data record for description of the input	quantity (see MEASUREMENT).
	If there is no input quantity assigned, parameter 'InputQuantity' should be set to "NO_INPUT_QUANTITY"
	(measurement and calibration systems must be capable to treat this case).*/
	inputQuantity    string
	inputQuantitySet bool
	//reference to the relevant data record for description of the record layout (see RECORD_LAYOUT)
	depositIdent    string
	depositIdentSet bool
	/*Maximum difference of physical value recommended for parameter change within one calibration step.
	If the difference in change exceeds this value, control	algorithms might fail.
	The value 0 describes that there is	no limit.*/
	maxDiff    float64
	maxDiffSet bool
	/*Reference to the relevant record of the description of the conversion method (see COMPU_METHOD).
	If there is no conversion method, as in the case of CURVE_AXIS,
	the parameter ‘Conversion’ should be set to "NO_COMPU_METHOD"
	(measurement and calibration systems must be able to handle this case).*/
	conversion    string
	conversionSet bool
	//maximum number of axis points
	maxAxisPoints    uint16
	maxAxisPointsSet bool
	//plausible range of axis point values, lower limit
	lowerLimit    float64
	lowerLimitSet bool
	//plausible range of axis point values, upper limit
	upperLimit          float64
	upperLimitSet       bool
	annotation          []annotation
	byteOrder           ByteOrder
	calibrationAccess   calibrationAccessEnum
	deposit             deposit
	displayIdentifier   DisplayIdentifier
	ecuAddressExtension ecuAddressExtension
	extendedLimits      extendedLimits
	format              format
	functionList        []FunctionList
	guardRails          guardRailsKeyword
	ifData              []IfData
	monotony            Monotony
	maxRefresh          MaxRefresh
	modelLink           modelLink
	physUnit            physUnit
	readOnly            readOnlyKeyword
	refMemorySegment    refMemorySegment
	stepSize            StepSize
	symbolLink          symbolLink
}

func parseAxisPts(tok *tokenGenerator) (axisPts, error) {
	ap := axisPts{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAnnotationToken:
			var buf annotation
			buf, err = parseAnnotation(tok)
			if err != nil {
				log.Error("axisPts annotation could not be parsed", "err", err)
				break forLoop
			}
			ap.annotation = append(ap.annotation, buf)
			log.Debug("axisPts annotation successfully parsed")
		case byteOrderToken:
			ap.byteOrder, err = parseByteOrder(tok)
			if err != nil {
				log.Error("axisPts byteOrder could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts byteOrder successfully parsed")
		case calibrationAccessToken:
			ap.calibrationAccess, err = parseCalibrationAccessEnum(tok)
			if err != nil {
				log.Error("axisPts calibrationAccess could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts calibrationAccess successfully parsed")
		case depositToken:
			ap.deposit, err = parseDeposit(tok)
			if err != nil {
				log.Error("axisPts deposit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts deposit successfully parsed")
		case displayIdentifierToken:
			ap.displayIdentifier, err = parseDisplayIdentifier(tok)
			if err != nil {
				log.Error("axisPts displayIdentifier could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts displayIdentifier successfully parsed")
		case ecuAddressExtensionToken:
			ap.ecuAddressExtension, err = parseECUAddressExtension(tok)
			if err != nil {
				log.Error("axisPts ecuAddressExtension could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts ecuAddressExtension successfully parsed")
		case extendedLimitsToken:
			ap.extendedLimits, err = parseExtendedLimits(tok)
			if err != nil {
				log.Error("axisPts extendedLimits could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts extendedLimits successfully parsed")
		case formatToken:
			ap.format, err = parseFormat(tok)
			if err != nil {
				log.Error("axisPts format could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts format successfully parsed")
		case beginFunctionListToken:
			var buf FunctionList
			buf, err = parseFunctionList(tok)
			if err != nil {
				log.Error("axisPts functionList could not be parsed", "err", err)
				break forLoop
			}
			ap.functionList = append(ap.functionList, buf)
			log.Debug("axisPts functionList successfully parsed")
		case guardRailsToken:
			ap.guardRails, err = parseGuardRails(tok)
			if err != nil {
				log.Error("axisPts guardRails could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts guardRails successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("axisPts ifData could not be parsed", "err", err)
				break forLoop
			}
			ap.ifData = append(ap.ifData, buf)
			log.Debug("axisPts ifData successfully parsed")
		case maxRefreshToken:
			ap.maxRefresh, err = parseMaxRefresh(tok)
			if err != nil {
				log.Error("axisPts maxRefresh could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts maxRefresh successfully parsed")
		case modelLinkToken:
			ap.modelLink, err = parseModelLink(tok)
			if err != nil {
				log.Error("axisPts modelLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts modelLink successfully parsed")
		case monotonyToken:
			ap.monotony, err = parseMonotony(tok)
			if err != nil {
				log.Error("axisPts monotony could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts monotony successfully parsed")
		case physUnitToken:
			ap.physUnit, err = parsePhysUnit(tok)
			if err != nil {
				log.Error("axisPts physUnit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts physUnit successfully parsed")
		case readOnlyToken:
			ap.readOnly, err = parseReadOnly(tok)
			if err != nil {
				log.Error("axisPts readOnly could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts readOnly successfully parsed")
		case refMemorySegmentToken:
			ap.refMemorySegment, err = parseRefMemorySegment(tok)
			if err != nil {
				log.Error("axisPts refMemorySegment could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts refMemorySegment successfully parsed")
		case stepSizeToken:
			ap.stepSize, err = parseStepSize(tok)
			if err != nil {
				log.Error("axisPts stepSize could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts stepSize successfully parsed")
		case symbolLinkToken:
			ap.symbolLink, err = parseSymbolLink(tok)
			if err != nil {
				log.Error("axisPts symbolLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("axisPts symbolLink successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("axisPts could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endAxisPtsToken {
				if !ap.upperLimitSet {
					err = missing(endAxisPtsToken, ap.name, required{"Name", ap.nameSet}, required{"LongIdentifier", ap.longIdentifierSet}, required{"Address", ap.addressSet}, required{"InputQuantity", ap.inputQuantitySet}, required{"DepositIdent", ap.depositIdentSet}, required{"MaxDiff", ap.maxDiffSet}, required{"Conversion", ap.conversionSet}, required{"MaxAxisPoints", ap.maxAxisPointsSet}, required{"LowerLimit", ap.lowerLimitSet}, required{"UpperLimit", ap.upperLimitSet})
					log.Error("axisPts could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("axisPts could not be parsed", "err", err)
				break forLoop
			} else if !ap.nameSet {
				ap.name = tok.current()
				ap.nameSet = true
				log.Debug("axisPts name successfully parsed")
			} else if !ap.longIdentifierSet {
				ap.longIdentifier = tok.current()
				ap.longIdentifierSet = true
				log.Debug("axisPts longIdentifier successfully parsed")
			} else if !ap.addressSet {
				ap.address = tok.current()
				ap.addressSet = true
				log.Debug("axisPts address successfully parsed")
			} else if !ap.inputQuantitySet {
				ap.inputQuantity = tok.current()
				ap.inputQuantitySet = true
				log.Debug("axisPts inputQuantity successfully parsed")
			} else if !ap.depositIdentSet {
				ap.depositIdent = tok.current()
				ap.depositIdentSet = true
				log.Debug("axisPts depositIdent successfully parsed")
			} else if !ap.maxDiffSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("axisPts maxDiff could not be parsed", "err", err)
					break forLoop
				}
				ap.maxDiff = buf
				ap.maxDiffSet = true
				log.Debug("axisPts maxDiff successfully parsed")
			} else if !ap.conversionSet {
				ap.conversion = tok.current()
				ap.conversionSet = true
				log.Debug("axisPts conversion successfully parsed")
			} else if !ap.maxAxisPointsSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 16)
				if err != nil {
					log.Error("axisPts maxAxisPoints could not be parsed", "err", err)
					break forLoop
				}
				ap.maxAxisPoints = uint16(buf)
				ap.maxAxisPointsSet = true
				log.Debug("axisPts maxAxisPoints successfully parsed")
			} else if !ap.lowerLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("axisPts lowerLimit could not be parsed", "err", err)
					break forLoop
				}
				ap.lowerLimit = buf
				ap.lowerLimitSet = true
				log.Debug("axisPts lowerLimit successfully parsed")
			} else if !ap.upperLimitSet {
				var buf float64
				buf, err = strconv.ParseFloat(tok.current(), 64)
				if err != nil {
					log.Error("axisPts upperLimit could not be parsed", "err", err)
					break forLoop
				}
				ap.upperLimit = buf
				ap.upperLimitSet = true
				log.Debug("axisPts upperLimit successfully parsed")
			}
		}
	}
	return ap, err
}
