package a2l

import (
	"errors"

)

type instance struct {
	name                string
	nameSet             bool
	LongIdentifier      string
	longIdentifierSet   bool
	typeDefName         string
	typeDefNameSet      bool
	address             string
	addressSet          bool
	addressType         AddrTypeEnum
	annotation          []annotation
	calibrationAccess   calibrationAccessEnum
	displayIdentifier   DisplayIdentifier
	ecuAddressExtension ecuAddressExtension
	ifData              []IfData
	layout              layout
	matrixDim           MatrixDim
	maxRefresh          MaxRefresh
	modelLink           modelLink
	overwrite           []overwrite
	readWrite           readWriteKeyword
	symbolLink          symbolLink
}

func parseInstance(tok *tokenGenerator) (instance, error) {
	i := instance{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginAnnotationToken:
			var buf annotation
			buf, err = parseAnnotation(tok)
			if err != nil {
				log.Error("instance annotation could not be parsed", "err", err)
				break forLoop
			}
			i.annotation = append(i.annotation, buf)
			log.Debug("instance annotation successfully parsed")
		case addressTypeToken:
			tok.next()
			i.addressType, err = parseAddrTypeEnum(tok)
			if err != nil {
				log.Error("instance addressType could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance addressType successfully parsed")
		case calibrationAccessToken:
			i.calibrationAccess, err = parseCalibrationAccessEnum(tok)
			if err != nil {
				log.Error("instance calibrationAccess could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance calibrationAccess successfully parsed")
		case displayIdentifierToken:
			i.displayIdentifier, err = parseDisplayIdentifier(tok)
			if err != nil {
				log.Error("instance displayIdentifier could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance displayIdentifier successfully parsed")
		case ecuAddressExtensionToken:
			i.ecuAddressExtension, err = parseECUAddressExtension(tok)
			if err != nil {
				log.Error("instance ecuAddressExtension could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance ecuAddressExtension successfully parsed")
		case beginIfDataToken:
			var buf IfData
			buf, err = parseIfData(tok)
			if err != nil {
				log.Error("instance ifData could not be parsed", "err", err)
				break forLoop
			}
			i.ifData = append(i.ifData, buf)
			log.Debug("instance ifData successfully parsed")
		case layoutToken:
			i.layout, err = parseLayout(tok)
			if err != nil {
				log.Error("instance layout could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance layout successfully parsed")
		case matrixDimToken:
			i.matrixDim, err = parseMatrixDim(tok)
			if err != nil {
				log.Error("instance matrixDim could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance matrixDim successfully parsed")
		case maxRefreshToken:
			i.maxRefresh, err = parseMaxRefresh(tok)
			if err != nil {
				log.Error("instance maxRefresh could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance maxRefresh successfully parsed")
		case modelLinkToken:
			i.modelLink, err = parseModelLink(tok)
			if err != nil {
				log.Error("instance modelLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance modelLink successfully parsed")
		case beginOverwriteToken:
			var ow overwrite
			ow, err = parseOverwrite(tok)
			if err != nil {
				log.Error("instance overwrite could not be parsed", "err", err)
				break forLoop
			}
			i.overwrite = append(i.overwrite, ow)
			log.Debug("instance overwrite successfully parsed")
		case readWriteToken:
			i.readWrite, err = parseReadWrite(tok)
			if err != nil {
				log.Error("instance readWrite could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance readWrite successfully parsed")
		case symbolLinkToken:
			i.symbolLink, err = parseSymbolLink(tok)
			if err != nil {
				log.Error("instance symbolLink could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("instance symbolLink successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Error("instance could not be parsed", "err", err)
				break forLoop
			} else if tok.current() == endInstanceToken {
				if !i.addressSet {
					err = missing(endInstanceToken, i.name, required{"Name", i.nameSet}, required{"LongIdentifier", i.longIdentifierSet}, required{"TypeDefName", i.typeDefNameSet}, required{"Address", i.addressSet})
					log.Error("instance could not be parsed", "err", err)
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("instance could not be parsed", "err", err)
				break forLoop
			} else if !i.nameSet {
				i.name = tok.current()
				i.nameSet = true
				log.Debug("instance name successfully parsed")
			} else if !i.longIdentifierSet {
				i.LongIdentifier = tok.current()
				i.longIdentifierSet = true
				log.Debug("instance longIdentifier successfully parsed")
			} else if !i.typeDefNameSet {
				i.typeDefName = tok.current()
				i.typeDefNameSet = true
				log.Debug("instance typeDefName successfully parsed")
			} else if !i.addressSet {
				i.address = tok.current()
				i.addressSet = true
				log.Debug("instance address successfully parsed")
			}
		}
	}
	return i, err
}
