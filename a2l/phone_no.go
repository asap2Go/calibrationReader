package a2l

import (
	"errors"

)

type phoneNo struct {
	telnum    string
	telnumSet bool
}

func parsePhoneNo(tok *tokenGenerator) (phoneNo, error) {
	pn := phoneNo{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("phoneNo could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("phoneNo could not be parsed", "err", err)
	} else if !pn.telnumSet {
		pn.telnum = tok.current()
		pn.telnumSet = true
		log.Debug("phoneNo telnum successfully parsed")
	}
	return pn, err
}
