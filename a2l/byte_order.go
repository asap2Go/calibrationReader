package a2l

import (
	"errors"

)

type ByteOrder struct {
	ByteOrder    ByteOrderEnum
	ByteOrderSet bool
}

func parseByteOrder(tok *tokenGenerator) (ByteOrder, error) {
	bo := ByteOrder{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("byteOrder could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("byteOrder could not be parsed", "err", err)
	} else if !bo.ByteOrderSet {
		bo.ByteOrder, err = parseByteOrderEnum(tok)
		if err != nil {
			log.Error("byteOrder byteOrder could not be parsed", "err", err)
		}
		bo.ByteOrderSet = true
		log.Debug("byteOrder byteOrder successfully parsed")
	}
	return bo, err
}
