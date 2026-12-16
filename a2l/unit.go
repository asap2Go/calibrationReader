package a2l

import (
	"errors"

)

type unit struct {
	name              string
	nameSet           bool
	longIdentifier    string
	longIdentifierSet bool
	display           string
	displaySet        bool
	Type              TypeEnum
	TypeSet           bool
	refUnit           refUnit
	siExponents       siExponents
	unitConversion    unitConversion
}

func parseUnit(tok *tokenGenerator) (unit, error) {
	u := unit{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case refUnitToken:
			u.refUnit, err = parseRefUnit(tok)
			if err != nil {
				log.Error("unit refUnit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("unit refUnit successfully parsed")
		case siExponentsToken:
			u.siExponents, err = parseSiExponents(tok)
			if err != nil {
				log.Error("unit siExponents could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("unit siExponents successfully parsed")
		case unitConversionToken:
			u.unitConversion, err = parseUnitConversion(tok)
			if err != nil {
				log.Error("unit unitConversion could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("unit unitConversion successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("unit could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endUnitToken {
				if !u.TypeSet {
					err = missing(endUnitToken, u.name, required{"Name", u.nameSet}, required{"LongIdentifier", u.longIdentifierSet}, required{"Display", u.displaySet}, required{"Type", u.TypeSet})
					log.Error("unit could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("unit could not be parsed", "err", err)
				break forLoop
			} else if !u.nameSet {
				u.name = tok.current()
				u.nameSet = true
				log.Debug("unit name successfully parsed")
			} else if !u.longIdentifierSet {
				u.longIdentifier = tok.current()
				u.longIdentifierSet = true
				log.Debug("unit longIdentifier successfully parsed")
			} else if !u.displaySet {
				u.display = tok.current()
				u.displaySet = true
				log.Debug("unit display successfully parsed")
			} else if !u.TypeSet {
				u.Type, err = parseTypeEnum(tok)
				if err != nil {
					log.Error("unit type could not be parsed", "err", err)
					break forLoop
				}
				u.TypeSet = true
				log.Debug("unit TYPE successfully parsed")
			}
		}
	}
	return u, err
}
