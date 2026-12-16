package a2l

import (
	"errors"

)

type CompuMethod struct {
	Name              string
	NameSet           bool
	LongIdentifier    string
	LongIdentifierSet bool
	ConversionType    conversionTypeEnum
	ConversionTypeSet bool
	Format            string
	FormatSet         bool
	Unit              string
	UnitSet           bool
	Coeffs            Coeffs
	CoeffsLinear      CoeffsLinear
	CompuTabRef       CompuTabRef
	Formula           []Formula
	RefUnit           refUnit
	StatusStringRef   StatusStringRef
}

func parseCompuMethod(tok *tokenGenerator) (CompuMethod, error) {
	cm := CompuMethod{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case coeffsToken:
			cm.Coeffs, err = parseCoeffs(tok)
			if err != nil {
				log.Error("compuMethod coeffs could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("compuMethod coeffs successfully parsed")
		case coeffsLinearToken:
			cm.CoeffsLinear, err = parseCoeffsLinear(tok)
			if err != nil {
				log.Error("compuMethod coeffsLinear could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("compuMethod coeffsLinear successfully parsed")
		case compuTabRefToken:
			cm.CompuTabRef, err = parseCompuTabRef(tok)
			if err != nil {
				log.Error("compuMethod compuTabRef could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("compuMethod compuTabRef successfully parsed")
		case beginFormulaToken:
			var buf Formula
			buf, err = parseFormula(tok)
			if err != nil {
				log.Error("compuMethod formula could not be parsed", "err", err)
				break forLoop
			}
			cm.Formula = append(cm.Formula, buf)
			log.Debug("compuMethod formula successfully parsed")
		case refUnitToken:
			cm.RefUnit, err = parseRefUnit(tok)
			if err != nil {
				log.Error("compuMethod refUnit could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("compuMethod refUnit successfully parsed")
		case statusStringRefToken:
			cm.StatusStringRef, err = parseStatusStringRef(tok)
			if err != nil {
				log.Error("compuMethod statusStringRef could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("compuMethod statusStringRef successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unedecpected end of file")
				log.Error("compuMethod could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endCompuMethodToken {
				if !cm.UnitSet {
					err = missing(endCompuMethodToken, cm.Name, required{"Name", cm.NameSet}, required{"LongIdentifier", cm.LongIdentifierSet}, required{"ConversionType", cm.ConversionTypeSet}, required{"Format", cm.FormatSet}, required{"Unit", cm.UnitSet})
					log.Error("compuMethod could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unedecpected token " + tok.current())
				log.Error("compuMethod could not be parsed", "err", err)
				break forLoop
			} else if !cm.NameSet {
				cm.Name = tok.current()
				cm.NameSet = true
				log.Debug("compuMethod name successfully parsed")
			} else if !cm.LongIdentifierSet {
				cm.LongIdentifier = tok.current()
				cm.LongIdentifierSet = true
				log.Debug("compuMethod longIdentifier successfully parsed")
			} else if !cm.ConversionTypeSet {
				cm.ConversionType, err = parseConversionTypeEnum(tok)
				if err != nil {
					log.Error("compuMethod conversionType could not be parsed", "err", err)
					break forLoop
				}
				cm.ConversionTypeSet = true
				log.Debug("compuMethod conversionType successfully parsed")
			} else if !cm.FormatSet {
				cm.Format = tok.current()
				cm.FormatSet = true
				log.Debug("compuMethod format successfully parsed")
			} else if !cm.UnitSet {
				cm.Unit = tok.current()
				cm.UnitSet = true
				log.Debug("compuMethod unit successfully parsed")
			}
		}
	}
	return cm, err
}
