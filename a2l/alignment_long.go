package a2l

import (
	"errors"
	"strconv"

)

// alignmentLong is necessary because in complex objects (maps and axis) the alignment of a value may not coincide with the bitwidth of a value.
// This keyword is used to define the alignment in the case of longs.
type alignmentLong struct {
	//AlignmentBorder describes the border at which the value is aligned to, i.e.
	//its memory address must be dividable by the value AlignmentBorder.
	AlignmentBorder    uint16
	AlignmentBorderSet bool
}

func parseAlignmentLong(tok *tokenGenerator) (alignmentLong, error) {
	al := alignmentLong{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("alignmentLong could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("alignmentLong could not be parsed", "err", err)
	} else if !al.AlignmentBorderSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("alignmentLong alignmentBorder could not be parsed", "err", err)
		}
		al.AlignmentBorder = uint16(buf)
		al.AlignmentBorderSet = true
		log.Debug("alignmentLong alignmentBorder successfully parsed")
	}
	return al, err
}
