package a2l

import (
	"errors"
	"strconv"

)

type typeDefBlob struct {
	name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	size              uint32
	sizeSet           bool
	addressType       AddrTypeEnum
}

func parseTypeDefBlob(tok *tokenGenerator) (typeDefBlob, error) {
	tdb := typeDefBlob{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case addressTypeToken:
			tok.next()
			tdb.addressType, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("typeDefBlob addressType could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("typeDefBlob addressType successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("typeDefBlob could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endTypeDefBlobToken {
				if !tdb.sizeSet {
					err = missing(endTypeDefBlobToken, tdb.name, required{"Name", tdb.nameSet}, required{"LongIdentifier", tdb.longIdentifierSet}, required{"Size", tdb.sizeSet})
					log.Error("typeDefBlob could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("typeDefBlob could not be parsed", "err", err)
				break forLoop
			} else if !tdb.nameSet {
				tdb.name = tok.current()
				tdb.nameSet = true
				log.Debug("typeDefBlob name successfully parsed")
			} else if !tdb.longIdentifierSet {
				tdb.longIdentifier = tok.current()
				tdb.longIdentifierSet = true
				log.Debug("typeDefBlob longIdentifier successfully parsed")
			} else if !tdb.sizeSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 32)
				if err != nil {
					log.Error("typeDefBlob size could not be parsed", "err", err)
					break forLoop
				}
				tdb.size = uint32(buf)
				tdb.sizeSet = true
				log.Debug("typeDefBlob size successfully parsed")
			}
		}
	}
	return tdb, err
}
