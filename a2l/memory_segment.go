package a2l

import (
	"errors"

)

type memorySegment struct {
	name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	prgType           prgTypeEnum
	prgTypeSet        bool
	memoryType        memoryTypeEnum
	memoryTypeSet     bool
	attribute         attributeEnum
	attributeSet      bool
	address           string
	addressSet        bool
	size              string
	sizeSet           bool
	offset            [5]string
	offsetSet         bool
	ifData            []IfData
}

func parseMemorySegment(tok *tokenGenerator) (memorySegment, error) {
	ms := memorySegment{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("memorySegment ifData could not be parsed", "err", err)
				break forLoop
			}
			ms.ifData = append(ms.ifData, buf)
			log.Debug("memorySegment ifData successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("memorySegment could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endMemorySegmentToken {
				if !ms.offsetSet {
					err = missing(endMemorySegmentToken, ms.name, required{"Name", ms.nameSet}, required{"LongIdentifier", ms.longIdentifierSet}, required{"PrgType", ms.prgTypeSet}, required{"MemoryType", ms.memoryTypeSet}, required{"Attribute", ms.attributeSet}, required{"Address", ms.addressSet}, required{"Size", ms.sizeSet}, required{"Offset", ms.offsetSet})
					log.Error("memorySegment could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) && !(tok.current() == reservedToken && ms.longIdentifierSet && !ms.prgTypeSet) {
				// RESERVED is a keyword elsewhere and a program type here
				err = errors.New("unexpected token " + tok.current())
				log.Error("memorySegment could not be parsed", "err", err)
				break forLoop
			} else if !ms.nameSet {
				ms.name = tok.current()
				ms.nameSet = true
				log.Debug("memorySegment name successfully parsed")
			} else if !ms.longIdentifierSet {
				ms.longIdentifier = tok.current()
				ms.longIdentifierSet = true
				log.Debug("memorySegment longIdentifier successfully parsed")
			} else if !ms.prgTypeSet {
				ms.prgType, err = parsePrgTypeEnum(tok)
				if err != nil {
					log.Error("memorySegment prgType could not be parsed", "err", err)
					break forLoop
				}
				ms.prgTypeSet = true
				log.Debug("memorySegment prgType successfully parsed")
			} else if !ms.memoryTypeSet {
				ms.memoryType, err = parseMemoryTypeEnum(tok)
				if err != nil {
					log.Error("memorySegment memoryType could not be parsed", "err", err)
					break forLoop
				}
				ms.memoryTypeSet = true
				log.Debug("memorySegment memoryType successfully parsed")
			} else if !ms.attributeSet {
				ms.attribute, err = parseAttributeEnum(tok)
				if err != nil {
					log.Error("memorySegment attribute could not be parsed", "err", err)
					break forLoop
				}
				ms.attributeSet = true
				log.Debug("memorySegment address successfully parsed")
			} else if !ms.addressSet {
				ms.address = tok.current()
				ms.addressSet = true
			} else if !ms.sizeSet {
				ms.size = tok.current()
				ms.sizeSet = true
			} else if !ms.offsetSet {
				for i := 0; i < 5; i++ {
					ms.offset[i] = tok.current()
				}
				ms.offsetSet = true
			}
		}
	}
	return ms, err
}
