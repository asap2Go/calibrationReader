package a2l

import (
	"errors"
	"strconv"
)

// arraySize is ARRAY_SIZE of a MEASUREMENT: the measurement is an array
// of that many values. MATRIX_DIM says the same and more.
type arraySize struct {
	//Number of measurement values included in respective measurement object.
	number    uint16
	numberSet bool
}

func parseArraySize(tok *tokenGenerator) (arraySize, error) {
	as := arraySize{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("arraySize could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("arraySize could not be parsed", "err", err)
	} else if !as.numberSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("arraySize number could not be parsed", "err", err)
		}
		as.number = uint16(buf)
		as.numberSet = true
		log.Debug("arraySize number successfully parsed")
	}
	return as, err
}
