package a2l

import (
	"errors"

)

type version struct {
	versionIdentifier    string
	versionIdentifierSet bool
}

func parseVersion(tok *tokenGenerator) (version, error) {
	v := version{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("version could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("version could not be parsed", "err", err)
	} else if !v.versionIdentifierSet {
		v.versionIdentifier = tok.current()
		v.versionIdentifierSet = true
		log.Debug("version versionIdentifier successfully parsed")
	}
	return v, err
}
