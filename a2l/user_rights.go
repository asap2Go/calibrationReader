package a2l

import (
	"errors"

)

type userRights struct {
	userLevelId    string
	userLevelIdSet bool
	readOnly       readOnlyKeyword
	refGroup       []refGroup
}

func parseUserRights(tok *tokenGenerator) (userRights, error) {
	ur := userRights{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case readOnlyToken:
			ur.readOnly, err = parseReadOnly(tok)
			if err != nil {
				log.Error("userRights readOnly could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("userRights readOnly successfully parsed")
		case beginRefGroupToken:
			var buf refGroup
			buf, err = parseRefGroup(tok)
			if err != nil {
				log.Error("userRights refGroup could not be parsed", "err", err)
				break forLoop
			}
			ur.refGroup = append(ur.refGroup, buf)
			log.Debug("userRights refGroup successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("userRights could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endUserRightsToken {
				if !ur.userLevelIdSet {
					err = missing(endUserRightsToken, ur.userLevelId, required{"UserLevelId", ur.userLevelIdSet})
					log.Error("userRights could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("userRights could not be parsed", "err", err)
				break forLoop
			} else if !ur.userLevelIdSet {
				ur.userLevelId = tok.current()
				ur.userLevelIdSet = true
				log.Debug("userRights userLevelId successfully parsed")
			}
		}
	}
	return ur, err
}
