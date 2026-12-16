package a2l

import (
	"errors"

)

type structureComponent struct {
	name             string
	nameSet          bool
	typeDefName      string
	typeDefNameSet   bool
	addressOffset    string //uint32
	addressOffsetSet bool
	addressType      AddrTypeEnum
	layout           layout
	matrixDim        MatrixDim
	symbolTypeLink   symbolTypeLink
}

func parseStructureComponent(tok *tokenGenerator) (structureComponent, error) {
	sc := structureComponent{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case addressTypeToken:
			tok.next()
			sc.addressType, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("structureComponent addressType could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("structureComponent addressType successfully parsed")
		case layoutToken:
			sc.layout, err = parseLayout(tok)
			if err != nil {
				log.Error("structureComponent layout could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("structureComponent layout successfully parsed")
		case matrixDimToken:
			sc.matrixDim, err = parseMatrixDim(tok)
			if err != nil {
				log.Error("structureComponent matrixDim could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("structureComponent matrixDim successfully parsed")
		case symbolTypeLinkToken:
			sc.symbolTypeLink, err = parseSymbolTypeLink(tok)
			if err != nil {
				log.Error("typeDefStructure symbolTypeLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefStructure symbolTypeLink successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("structureComponent could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endStructureComponentToken {
				if !sc.addressOffsetSet {
					err = missing(endStructureComponentToken, sc.name, required{"Name", sc.nameSet}, required{"TypeDefName", sc.typeDefNameSet}, required{"AddressOffset", sc.addressOffsetSet})
					log.Error("structureComponent could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("structureComponent could not be parsed", "err", err)
				break forLoop
			} else if !sc.nameSet {
				sc.name = tok.current()
				sc.nameSet = true
				log.Debug("structureComponent name successfully parsed")
			} else if !sc.typeDefNameSet {
				sc.typeDefName = tok.current()
				sc.typeDefNameSet = true
				log.Debug("structureComponent typeDefName successfully parsed")
			} else if !sc.addressOffsetSet {
				sc.addressOffset = tok.current()
				sc.addressOffsetSet = true
				log.Debug("structureComponent address successfully parsed")
			}
		}
	}
	return sc, err
}
