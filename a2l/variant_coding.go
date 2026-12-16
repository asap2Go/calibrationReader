package a2l

import (
	"errors"

)

type variantCoding struct {
	varCharacteristic []varCharacteristic
	varCriterion      []varCriterion
	varForbiddenComb  []varForbiddenComb
	varNaming         varNaming
	varSeparator      varSeparator
	varSeparatorSet   bool
}

func parseVariantCoding(tok *tokenGenerator) (variantCoding, error) {
	vc := variantCoding{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginVarCharacteristicToken:
			var buf varCharacteristic
			buf, err = parseVarCharacteristic(tok)
			if err != nil {
				log.Error("variantCoding varCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			vc.varCharacteristic = append(vc.varCharacteristic, buf)
			log.Debug("variantCoding varCharacteristic successfully parsed")
		case beginVarCriterionToken:
			var buf varCriterion
			buf, err = parseVarCriterion(tok)
			if err != nil {
				log.Error("variantCoding varCriterion could not be parsed", "err", err)
				break forLoop
			}
			vc.varCriterion = append(vc.varCriterion, buf)
			log.Debug("variantCoding varCriterion successfully parsed")
		case beginVarForbiddenCombToken:
			var buf varForbiddenComb
			buf, err = parseVarForbiddenComb(tok)
			if err != nil {
				log.Error("variantCoding varForbiddenComb could not be parsed", "err", err)
				break forLoop
			}
			vc.varForbiddenComb = append(vc.varForbiddenComb, buf)
			log.Debug("variantCoding varForbiddenComb successfully parsed")
		case varNamingToken:
			vc.varNaming, err = parseVarNaming(tok)
			if err != nil {
				log.Error("variantCoding varNaming could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("variantCoding varNaming successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("variantCoding could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endVariantCodingToken {
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("variantCoding could not be parsed", "err", err)
				break forLoop
			} else if !vc.varSeparatorSet {
				vc.varSeparator, err = parseVarSeparator(tok)
				if err != nil {
					log.Error("variantCoding varSeparator could not be parsed", "err", err)
					break forLoop
				}
				vc.varSeparatorSet = true
				log.Debug("variantCoding varSeparator successfully parsed")
			}
		}
	}
	return vc, err
}
