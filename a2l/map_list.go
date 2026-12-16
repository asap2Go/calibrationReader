package a2l

import (
	"errors"

)

type MapList struct {
	name    []string
	nameSet bool
}

func parseMapList(tok *tokenGenerator) (MapList, error) {
	l := MapList{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("mapList: could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endMapListToken {
			l.nameSet = true
			log.Debug("mapList name successfully parsed")
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("mapList could not be parsed", "err", err)
			break forLoop
		} else if !l.nameSet {
			l.name = append(l.name, tok.current())
		}
	}
	return l, err
}
