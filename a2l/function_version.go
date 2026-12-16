package a2l

import (
	"errors"

)

type functionVersion struct {
	versionIdentifier    string
	versionIdentifierSet bool
}

func parseFunctionVersion(tok *tokenGenerator) (functionVersion, error) {
	fv := functionVersion{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("functionVersion could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("functionVersion could not be parsed", "err", err)
	} else if !fv.versionIdentifierSet {
		fv.versionIdentifier = tok.current()
		fv.versionIdentifierSet = true
		log.Debug("functionVersion versionIdentifier successfully parsed")
	}
	return fv, err
}
