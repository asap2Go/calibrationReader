package a2l

import (
	"errors"
)

// arPrototypeOf is AR_PROTOTYPE_OF of a FUNCTION that stands for a
// component prototype: the FUNCTION of its component type.
type arPrototypeOf struct {
	// name is the name of that FUNCTION.
	name    string
	nameSet bool
}

func parseArPrototypeOf(tok *tokenGenerator) (arPrototypeOf, error) {
	apo := arPrototypeOf{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("arPrototypeOf could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("arPrototypeOf could not be parsed", "err", err)
	} else if !apo.nameSet {
		apo.name = tok.current()
		apo.nameSet = true
		log.Debug("arPrototypeOf name successfully parsed")
	}
	return apo, err
}
