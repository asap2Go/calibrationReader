package a2l

import (
	"errors"

)

type group struct {
	groupName              string
	groupNameSet           bool
	groupLongIdentifier    string
	groupLongIdentifierSet bool
	annotation             []annotation
	functionList           FunctionList
	ifData                 []IfData
	refCharacteristic      refCharacteristic
	refMeasurement         refMeasurement
	root                   rootKeyword
	subGroup               subGroup
}

func parseGroup(tok *tokenGenerator) (group, error) {
	g := group{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAnnotationToken:
			var buf annotation
			buf, err = parseAnnotation(tok)
			if err != nil {
				log.Error("group annotation could not be parsed", "err", err)
				break forLoop
			}
			g.annotation = append(g.annotation, buf)
			log.Debug("group annotation successfully parsed")
		case beginFunctionListToken:
			g.functionList, err = parseFunctionList(tok)
			if err != nil {
				log.Error("group functionList could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("group functionList successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("group ifData could not be parsed", "err", err)
				break forLoop
			}
			g.ifData = append(g.ifData, buf)
			log.Debug("group ifData successfully parsed")
		case beginRefCharacteristicToken:
			g.refCharacteristic, err = parseRefCharacteristic(tok)
			if err != nil {
				log.Error("group refCharacteristic could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("group refCharacteristic successfully parsed")
		case beginRefMeasurementToken:
			g.refMeasurement, err = parseRefMeasurement(tok)
			if err != nil {
				log.Error("group refMeasurement could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("group refMeasurement successfully parsed")
		case rootToken:
			g.root, err = parseRoot(tok)
			if err != nil {
				log.Error("group root could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("group root successfully parsed")
		case beginSubGroupToken:
			g.subGroup, err = parseSubGroup(tok)
			if err != nil {
				log.Error("group subGroup could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("group subGroup successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("group could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endGroupToken {
				if !g.groupLongIdentifierSet {
					err = missing(endGroupToken, g.groupName, required{"GroupName", g.groupNameSet}, required{"GroupLongIdentifier", g.groupLongIdentifierSet})
					log.Error("group could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("group could not be parsed", "err", err)
				break forLoop
			} else if !g.groupNameSet {
				g.groupName = tok.current()
				g.groupNameSet = true
				log.Debug("group groupName successfully parsed")
			} else if !g.groupLongIdentifierSet {
				g.groupLongIdentifier = tok.current()
				g.groupLongIdentifierSet = true
				log.Debug("group groupLongIdentifier successfully parsed")
			}
		}
	}
	return g, err
}
