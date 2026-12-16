package a2l

import (
	"errors"
)

// arPrototypeOf usage shall not lead to circular dependencies between functions and prototypes.
// arPrototypeOf shall not reference to the FUNCTION where it is stated.
type arPrototypeOf struct {
	//Name of the FUNCTION which describes the "SwComponentType" from which "SwComponentPrototype" is derived.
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
