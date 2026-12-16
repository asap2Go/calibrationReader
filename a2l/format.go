package a2l

import (
	"errors"

)

type format struct {
	formatString    string
	formatStringSet bool
}

func parseFormat(tok *tokenGenerator) (format, error) {
	f := format{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("format could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("format could not be parsed", "err", err)
	} else if !f.formatStringSet {
		f.formatString = tok.current()
		f.formatStringSet = true
		log.Debug("format formatString successfully parsed")
	}
	return f, err
}
