package a2l

import (
	"errors"
	"strconv"
)

// alignmentInt64 is ALIGNMENT_INT64: inside a record, the address of a 64 bit integer is a
// multiple of AlignmentBorder, which need not be its own size.
type alignmentInt64 struct {
	// AlignmentBorder is the number the address is a multiple of.
	AlignmentBorder    uint16
	AlignmentBorderSet bool
}

func parseAlignmentInt64(tok *tokenGenerator) (alignmentInt64, error) {
	ai64 := alignmentInt64{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("alignmentInt64 could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("alignmentInt64 could not be parsed", "err", err)
	} else if !ai64.AlignmentBorderSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("alignmentInt64 alignmentBorder could not be parsed", "err", err)
		}
		ai64.AlignmentBorder = uint16(buf)
		ai64.AlignmentBorderSet = true
		log.Debug("alignmentInt64 alignmentBorder successfully parsed")
	}
	return ai64, err
}
