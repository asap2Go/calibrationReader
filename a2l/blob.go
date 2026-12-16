package a2l

import (
	"errors"
	"strconv"

)

// Specification of a binary blob object which has no further semantic interpretation in the MCD system.
// It is just an array of bytes without a conversion method or special record layout.
type blob struct {
	name                string
	nameSet             bool
	longIdentifier      string
	longIdentifierSet   bool
	address             string //uint32
	addressSet          bool
	size                uint32
	sizeSet             bool
	addressType         AddrTypeEnum
	addressTypeSet      bool
	annotation          []annotation
	calibrationAccess   calibrationAccessEnum
	displayIdentifier   DisplayIdentifier
	ecuAddressExtension ecuAddressExtension
	IfData              []IfData
	maxRefresh          MaxRefresh
	modelLink           modelLink
	symbolLink          symbolLink
}

func parseBlob(tok *tokenGenerator) (blob, error) {
	b := blob{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAnnotationToken:
			var buf annotation
			buf, err = parseAnnotation(tok)
			if err != nil {
				log.Error("blob annotation could not be parsed", "err", err)
				break forLoop
			}
			b.annotation = append(b.annotation, buf)
			log.Debug("blob annotation successfully parsed")
		case addressTypeToken:
			tok.next()
			b.addressType, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("blob addressType could not be parsed", "err", err)
				break forLoop
			}
			b.addressTypeSet = true
			log.Debug("blob addressType successfully parsed")
		case calibrationAccessToken:
			b.calibrationAccess, err = parseCalibrationAccessEnum(tok)
			if err != nil {
				log.Error("blob calibrationAccess could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("blob calibrationAccess successfully parsed")
		case displayIdentifierToken:
			b.displayIdentifier, err = parseDisplayIdentifier(tok)
			if err != nil {
				log.Error("blob displayIdentifier could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("blob displayIdentifier successfully parsed")
		case ecuAddressExtensionToken:
			b.ecuAddressExtension, err = parseECUAddressExtension(tok)
			if err != nil {
				log.Error("blob ecuAddressExtension could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("blob ecuAddressExtension successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("blob IfData could not be parsed", "err", err)
				break forLoop
			}
			b.IfData = append(b.IfData, buf)
			log.Debug("blob IfData successfully parsed")
		case maxRefreshToken:
			b.maxRefresh, err = parseMaxRefresh(tok)
			if err != nil {
				log.Error("blob maxRefresh could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("blob maxRefresh successfully parsed")
		case modelLinkToken:
			b.modelLink, err = parseModelLink(tok)
			if err != nil {
				log.Error("blob modelLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("blob modelLink successfully parsed")
		case symbolLinkToken:
			b.symbolLink, err = parseSymbolLink(tok)
			if err != nil {
				log.Error("blob symbolLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("blob symbolLink successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("blob could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endBlobToken {
				if !b.sizeSet {
					err = missing(endBlobToken, b.name, required{"Name", b.nameSet}, required{"LongIdentifier", b.longIdentifierSet}, required{"Address", b.addressSet}, required{"Size", b.sizeSet})
					log.Error("blob could not be parsed", "err", err)
					break forLoop
				}
				if !b.addressTypeSet {
					b.addressType = DIRECT
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("blob could not be parsed", "err", err)
				break forLoop
			} else if !b.nameSet {
				b.name = tok.current()
				b.nameSet = true
			} else if !b.longIdentifierSet {
				b.longIdentifier = tok.current()
				b.longIdentifierSet = true
			} else if !b.addressSet {
				b.address = tok.current()
				b.addressSet = true
			} else if !b.sizeSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 32)
				if err != nil {
					log.Error("blob size could not be parsed", "err", err)
					break forLoop
				}
				b.size = uint32(buf)
				b.sizeSet = true
				log.Debug("blob size successfully parsed")
			}
		}
	}
	return b, err
}
