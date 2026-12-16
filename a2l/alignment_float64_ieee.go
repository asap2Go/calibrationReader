package a2l

import (
	"errors"
	"strconv"
)

// alignmentFloat64Ieee is ALIGNMENT_FLOAT64_IEEE: inside a record, the address of a 64 bit floating point value is a
// multiple of AlignmentBorder, which need not be its own size.
type alignmentFloat64Ieee struct {
	// AlignmentBorder is the number the address is a multiple of.
	AlignmentBorder    uint16
	AlignmentBorderSet bool
}

func parseAlignmentFloat64Ieee(tok *tokenGenerator) (alignmentFloat64Ieee, error) {
	af64 := alignmentFloat64Ieee{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("alignmentFloat64Ieee could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("alignmentFloat64Ieee could not be parsed", "err", err)
	} else if !af64.AlignmentBorderSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("alignmentFloat64Ieee alignmentBorder could not be parsed", "err", err)
		}
		af64.AlignmentBorder = uint16(buf)
		af64.AlignmentBorderSet = true
		log.Debug("alignmentFloat64Ieee alignmentBorder successfully parsed")
	}
	return af64, err
}
