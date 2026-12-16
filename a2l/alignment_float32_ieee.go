package a2l

import (
	"errors"
	"strconv"
)

// alignmentFloat32Ieee is ALIGNMENT_FLOAT32_IEEE: inside a record, the address of a 32 bit floating point value is a
// multiple of AlignmentBorder, which need not be its own size.
type alignmentFloat32Ieee struct {
	// AlignmentBorder is the number the address is a multiple of.
	AlignmentBorder    uint16
	AlignmentBorderSet bool
}

func parseAlignmentFloat32Ieee(tok *tokenGenerator) (alignmentFloat32Ieee, error) {
	af32 := alignmentFloat32Ieee{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("alignmentFloat32Ieee could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("alignmentFloat32Ieee could not be parsed", "err", err)
	} else if !af32.AlignmentBorderSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("alignmentFloat32Ieee alignmentBorder could not be parsed", "err", err)
		}
		af32.AlignmentBorder = uint16(buf)
		af32.AlignmentBorderSet = true
		log.Debug("alignmentFloat32Ieee alignmentBorder successfully parsed")
	}
	return af32, err
}
