package a2l

import (
	"errors"
)

// bitOperation is BIT_OPERATION of a MEASUREMENT: after BIT_MASK the
// value is shifted left or right and may have its sign extended.
type bitOperation struct {
	// leftShift is the number of bits to shift left.
	leftShift LeftShift
	// rightShift is the number of bits to shift right.
	rightShift RightShift
	// signExtend copies the highest bit of the masked value to all bits above
	// it, so that the value keeps its sign.
	signExtend SignExtendKeyword
}

func parseBitOperation(tok *tokenGenerator) (bitOperation, error) {
	bo := bitOperation{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case leftShiftToken:
			bo.leftShift, err = parseLeftShift(tok)
			if err != nil {
				log.Error("bitOperation leftShift could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("bitOperation leftShift successfully parsed")
		case rightShiftToken:
			bo.rightShift, err = parseRightShift(tok)
			if err != nil {
				log.Error("bitOperation rightShift could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("bitOperation rightShift successfully parsed")
		case signExtendToken:
			bo.signExtend, err = parseSignExtend(tok)
			if err != nil {
				log.Error("bitOperation signExtend could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("bitOperation signExtend successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("bitOperation could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endBitOperationToken {
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("bitOperation could not be parsed", "err", err)
			}
		}
	}
	return bo, err
}
