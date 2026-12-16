package a2l

import (
	"errors"
	"strconv"
)

// asap2Version is ASAP2_VERSION: the version of the standard the file
// follows, as version and upgrade number (1 71 for 1.7.1). Every file
// starts with it.
type asap2Version struct {
	versionNo    uint16
	versionNoSet bool
	upgradeNo    uint16
	upgradeNoSet bool
}

func parseASAP2Version(tok *tokenGenerator) (asap2Version, error) {
	av := asap2Version{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("asap2Version could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("asap2Version could not be parsed", "err", err)
			break forLoop
		} else if !av.versionNoSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("asap2Version versionNo could not be parsed", "err", err)
				break forLoop
			}
			av.versionNo = uint16(buf)
			av.versionNoSet = true
			log.Debug("asap2Version versionNo successfully parsed")
		} else if !av.upgradeNoSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("asap2Version upgradeNo could not be parsed", "err", err)
				break forLoop
			}
			av.upgradeNo = uint16(buf)
			av.upgradeNoSet = true
			log.Debug("asap2Version upgradeNo successfully parsed")
			break forLoop
		}
	}
	return av, err
}
