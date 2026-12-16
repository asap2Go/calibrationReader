package a2l

import (
	"errors"
	"strconv"

)

type noOfInterfaces struct {
	num    uint16
	numSet bool
}

func parseNoOfInterfaces(tok *tokenGenerator) (noOfInterfaces, error) {
	noi := noOfInterfaces{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("noOfInterfaces could not be parsed: unexpected end of file", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("noOfInterfaces could not be parsed", "err", err)
	} else if !noi.numSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("attribute num could not be parsed", "err", err)
		}
		noi.num = uint16(buf)
		noi.numSet = true
		log.Debug("noOfInterfaces num successfully parsed")
	}
	return noi, err
}
