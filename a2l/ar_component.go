package a2l

import (
	"errors"
)

// arComponent is AR_COMPONENT of a FUNCTION: the function stands for an
// AUTOSAR software component, a component type or a prototype of one.
type arComponent struct {
	// componentType is the kind of AUTOSAR software component, as AUTOSAR
	// names it (ApplicationSwComponentType, ParameterSwComponentType, ...).
	componentType    string
	componentTypeSet bool
	arPrototypeOf    arPrototypeOf
}

func parseArComponent(tok *tokenGenerator) (arComponent, error) {
	ac := arComponent{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case arPrototypeOfToken:
			ac.arPrototypeOf, err = parseArPrototypeOf(tok)
			if err != nil {
				log.Error("arComponent arPrototypeOf could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("arComponent arPrototypeOf successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("arComponent could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endArComponentToken {
				if !ac.componentTypeSet {
					err = missing(endArComponentToken, ac.componentType, required{"ComponentType", ac.componentTypeSet})
					log.Error("arComponent could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("arComponent could not be parsed", "err", err)
				break forLoop
			} else if !ac.componentTypeSet {
				ac.componentType = tok.current()
				ac.componentTypeSet = true
				log.Debug("arComponent componentType successfully parsed")
			}
		}
	}
	return ac, err
}
