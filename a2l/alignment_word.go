package a2l

import (
	"errors"
	"strconv"

)

// alignmentWord is necessary because in complex objects (maps and axis) the alignment of a value may not coincide with the bitwidth of a value.
// This keyword is used to define the alignment in the case of words.
type alignmentWord struct {
	//AlignmentBorder describes the border at which the value is aligned to, i.e.
	//its memory address must be dividable by the value AlignmentBorder.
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
