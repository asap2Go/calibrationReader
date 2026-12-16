package a2l

import (
	"errors"

)

type varCriterion struct {
	name                       string
	nameSet                    bool
	longIdentifier             string
	longIdentifierSet          bool
	value                      []string
	valueSet                   bool
	varMeasurement             varMeasurement
	varSelectionCharacteristic varSelectionCharacteristic
}

func parseVarCriterion(tok *tokenGenerator) (varCriterion, error) {
	vc := varCriterion{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case varMeasurementToken:
			vc.varMeasurement, err = parseVarMeasurement(tok)
			if err != nil {
				log.Error("varCriterion varMeasurement could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("varCriterion varMeasurement successfully parsed")
		case varSelectionCharacteristicToken:
			vc.varSelectionCharacteristic, err = parseVarSelectionCharacteristic(tok)
			if err != nil {
				log.Error("varCriterion varSelectionCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("varCriterion varSelectionCharacteristic successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("varCriterion could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endVarCriterionToken {
				if !vc.longIdentifierSet {
					err = missing(endVarCriterionToken, vc.name, required{"Name", vc.nameSet}, required{"LongIdentifier", vc.longIdentifierSet})
					log.Error("varCriterion could not be parsed", "err", err)
					break forLoop
				}
				vc.valueSet = true
				log.Debug("varCriterion value successfully parsed")
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("varCriterion could not be parsed", "err", err)
				break forLoop
			} else if !vc.nameSet {
				vc.name = tok.current()
				vc.nameSet = true
				log.Debug("varCriterion name successfully parsed")
			} else if !vc.longIdentifierSet {
				vc.longIdentifier = tok.current()
				vc.longIdentifierSet = true
				log.Debug("varCriterion longIdentifier successfully parsed")
			} else if !vc.valueSet {
				vc.value = append(vc.value, tok.current())
			}
		}
	}
	return vc, err
}
