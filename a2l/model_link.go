package a2l

import (
	"errors"
)

// modelLink is MODEL_LINK: the name of the object in the software model
// it was generated from, which may differ from its name in the
// description file.
type modelLink struct {
	// modelName is that name.
	modelName    string
	modelNameSet bool
}

func parseModelLink(tok *tokenGenerator) (modelLink, error) {
	ml := modelLink{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("modelLink could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("modelLink could not be parsed", "err", err)
	} else if !ml.modelNameSet {
		ml.modelName = tok.current()
		ml.modelNameSet = true
		log.Debug("modelLink symbolName successfully parsed")
	}
	return ml, err
}
