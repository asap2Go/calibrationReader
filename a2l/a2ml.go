package a2l

import (
	"errors"
	"strings"
)

type a2ml struct {
	//formatSpecification contains the AML code for description of interface specific description data.
	formatSpecification    string
	formatSpecificationSet bool
}

// parseA2ML takes over the text of the A2ML block. The text is only
// interpreted when it is asked for, see Module.A2ML.
func parseA2ML(tok *tokenGenerator) (a2ml, error) {
	a2ml := a2ml{}
	var err error
	first := tok.index + 1
	//fallback when there is no source text (token lists set by unit tests):
	//the space separated token sequence, built in one buffer
	var sb strings.Builder
forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Error("a2ml could not be parsed", "err", err)
			break forLoop
		} else if tok.current() == endA2mlToken {
			a2ml.formatSpecificationSet = true
			break forLoop
		} else if tokenList != nil {
			sb.WriteString(spaceToken)
			sb.WriteString(tok.current())
		}
	}
	if tokenList == nil && a2ml.formatSpecificationSet {
		//the block as it is written in the file. The tokens are not used: the
		//tokenizer of the A2L splits at whitespace only and drops a word that
		//touches a comment, which loses A2ML code such as "uint;/* id */".
		//A copy, so that the block does not keep the whole file in memory.
		a2ml.formatSpecification = strings.Clone(tokens.src[tokens.spans[first].off:tokens.spans[tok.index].off])
	} else {
		a2ml.formatSpecification = sb.String()
	}
	return a2ml, err
}
