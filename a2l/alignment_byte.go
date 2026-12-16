package a2l

import (
	"errors"
	"strconv"
)

// alignmentByte is ALIGNMENT_BYTE: inside a record, the address of a value of one byte is a
// multiple of AlignmentBorder, which need not be its own size.
type alignmentByte struct {
	// AlignmentBorder is the number the address is a multiple of.
	AlignmentBorder    uint16
	AlignmentBorderSet bool
}

func parseAlignmentByte(tok *tokenGenerator) (alignmentByte, error) {
	ab := alignmentByte{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("alignmentByte could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("alignmentByte could not be parsed", "err", err)
	} else if !ab.AlignmentBorderSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("alignmentByte alignmentBorder could not be parsed", "err", err)
		}
		ab.AlignmentBorder = uint16(buf)
		ab.AlignmentBorderSet = true
		log.Debug("alignmentByte alignmentBorder successfully parsed")
	}
	return ab, err
}
