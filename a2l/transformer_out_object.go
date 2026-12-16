package a2l

import (
	"errors"

)

type transformerOutObject struct {
	identifier    []string
	identifierSet bool
}

func parseTransformerOutObject(tok *tokenGenerator) (transformerOutObject, error) {
	tio := transformerOutObject{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("transformerOutObject could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endTransformerOutObjectsToken {
			tio.identifierSet = true
			log.Debug("transformerOutObject identifier successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("transformerOutObject could not be parsed", "err", err)
			break forLoop
		} else if !tio.identifierSet {
			tio.identifier = append(tio.identifier, tok.current())
		}
	}
	return tio, err
}
