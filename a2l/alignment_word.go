package a2l

import (
	"errors"
	"strconv"
)

// alignmentWord is ALIGNMENT_WORD: inside a record, the address of a value of two bytes is a
// multiple of AlignmentBorder, which need not be its own size.
type alignmentWord struct {
	// AlignmentBorder is the number the address is a multiple of.
	AlignmentBorder    uint16
	AlignmentBorderSet bool
}

func parseAlignmentWord(tok *tokenGenerator) (alignmentWord, error) {
	aw := alignmentWord{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("alignmentWord could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("alignmentWord could not be parsed", "err", err)
	} else if !aw.AlignmentBorderSet {
		var buf uint64
		buf, err = strconv.ParseUint(tok.current(), 10, 16)
		if err != nil {
			log.Error("alignmentWord alignmentBorder could not be parsed", "err", err)
		}
		aw.AlignmentBorder = uint16(buf)
		aw.AlignmentBorderSet = true
		log.Debug("alignmentWord alignmentBorder successfully parsed")
	}
	return aw, err
}
