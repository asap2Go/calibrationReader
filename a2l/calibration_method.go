package a2l

import (
	"errors"
	"strconv"

)

type calibrationMethod struct {
	method            string
	methodSet         bool
	version           uint32
	versionSet        bool
	calibrationHandle []calibrationHandle
}

func parseCalibrationMethod(tok *tokenGenerator) (calibrationMethod, error) {
	cm := calibrationMethod{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginCalibrationHandleToken:
			var buf calibrationHandle
			buf, err = parseCalibrationHandle(tok)
			if err != nil {
				log.Error("calibrationMethod calibrationHandle could not be parsed", "err", err)
				break forLoop
			}
			cm.calibrationHandle = append(cm.calibrationHandle, buf)
			log.Debug("calibrationMethod calibrationHandle successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("calibrationMethod could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endCalibrationMethodToken {
				if !cm.versionSet {
					err = missing(endCalibrationMethodToken, cm.method, required{"Method", cm.methodSet}, required{"Version", cm.versionSet})
					log.Error("calibrationMethod could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("calibrationMethod could not be parsed", "err", err)
				break forLoop
			} else if !cm.methodSet {
				cm.method = tok.current()
				cm.methodSet = true
				log.Debug("calibrationMethod method successfully parsed")
			} else if !cm.versionSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 32)
				if err != nil {
					log.Error("calibrationMethod version could not be parsed", "err", err)
					break forLoop
				}
				cm.version = uint32(buf)
				cm.versionSet = true
				log.Debug("calibrationMethod version successfully parsed")
			}
		}
	}
	return cm, err
}
