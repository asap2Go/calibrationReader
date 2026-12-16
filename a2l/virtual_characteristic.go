package a2l

import (
	"errors"

)

type VirtualCharacteristic struct {
	formula           string
	formulaSet        bool
	characteristic    []string
	characteristicSet bool
}

func parseVirtualCharacteristic(tok *tokenGenerator) (VirtualCharacteristic, error) {
	vc := VirtualCharacteristic{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("virtualCharacteristic could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endVirtualCharacteristicToken {
			if !vc.formulaSet {
				err = missing(endVirtualCharacteristicToken, vc.formula, required{"Formula", vc.formulaSet})
				log.Error("virtualCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			vc.characteristicSet = true
			log.Debug("virtualCharacteristic characteristic successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("virtualCharacteristic could not be parsed", "err", err)
			break forLoop
		} else if !vc.formulaSet {
			vc.formula = tok.current()
			vc.formulaSet = true
			log.Debug("virtualCharacteristic formula successfully parsed")
		} else if !vc.characteristicSet {
			vc.characteristic = append(vc.characteristic, tok.current())
		}
	}
	return vc, err
}
