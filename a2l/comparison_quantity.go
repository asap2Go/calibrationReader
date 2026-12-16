package a2l

import (
	"errors"

)

type comparisonQuantity struct {
	name    string
	nameSet bool
}

func parseComparisonQuantity(tok *tokenGenerator) (comparisonQuantity, error) {
	cq := comparisonQuantity{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("comparisonQuantity name could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("comparisonQuantity name could not be parsed", "err", err)
	} else if !cq.nameSet {
		cq.name = tok.current()
		cq.nameSet = true
		log.Debug("comparisonQuantity name successfully parsed")
	}
	return cq, err
}
