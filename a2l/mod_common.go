package a2l

import (
	"errors"

)

type modCommon struct {
	comment              string
	commentSet           bool
	AlignmentByte        alignmentByte
	AlignmentFloat16Ieee alignmentFloat16Ieee
	AlignmentFloat32Ieee alignmentFloat32Ieee
	AlignmentFloat64Ieee alignmentFloat64Ieee
	AlignmentInt64       alignmentInt64
	AlignmentLong        alignmentLong
	AlignmentWord        alignmentWord
	ByteOrder            ByteOrder
	dataSize             dataSize
	deposit              deposit
}

func parseModCommon(tok *tokenGenerator) (modCommon, error) {
	mc := modCommon{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case alignmentByteToken:
			mc.AlignmentByte, err = parseAlignmentByte(tok)
			if err != nil {
				log.Error("modCommon alignmentByte could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon alignmentByte successfully parsed")
		case alignmentFloat16IeeeToken:
			mc.AlignmentFloat16Ieee, err = parseAlignmentFloat16Ieee(tok)
			if err != nil {
				log.Error("modCommon alignmentFloat16Ieee could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon alignmentFloat16Ieee successfully parsed")
		case alignmentFloat32IeeeToken:
			mc.AlignmentFloat32Ieee, err = parseAlignmentFloat32Ieee(tok)
			if err != nil {
				log.Error("modCommon alignmentFloat32Ieee could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon alignmentFloat32Ieee successfully parsed")
		case alignmentFloat64IeeeToken:
			mc.AlignmentFloat64Ieee, err = parseAlignmentFloat64Ieee(tok)
			if err != nil {
				log.Error("modCommon alignmentFloat64Ieee could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon alignmentFloat64Ieee successfully parsed")
		case alignmentInt64Token:
			mc.AlignmentInt64, err = parseAlignmentInt64(tok)
			if err != nil {
				log.Error("modCommon alignmentInt64 could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon alignmentInt64 successfully parsed")
		case alignmentLongToken:
			mc.AlignmentLong, err = parseAlignmentLong(tok)
			if err != nil {
				log.Error("modCommon alignmentLong could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon alignmentLong successfully parsed")
		case alignmentWordToken:
			mc.AlignmentWord, err = parseAlignmentWord(tok)
			if err != nil {
				log.Error("modCommon alignmentWord could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon alignmentWord successfully parsed")
		case byteOrderToken:
			mc.ByteOrder, err = parseByteOrder(tok)
			if err != nil {
				log.Error("modCommon byteOrder could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon byteOrder successfully parsed")
		case dataSizeToken:
			mc.dataSize, err = parseDataSize(tok)
			if err != nil {
				log.Error("modCommon dataSize could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon dataSize successfully parsed")
		case depositToken:
			mc.deposit, err = parseDeposit(tok)
			if err != nil {
				log.Error("modCommon deposit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("modCommon deposit successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("modCommon could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endModCommonToken {
				if !mc.commentSet {
					err = missing(endModCommonToken, mc.comment, required{"Comment", mc.commentSet})
					log.Error("modCommon could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("modCommon could not be parsed", "err", err)
				break forLoop
			} else if !mc.commentSet {
				mc.comment = tok.current()
				mc.commentSet = true
				log.Debug("modCommon comment successfully parsed")
			}
		}
	}
	return mc, err
}
