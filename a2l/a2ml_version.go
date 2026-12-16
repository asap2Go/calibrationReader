package a2l

import (
	"errors"
	"strconv"
)

// a2mlVersion is A2ML_VERSION: the version of the format in which tools
// store the IF_DATA blocks described by the A2ML block. It changes nothing
// in how the file is read.
type a2mlVersion struct {
	// VersionNo is the version number.
	VersionNo    uint16
	versionNoSet bool
	// UpgradeNo is the upgrade number.
	UpgradeNo    uint16
	upgradeNoSet bool
}

func parseA2MLVersion(tok *tokenGenerator) (a2mlVersion, error) {
	av := a2mlVersion{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("a2mlVersion could not be parsed", "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("a2mlVersion could not be parsed", "err", err)
			break forLoop
		} else if !av.versionNoSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("a2mlVersion versionNo could not be parsed", "err", err)
				break forLoop
			}
			av.VersionNo = uint16(buf)
			av.versionNoSet = true
			log.Debug("a2mlVersion versionNo successfully parsed")
		} else if !av.upgradeNoSet {
			var buf uint64
			buf, err = strconv.ParseUint(tok.current(), 10, 16)
			if err != nil {
				log.Error("a2mlVersion upgradeNo could not be parsed", "err", err)
				break forLoop
			}
			av.UpgradeNo = uint16(buf)
			av.upgradeNoSet = true
			log.Debug("a2mlVersion upgradeNo successfully parsed")
			break forLoop
		}
	}
	return av, err
}
