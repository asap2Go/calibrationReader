package a2l

import (
	"errors"

)

type function struct {
	name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	annotation        []annotation
	arComponent       arComponent
	defCharacteristic defCharacteristic
	functionVersion   functionVersion
	ifData            []IfData
	inMeasurement     inMeasurement
	locMeasurement    locMeasurement
	outMeasurement    outMeasurement
	refCharacteristic refCharacteristic
	subFunction       subFunction
}

func parseFunction(tok *tokenGenerator) (function, error) {
	f := function{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAnnotationToken:
			var buf annotation
			buf, err = parseAnnotation(tok)
			if err != nil {
				log.Error("functionVersion annotation could not be parsed", "err", err)
				break forLoop
			}
			f.annotation = append(f.annotation, buf)
			log.Debug("function annotation successfully parsed")
		case beginArComponentToken:
			f.arComponent, err = parseArComponent(tok)
			if err != nil {
				log.Error("functionVersion arComponent could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("function arComponent successfully parsed")
		case beginDefCharacteristicToken:
			f.defCharacteristic, err = parseDefCharacteristic(tok)
			if err != nil {
				log.Error("functionVersion defCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("function defCharacteristic successfully parsed")
		case functionVersionToken:
			f.functionVersion, err = parseFunctionVersion(tok)
			if err != nil {
				log.Error("functionVersion functionVersion could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("function functionVersion successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("functionVersion ifData could not be parsed", "err", err)
				break forLoop
			}
			f.ifData = append(f.ifData, buf)
			log.Debug("function ifData successfully parsed")
		case beginInMeasurementToken:
			f.inMeasurement, err = parseInMeasurement(tok)
			if err != nil {
				log.Error("functionVersion inMeasurement could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("function inMeasurement successfully parsed")
		case beginLocMeasurementToken:
			f.locMeasurement, err = parseLocMeasurement(tok)
			if err != nil {
				break forLoop
			}
			log.Debug("function locMeasurement successfully parsed")
		case beginOutMeasurementToken:
			f.outMeasurement, err = parseOutMeasurement(tok)
			if err != nil {
				log.Error("functionVersion outMeasurement could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("function outMeasurement successfully parsed")
		case beginRefCharacteristicToken:
			f.refCharacteristic, err = parseRefCharacteristic(tok)
			if err != nil {
				log.Error("functionVersion refCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("function refCharacteristic successfully parsed")
		case beginSubFunctionToken:
			f.subFunction, err = parseSubFunction(tok)
			if err != nil {
				log.Error("functionVersion subFunction could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("function subFunction successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("function could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endFunctionToken {
				if !f.longIdentifierSet {
					err = missing(endFunctionToken, f.name, required{"Name", f.nameSet}, required{"LongIdentifier", f.longIdentifierSet})
					log.Error("function could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("function could not be parsed", "err", err)
				break forLoop
			} else if !f.nameSet {
				f.name = tok.current()
				f.nameSet = true
				log.Debug("function name successfully parsed")
			} else if !f.longIdentifierSet {
				f.longIdentifier = tok.current()
				f.longIdentifierSet = true
				log.Debug("function longIdentifier successfully parsed")
			}
		}
	}
	return f, err
}
