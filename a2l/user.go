package a2l

import (
	"errors"

)

type user struct {
	userName    string
	userNameSet bool
}

func parseUser(tok *tokenGenerator) (user, error) {
	u := user{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("user could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("user could not be parsed", "err", err)
	} else if !u.userNameSet {
		u.userName = tok.current()
		u.userNameSet = true
		log.Debug("user userName successfully parsed")
	}

	return u, err
}
