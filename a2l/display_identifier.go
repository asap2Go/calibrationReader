package a2l

import (
	"errors"

)

type DisplayIdentifier struct {
	displayName    string
	displayNameSet bool
}

func parseDisplayIdentifier(tok *tokenGenerator) (DisplayIdentifier, error) {
	di := DisplayIdentifier{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("displayIdentifier could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("displayIdentifier could not be parsed", "err", err)
	} else if !di.displayNameSet {
		di.displayName = tok.current()
		di.displayNameSet = true
		log.Debug("displayIdentifier displayName successfully parsed")
	}
	return di, err
}
