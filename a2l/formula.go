package a2l

import (
	"errors"

)

type Formula struct {
	fx         []string
	fxSet      bool
	formulaInv formulaInv
}

func parseFormula(tok *tokenGenerator) (Formula, error) {
	f := Formula{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case formulaInvToken:
			f.formulaInv, err = parseFormulaInv(tok)
			if err != nil {
				log.Error("formula formulaInv could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("formula formulaInv successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("formula could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endFormulaToken {
				if len(f.fx) == 0 {
					err = missing(endFormulaToken, "", required{"f(x)", false})
					log.Error("formula could not be parsed", "err", err)
					break forLoop
				}
				f.fxSet = true
				log.Debug("formula fx successfully parsed")
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("formula could not be parsed", "err", err)
				break forLoop
			} else if !f.fxSet {
				f.fx = append(f.fx, tok.current())
			}
		}
	}
	return f, err
}
