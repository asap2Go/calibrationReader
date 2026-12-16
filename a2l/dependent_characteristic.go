package a2l

import (
	"errors"

)

type DependentCharacteristic struct {
	formula           string
	formulaSet        bool
	characteristic    []string
	characteristicSet bool
}

func parseDependentCharacteristic(tok *tokenGenerator) (DependentCharacteristic, error) {
	dc := DependentCharacteristic{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("dependentCharacteristic could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endDependentCharacteristicToken {
			if !dc.formulaSet {
				err = missing(endDependentCharacteristicToken, dc.formula, required{"Formula", dc.formulaSet})
				log.Error("dependentCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			dc.characteristicSet = true
			log.Debug("dependentCharacteristic characteristic successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("dependentCharacteristic could not be parsed", "err", err)
			break forLoop
		} else if !dc.formulaSet {
			dc.formula = tok.current()
			dc.formulaSet = true
			log.Debug("dependentCharacteristic formula successfully parsed")
		} else if !dc.characteristicSet {
			dc.characteristic = append(dc.characteristic, tok.current())
		}

	}
	return dc, err
}
