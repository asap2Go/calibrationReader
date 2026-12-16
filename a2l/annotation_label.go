package a2l

import (
	"errors"
)

// annotationLabel is the label or title of the annotation
type annotationLabel struct {
	label    string
	labelSet bool
}

func parseAnnotationLabel(tok *tokenGenerator) (annotationLabel, error) {
	al := annotationLabel{}
	var err error
	tok.next()
	if tok.current() == emptyToken {
		err = errors.New("unexpected end of file")
		log.Error("annotationLabel could not be parsed", "err", err)
	} else if isKeyword(tok.current()) {
		err = errors.New("unexpected token " + tok.current())
		log.Error("annotationLabel could not be parsed", "err", err)
	} else if !al.labelSet {
		al.label = tok.current()
		al.labelSet = true
		log.Debug("annotationLabel label successfully parsed")
	}
	return al, err
}
