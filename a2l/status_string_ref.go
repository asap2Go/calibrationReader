package a2l

import (
	"errors"
)

// StatusStringRef is STATUS_STRING_REF of a COMPU_METHOD: a verbal table
// (COMPU_VTAB or COMPU_VTAB_RANGE) whose texts stand for the internal values
// it covers, such as a code for a sensor that is not connected, before the
// numerical conversion is tried. These values are shown as their text.
type StatusStringRef struct {
	// ConversionTable is the name of the verbal table.
	ConversionTable    string
	ConversionTableSet bool
}

func parseStatusStringRef(tok *tokenGenerator) (StatusStringRef, error) {
	ssr := StatusStringRef{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("statusStringRef could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("statusStringRef could not be parsed", "err", err)
	} else if !ssr.ConversionTableSet {
		ssr.ConversionTable = tok.current()
		ssr.ConversionTableSet = true
		log.Debug("statusStringRef conversionTable successfully parsed")
	}
	return ssr, err
}
