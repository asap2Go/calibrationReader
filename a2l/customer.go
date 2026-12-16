package a2l

import (
	"errors"

)

type customer struct {
	customer    string
	customerSet bool
}

func parseCustomer(tok *tokenGenerator) (customer, error) {
	c := customer{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("customer could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("customer could not be parsed", "err", err)
	} else if !c.customerSet {
		c.customer = tok.current()
		c.customerSet = true
		log.Debug("customer customer successfully parsed")
	}
	return c, err
}
