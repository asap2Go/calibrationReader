package a2l

import (
	"errors"

)

type varCharacteristic struct {
	name                  string
	nameSet               bool
	identCriterionName    []string
	identCriterionNameSet bool
	varAddress            []varAddress
}

func parseVarCharacteristic(tok *tokenGenerator) (varCharacteristic, error) {
	vc := varCharacteristic{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginVarAddressToken:
			var buf varAddress
			buf, err = parseVarAddress(tok)
			if err != nil {
				log.Error("varCharacteristic varAddress could not be parsed", "err", err)
				break forLoop
			}
			vc.varAddress = append(vc.varAddress, buf)
			log.Debug("varCharacteristic varAddress successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("varCharacteristic could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endVarCharacteristicToken {
				if !vc.nameSet {
					err = missing(endVarCharacteristicToken, vc.name, required{"Name", vc.nameSet})
					log.Error("varCharacteristic could not be parsed", "err", err)
					break forLoop
				}
				vc.identCriterionNameSet = true
				log.Debug("varCharacteristic identCriterionName successfully parsed")
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("varCharacteristic could not be parsed", "err", err)
				break forLoop
			} else if !vc.nameSet {
				vc.name = tok.current()
				vc.nameSet = true
				log.Debug("varCharacteristic name successfully parsed")
			} else if !vc.identCriterionNameSet {
				vc.identCriterionName = append(vc.identCriterionName, tok.current())
			}
		}
	}
	return vc, err
}
