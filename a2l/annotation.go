package a2l

import (
	"errors"
)

// annotation may represent a voluminous description.
// Its purpose is to be e.g. an application note which explains the function of an identifier for the calibration engineer.
type annotation struct {
	annotationLabel  annotationLabel
	annotationOrigin annotationOrigin
	annotationText   []annotationText
}

func parseAnnotation(tok *tokenGenerator) (annotation, error) {
	an := annotation{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case annotationLabelToken:
			an.annotationLabel, err = parseAnnotationLabel(tok)
			if err != nil {
				log.Error("annotation annotationLabel could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("annotation annotationLabel successfully parsed")
		case annotationOriginToken:
			an.annotationOrigin, err = parseAnnotationOrigin(tok)
			if err != nil {
				log.Error("annotation annotationOrigin could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("annotation annotationOrigin successfully parsed")
		case beginAnnotationTextToken:
			var buf annotationText
			buf, err = parseAnnotationText(tok)
			if err != nil {
				log.Error("annotation annotationText could not be parsed", "err", err)
				break forLoop
			}
			an.annotationText = append(an.annotationText, buf)
			log.Debug("annotation annotationText successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("annotation could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endAnnotationToken {
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("annotation could not be parsed", "err", err)
				break forLoop
			}
		}
	}
	return an, err
}
