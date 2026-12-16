package a2l

import (
	"errors"

)

type SystemConstant struct {
	Name     string
	NameSet  bool
	Value    string
	ValueSet bool
}

func parseSystemConstant(tok *tokenGenerator) (SystemConstant, error) {
	sc := SystemConstant{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("systemConstant could not be parsed", "name", sc.Name, "err", err)
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("systemConstant could not be parsed", "err", err)
			break forLoop
		} else if !sc.NameSet {
			sc.Name = tok.current()
			sc.NameSet = true
			log.Debug("systemConstant name successfully parsed")
		} else if !sc.ValueSet {
			sc.Value = tok.current()
			sc.ValueSet = true
			log.Debug("systemConstant value successfully parsed")
			break forLoop
		}
	}
	return sc, err
}
