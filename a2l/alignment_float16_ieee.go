package a2l

import (
	"errors"
	"strconv"
)

// alignmentFloat16Ieee is ALIGNMENT_FLOAT16_IEEE: inside a record, the address of a 16 bit floating point value is a
// multiple of AlignmentBorder, which need not be its own size.
type alignmentFloat16Ieee struct {
	// AlignmentBorder is the number the address is a multiple of.
	AlignmentBorder    uint16
	AlignmentBorderSet bool
}

func parseAlignmentFloat16Ieee(tok *tokenGenerator) (alignmentFloat16Ieee, error) {
	af16 := alignmentFloat16Ieee{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("alignmentFloat16Ieee could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("alignmentFloat16Ieee could not be parsed", "err", err)
	} else if !af16.AlignmentBorderSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("alignmentFloat16Ieee alignmentBorder could not be parsed", "err", err)
		}
		af16.AlignmentBorder = uint16(buf)
		af16.AlignmentBorderSet = true
		log.Debug("alignmentFloat16Ieee alignmentBorder successfully parsed")
	}
	return af16, err
}
