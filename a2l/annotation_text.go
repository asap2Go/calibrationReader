package a2l

import (
	"errors"
)

// annotationText is the ANNOTATION_TEXT of an annotation: its text, one
// string per line.
type annotationText struct {
	annotationText    string
	annotationTextSet bool
}

func parseAnnotationText(tok *tokenGenerator) (annotationText, error) {
	at := annotationText{}
	var err error
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("annotationText could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endAnnotationTextToken {
			at.annotationTextSet = true
			break forLoop
		} else if isKeyword(tok.current()) {
			err = errors.New("unexpected token " + tok.current())
			log.Error("annotationText could not be parsed", "err", err)
			break forLoop
		} else if !at.annotationTextSet {
			at.annotationText = at.annotationText + spaceToken + tok.current()
		}
	}
	return at, err
}
