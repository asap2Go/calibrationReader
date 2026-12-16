package a2l

import (
	"errors"
	"strconv"
)

// alignmentLong is ALIGNMENT_LONG: inside a record, the address of a value of four bytes is a
// multiple of AlignmentBorder, which need not be its own size.
type alignmentLong struct {
	// AlignmentBorder is the number the address is a multiple of.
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
