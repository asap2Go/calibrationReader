package a2l

import (
	"errors"
)

// ecuCalibrationOffset is ECU_CALIBRATION_OFFSET: an offset that is added
// to addresses of calibration objects, for records that hold near pointers
// and for ECUs that carry several data sets of which one is chosen.
type ecuCalibrationOffset struct {
	offset    string
	offsetSet bool
}

func parseEcuCalibrationOffset(tok *tokenGenerator) (ecuCalibrationOffset, error) {
	eco := ecuCalibrationOffset{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("ecuCalibrationOffset could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("ecuCalibrationOffset could not be parsed", "err", err)
	} else if !eco.offsetSet {
		eco.offset = tok.current()
		eco.offsetSet = true
		log.Debug("ecuCalibrationOffset offset successfully parsed")
	}
	return eco, err
}
