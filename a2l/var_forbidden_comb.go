package a2l

import (
	"errors"

)

type varForbiddenComb struct {
	criterionName     []string
	criterionNameSet  bool
	criterionValue    []string
	criterionValueSet bool
}

func parseVarForbiddenComb(tok *tokenGenerator) (varForbiddenComb, error) {
	vfc := varForbiddenComb{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("varForbiddenComb could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endVarForbiddenCombToken {
			vfc.criterionNameSet = true
			vfc.criterionValueSet = true
			log.Debug("varForbiddenComb criterionName successfully parsed")
			log.Debug("varForbiddenComb criterionValue successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("varForbiddenComb could not be parsed", "err", err)
			break forLoop
		} else if !vfc.criterionNameSet || !vfc.criterionValueSet {
			vfc.criterionName = append(vfc.criterionName, tok.current())
			if tok.next() != emptyToken {
				vfc.criterionValue = append(vfc.criterionValue, tok.current()) //token is upated in the if condition above
			} else {
				err = errors.New("unexpected end of file")
				log.Error("varForbiddenComb could not be parsed", "err", err)
				break forLoop
			}
		}
	}
	return vfc, err
}
