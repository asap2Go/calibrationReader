package a2l

import (
	"errors"
	"strconv"

)

type dataSize struct {
	size    uint16
	sizeSet bool
}

func parseDataSize(tok *tokenGenerator) (dataSize, error) {
	ds := dataSize{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("dataSize could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("dataSize could not be parsed", "err", err)
	} else if !ds.sizeSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("dataSize size could not be parsed", "err", err)
		}
		ds.size = uint16(buf)
		ds.sizeSet = true
		log.Debug("dataSize size successfully parsed")
	}
	return ds, err
}
