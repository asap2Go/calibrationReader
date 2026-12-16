package a2l

import (
	"errors"
	"strconv"

)

type typeDefStructure struct {
	name               string
	nameSet            bool
	longIdentifier     string
	longIdentifierSet  bool
	size               uint32
	sizeSet            bool
	addressType        AddrTypeEnum
	consistentExchange consistentExchangeKeyword
	structureComponent []structureComponent
	symbolTypeLink     symbolTypeLink
}

func parseTypeDefStructure(tok *tokenGenerator) (typeDefStructure, error) {
	tds := typeDefStructure{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case addressTypeToken:
			tok.next()
			tds.addressType, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("typeDefStructure addressType could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefStructure addressType successfully parsed")
		case consistentExchangeToken:
			tds.consistentExchange, err = parseConsistentExchangeKeyword(tok)
			if err != nil {
				log.Error("typeDefStructure consistentExchange could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefStructure consistentExchange successfully parsed")
		case beginStructureComponentToken:
			var buf structureComponent
			buf, err = parseStructureComponent(tok)
			if err != nil {
				log.Error("typeDefStructure structureComponent could not be parsed", "err", err)
				break forLoop
			}
			tds.structureComponent = append(tds.structureComponent, buf)
			log.Debug("typeDefStructure typeDefStructure successfully parsed")
		case symbolTypeLinkToken:
			tds.symbolTypeLink, err = parseSymbolTypeLink(tok)
			if err != nil {
				log.Error("typeDefStructure symbolTypeLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefStructure symbolTypeLink successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("typeDefStructure could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endTypeDefStructureToken {
				if !tds.sizeSet {
					err = missing(endTypeDefStructureToken, tds.name, required{"Name", tds.nameSet}, required{"LongIdentifier", tds.longIdentifierSet}, required{"Size", tds.sizeSet})
					log.Error("typeDefStructure could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("typeDefStructure could not be parsed", "err", err)
				break forLoop
			} else if !tds.nameSet {
				tds.name = tok.current()
				tds.nameSet = true
				log.Debug("typeDefStructure name successfully parsed")
			} else if !tds.longIdentifierSet {
				tds.longIdentifier = tok.current()
				tds.longIdentifierSet = true
				log.Debug("typeDefStructure typeDefName successfully parsed")
			} else if !tds.sizeSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 32)
				if err != nil {
					log.Error("typeDefStructure address could not be parsed", "err", err)
					break forLoop
				}
				tds.size = uint32(buf)
				tds.sizeSet = true
				log.Debug("typeDefStructure address successfully parsed")
			}
		}
	}
	return tds, err
}
