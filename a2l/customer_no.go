package a2l

import (
	"errors"

)

type customerNo struct {
	number    string
	numberSet bool
}

func parseCustomerNo(tok *tokenGenerator) (customerNo, error) {
	cn := customerNo{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("customerNo could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("customerNo could not be parsed", "err", err)
	} else if !cn.numberSet {
		cn.number = tok.current()
		cn.numberSet = true
		log.Debug("customerNo number successfully parsed")
	}
	return cn, err
}
