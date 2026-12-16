package a2l

import (
	"errors"
)

// bitMask is BIT_MASK: only the bits set in the mask belong to the value,
// which is shifted right by the number of zero bits below the lowest bit
// of the mask. With BIT_OPERATION the shift of that keyword applies
// instead.
type bitMask struct {
	mask    string //uint32
	maskSet bool
}

func parseBitMask(tok *tokenGenerator) (bitMask, error) {
	bm := bitMask{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("bitMask could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("bitMask could not be parsed", "err", err)
	} else if !bm.maskSet {
		bm.mask = tok.current()
		bm.maskSet = true
		log.Debug("bitMask mask successfully parsed")
	}
	return bm, err
}
