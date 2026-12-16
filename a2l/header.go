package a2l

import (
	"errors"

)

type header struct {
	comment    string
	commentSet bool
	projectNo  projectNo
	version    version
}

func parseHeader(tok *tokenGenerator) (header, error) {
	h := header{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case projectNoToken:
			h.projectNo, err = parseProjectNo(tok)
			if err != nil {
				log.Error("header projectNo could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("header projectNo successfully parsed")
		case versionToken:
			h.version, err = parseVersion(tok)
			if err != nil {
				log.Error("header version could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("header version successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("header could not be parsed: unexpected end of file", "err", err)
				break forLoop
			} else if tok.current() == endHeaderToken {
				if !h.commentSet {
					err = missing(endHeaderToken, h.comment, required{"Comment", h.commentSet})
					log.Error("header could not be parsed: unexpected end of file", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("header could not be parsed", "err", err)
				break forLoop
			} else if !h.commentSet {
				h.comment = tok.current()
				h.commentSet = true
				log.Debug("header comment successfully parsed")
			}
		}
	}
	return h, err
}
