package a2l

import (
	"errors"
	"strings"

	"github.com/rs/zerolog/log"
)

type a2ml struct {
	//formatSpecification contains the AML code for description of interface specific description data.
	formatSpecification    string
	formatSpecificationSet bool
}

func parseA2ML(tok *tokenGenerator) (a2ml, error) {
	a2ml := a2ml{}
	var err error
	//the specification is the space separated token sequence; build it in one
	//buffer (string concatenation per token is quadratic in the block size)
	var sb strings.Builder
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Err(err).Msg("a2ml could not be parsed")
			break forLoop
		} else if tok.current() == endA2mlToken {
			a2ml.formatSpecificationSet = true
			break forLoop
		} else if !a2ml.formatSpecificationSet {
			sb.WriteString(spaceToken)
			sb.WriteString(tok.current())
		}
	}
	a2ml.formatSpecification = sb.String()
	return a2ml, err
}
