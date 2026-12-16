package a2l

import (
	"errors"
	"strconv"
)

// ecuAddressExtension is ECU_ADDRESS_EXTENSION: a number that the
// calibration interface (CCP, XCP, ...) needs besides the address, for
// example to tell the address spaces of several processors apart.
type ecuAddressExtension struct {
	extension    int16
	extensionSet bool
}

func parseECUAddressExtension(tok *tokenGenerator) (ecuAddressExtension, error) {
	eae := ecuAddressExtension{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("ecuAddressExtension could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("ecuAddressExtension could not be parsed", "err", err)
	} else if !eae.extensionSet {
		var buf int64
		buf, err = strconv.ParseInt(tok.current(), 10, 16)
		if err != nil {
			log.Error("ecuAddressExtension extension could not be parsed", "err", err)
		}
		eae.extension = int16(buf)
		eae.extensionSet = true
		log.Debug("ecuAddressExtension extension successfully parsed")
	}
	return eae, err
}
