package a2l

import (
	"errors"

)

type addrEpk struct {
	//address contains the Address of the EPROM identifier
	address    string
	addressSet bool
}

func parseAddrEpk(tok *tokenGenerator) (addrEpk, error) {
	ae := addrEpk{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("addrEpk could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("addrEpk could not be parsed", "err", err)
	} else if !ae.addressSet {
		ae.address = tok.current()
		ae.addressSet = true
		log.Debug("addrEpk address successfully parsed")
	}
	return ae, err
}
