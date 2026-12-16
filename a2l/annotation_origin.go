package a2l

import (
	"errors"

)

//annotationOrigin specifies the creator or creating system of the annotation
type annotationOrigin struct {
	origin    string
	originSet bool
}

func parseAnnotationOrigin(tok *tokenGenerator) (annotationOrigin, error) {
	ao := annotationOrigin{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("annotationOrigin could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("annotationOrigin could not be parsed", "err", err)
	} else if !ao.originSet {
		ao.origin = tok.current()
		ao.originSet = true
		log.Debug("annotationOrigin origin successfully parsed")
	}
	return ao, err
}
