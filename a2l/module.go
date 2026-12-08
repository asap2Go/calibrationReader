package a2l

import (
	"errors"
	"fmt"
	"sync"

	"github.com/rs/zerolog/log"
)

type Module struct {
	Name                   string
	nameSet                bool
	longIdentifier         string
	longIdentifierSet      bool
	a2ml                   a2ml
	errors                 []error
	AxisPts                map[string]axisPts
	blobs                  map[string]blob
	Characteristics        map[string]Characteristic
	CompuMethods           map[string]CompuMethod
	CompuTabs              map[string]CompuTab
	CompuVTabs             map[string]CompuVTab
	CompuVTabRanges        map[string]CompuVTabRange
	frame                  frame
	Functions              map[string]function
	Groups                 map[string]group
	ifData                 map[string]IfData
	instances              map[string]instance
	Measurements           map[string]measurement
	ModCommon              modCommon
	ModPar                 modPar
	RecordLayouts          map[string]RecordLayout
	transformers           map[string]transformer
	typeDefAxis            map[string]typeDefAxis
	typeDefBlobs           map[string]typeDefBlob
	typeDefCharacteristics map[string]typeDefCharacteristic
	typeDefMeasurements    map[string]typeDefMeasurement
	typeDefStructures      map[string]typeDefStructure
	Units                  map[string]unit
	userRights             map[string]userRights
	variantCoding          variantCoding
	// layouts caches prepared RECORD_LAYOUTs for value decoding (see prepareLayouts)
	layouts map[string]*layoutInfo
}

func parseModule(tok *tokenGenerator) (Module, error) {
	//Bulk init of an average number of objects contained in a modern a2l-file.
	myModule := Module{}
	myModule.AxisPts = make(map[string]axisPts, atLeast(axisPtsCount, 16))
	myModule.blobs = make(map[string]blob, 5)
	myModule.Characteristics = make(map[string]Characteristic, atLeast(characteristicCount, 16))
	myModule.CompuMethods = make(map[string]CompuMethod, 1000)
	myModule.CompuTabs = make(map[string]CompuTab, 1000)
	myModule.CompuVTabs = make(map[string]CompuVTab, 1000)
	myModule.CompuVTabRanges = make(map[string]CompuVTabRange, 1000)
	myModule.Functions = make(map[string]function, 10000)
	myModule.Groups = make(map[string]group, 1000)
	myModule.ifData = make(map[string]IfData, 1000)
	myModule.instances = make(map[string]instance, 10)
	myModule.Measurements = make(map[string]measurement, atLeast(measurementCount, 16))
	myModule.RecordLayouts = make(map[string]RecordLayout, 1000)
	myModule.transformers = make(map[string]transformer, 10)
	myModule.typeDefAxis = make(map[string]typeDefAxis, 10)
	myModule.typeDefBlobs = make(map[string]typeDefBlob, 10)
	myModule.typeDefCharacteristics = make(map[string]typeDefCharacteristic, 10)
	myModule.typeDefMeasurements = make(map[string]typeDefMeasurement, 10)
	myModule.typeDefStructures = make(map[string]typeDefStructure, 10)
	myModule.Units = make(map[string]unit, 1000)
	myModule.userRights = make(map[string]userRights, 1000)
	var err error
	var bufAxisPts axisPts
	var bufBlob blob
	var bufCharacteristic Characteristic
	var bufCompuMethod CompuMethod
	var bufCompuTab CompuTab
	var bufCompuVtab CompuVTab
	var bufCompuVtabRange CompuVTabRange
	var bufFunction function
	var bufGroup group
	var bufIfData IfData
	var bufInstance instance
	var bufMeasurement measurement
	var bufRecordLayout RecordLayout
	var bufTransformer transformer
	var bufTypeDefAxis typeDefAxis
	var bufTypeDefBlob typeDefBlob
	var bufTypeDefCharacteristic typeDefCharacteristic
	var bufTypeDefMeasurement typeDefMeasurement
	var bufTypeDefStructure typeDefStructure
	var bufUnit unit
	var bufUserRights userRights

forLoop:
	for {
		switch tok.next() {
		case beginA2mlToken:
			myModule.a2ml, err = parseA2ML(tok)
			if err != nil {
				log.Err(err).Msg("module a2ml could not be parsed")
				break forLoop
			}
			log.Info().Msg("module a2ml successfully parsed")
		case beginAxisPtsToken:
			bufAxisPts, err = parseAxisPts(tok)
			if err != nil {
				log.Err(err).Msg("module axisPts could not be parsed")
				break forLoop
			}
			myModule.AxisPts[bufAxisPts.name] = bufAxisPts
			log.Info().Msg("module axisPts successfully parsed")
		case beginBlobToken:
			bufBlob, err = parseBlob(tok)
			if err != nil {
				log.Err(err).Msg("module blob could not be parsed")
				break forLoop
			}
			myModule.blobs[bufBlob.name] = bufBlob
			log.Info().Msg("module blob successfully parsed")
		case beginCharacteristicToken:
			bufCharacteristic, err = parseCharacteristic(tok)
			if err != nil {
				log.Err(err).Msg("module characteristic could not be parsed")
				break forLoop
			}
			myModule.Characteristics[bufCharacteristic.Name] = bufCharacteristic
			log.Info().Msg("module characteristic successfully parsed")
		case beginCompuMethodToken:
			bufCompuMethod, err = parseCompuMethod(tok)
			if err != nil {
				log.Err(err).Msg("module compuMethod could not be parsed")
				break forLoop
			}
			myModule.CompuMethods[bufCompuMethod.Name] = bufCompuMethod
			log.Info().Msg("module compuMethod successfully parsed")
		case beginCompuTabToken:
			bufCompuTab, err = parseCompuTab(tok)
			if err != nil {
				log.Err(err).Msg("module compuTab could not be parsed")
				break forLoop
			}
			myModule.CompuTabs[bufCompuTab.Name] = bufCompuTab
			log.Info().Msg("module compuTab successfully parsed")
		case beginCompuVtabToken:
			bufCompuVtab, err = parseCompuVtab(tok)
			if err != nil {
				log.Err(err).Msg("module compuVtab could not be parsed")
				break forLoop
			}
			myModule.CompuVTabs[bufCompuVtab.Name] = bufCompuVtab
			log.Info().Msg("module compuVtab successfully parsed")
		case beginCompuVtabRangeToken:
			bufCompuVtabRange, err = parseCompuVtabRange(tok)
			if err != nil {
				log.Err(err).Msg("module compuVtabRange could not be parsed")
				break forLoop
			}
			myModule.CompuVTabRanges[bufCompuVtabRange.Name] = bufCompuVtabRange
			log.Info().Msg("module compuVtabRange successfully parsed")
		case beginFrameToken:
			myModule.frame, err = parseFrame(tok)
			if err != nil {
				log.Err(err).Msg("module frame could not be parsed")
				break forLoop
			}
			log.Info().Msg("module frame successfully parsed")
		case beginFunctionToken:
			bufFunction, err = parseFunction(tok)
			if err != nil {
				log.Err(err).Msg("module function could not be parsed")
				break forLoop
			}
			myModule.Functions[bufFunction.name] = bufFunction
			log.Info().Msg("module function successfully parsed")
		case beginGroupToken:
			bufGroup, err = parseGroup(tok)
			if err != nil {
				log.Err(err).Msg("module group could not be parsed")
				break forLoop
			}
			myModule.Groups[bufGroup.groupName] = bufGroup
			log.Info().Msg("module group successfully parsed")
		case beginIfDataToken:
			bufIfData, err = parseIfData(tok)
			if err != nil {
				log.Err(err).Msg("module ifData could not be parsed")
				break forLoop
			}
			myModule.ifData[bufIfData.name] = bufIfData
			log.Info().Msg("module ifData successfully parsed")
		case beginInstanceToken:
			bufInstance, err = parseInstance(tok)
			if err != nil {
				log.Err(err).Msg("module instance could not be parsed")
				break forLoop
			}
			myModule.instances[bufInstance.name] = bufInstance
			log.Info().Msg("module instance successfully parsed")
		case beginMeasurementToken:
			bufMeasurement, err = parseMeasurement(tok)
			if err != nil {
				log.Err(err).Msg("module measurement could not be parsed")
				break forLoop
			}
			myModule.Measurements[bufMeasurement.name] = bufMeasurement
			log.Info().Msg("module measurement successfully parsed")
		case beginModCommonToken:
			myModule.ModCommon, err = parseModCommon(tok)
			if err != nil {
				log.Err(err).Msg("module modCommon could not be parsed")
				break forLoop
			}
			log.Info().Msg("module modCommon successfully parsed")
		case beginModParToken:
			myModule.ModPar, err = parseModPar(tok)
			if err != nil {
				log.Err(err).Msg("module modPar could not be parsed")
				break forLoop
			}
			log.Info().Msg("module modPar successfully parsed")
		case beginRecordLayoutToken:
			bufRecordLayout, err = parseRecordLayout(tok)
			if err != nil {
				log.Err(err).Msg("module recordLayout could not be parsed")
				break forLoop
			}
			myModule.RecordLayouts[bufRecordLayout.Name] = bufRecordLayout
			log.Info().Msg("module recordLayout successfully parsed")
		case beginTransformerToken:
			bufTransformer, err = parseTransformer(tok)
			if err != nil {
				log.Err(err).Msg("module transformer could not be parsed")
				break forLoop
			}
			myModule.transformers[bufTransformer.name] = bufTransformer
			log.Info().Msg("module transformer successfully parsed")
		case beginTypeDefAxisToken:
			bufTypeDefAxis, err = parseTypeDefAxis(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefAxis could not be parsed")
				break forLoop
			}
			myModule.typeDefAxis[bufTypeDefAxis.name] = bufTypeDefAxis
			log.Info().Msg("module typeDefAxis successfully parsed")
		case beginTypeDefBlobToken:
			bufTypeDefBlob, err = parseTypeDefBlob(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefBlob could not be parsed")
				break forLoop
			}
			myModule.typeDefBlobs[bufTypeDefBlob.name] = bufTypeDefBlob
			log.Info().Msg("module typeDefBlob successfully parsed")
		case beginTypeDefCharacteristicToken:
			bufTypeDefCharacteristic, err = parseTypeDefCharacteristic(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefCharacteristic could not be parsed")
				break forLoop
			}
			myModule.typeDefCharacteristics[bufTypeDefCharacteristic.name] = bufTypeDefCharacteristic
			log.Info().Msg("module typeDefCharacteristic successfully parsed")
		case beginTypeDefMeasurementToken:
			bufTypeDefMeasurement, err = parseTypeDefMeasurement(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefMeasurement could not be parsed")
				break forLoop
			}
			myModule.typeDefMeasurements[bufTypeDefMeasurement.name] = bufTypeDefMeasurement
			log.Info().Msg("module typeDefMeasurement successfully parsed")
		case beginTypeDefStructureToken:
			bufTypeDefStructure, err = parseTypeDefStructure(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefStructure could not be parsed")
				break forLoop
			}
			myModule.typeDefStructures[bufTypeDefStructure.name] = bufTypeDefStructure
			log.Info().Msg("module typeDefStructure successfully parsed")
		case beginUnitToken:
			bufUnit, err = parseUnit(tok)
			if err != nil {
				log.Err(err).Msg("module unit could not be parsed")
				break forLoop
			}
			myModule.Units[bufUnit.name] = bufUnit
			log.Info().Msg("module unit successfully parsed")
		case beginUserRightsToken:
			bufUserRights, err = parseUserRights(tok)
			if err != nil {
				log.Err(err).Msg("module userRights could not be parsed")
				break forLoop
			}
			myModule.userRights[bufUserRights.userLevelId] = bufUserRights
			log.Info().Msg("module userRights successfully parsed")
		case beginVariantCodingToken:
			myModule.variantCoding, err = parseVariantCoding(tok)
			if err != nil {
				log.Err(err).Msg("module variantCoding could not be parsed")
				break forLoop
			}
			log.Info().Msg("module variantCoding successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Err(err).Msg("module could not be parsed")
				break forLoop
			} else if tok.current() == endModuleToken {
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Err(err).Msg("module could not be parsed")
				break forLoop
			} else if !myModule.nameSet {
				myModule.Name = tok.current()
				myModule.nameSet = true
				log.Info().Msg("module name successfully parsed")
			} else if !myModule.longIdentifierSet {
				myModule.longIdentifier = tok.current()
				myModule.longIdentifierSet = true
				log.Info().Msg("module longIdentifier successfully parsed")
			}
		}
	}
	myModule.prepareLayouts()
	return myModule, err
}

// parseModuleMultithreaded is the parallel parsing version of parseModule.
// it computes the start and the end of the module struct
// and splits it up among numProc number of goroutines
// which each execute a separate moduleMainLoop
func parseModuleMultithreaded(tok *tokenGenerator) (Module, error) {
	//Bulk init of an average number of objects contained in a modern a2l-file.
	log.Info().Msg("creating maps for module subtypes")
	myModule := Module{}
	myModule.AxisPts = make(map[string]axisPts, atLeast(axisPtsCount, 16))
	myModule.blobs = make(map[string]blob, 5)
	myModule.Characteristics = make(map[string]Characteristic, atLeast(characteristicCount, 16))
	myModule.CompuMethods = make(map[string]CompuMethod, 1000)
	myModule.CompuTabs = make(map[string]CompuTab, 1000)
	myModule.CompuVTabs = make(map[string]CompuVTab, 1000)
	myModule.CompuVTabRanges = make(map[string]CompuVTabRange, 1000)
	myModule.Functions = make(map[string]function, 10000)
	myModule.Groups = make(map[string]group, 1000)
	myModule.ifData = make(map[string]IfData, 1000)
	myModule.instances = make(map[string]instance, 10)
	myModule.Measurements = make(map[string]measurement, atLeast(measurementCount, 16))
	myModule.RecordLayouts = make(map[string]RecordLayout, 1000)
	myModule.transformers = make(map[string]transformer, 10)
	myModule.typeDefAxis = make(map[string]typeDefAxis, 10)
	myModule.typeDefBlobs = make(map[string]typeDefBlob, 10)
	myModule.typeDefCharacteristics = make(map[string]typeDefCharacteristic, 10)
	myModule.typeDefMeasurements = make(map[string]typeDefMeasurement, 10)
	myModule.typeDefStructures = make(map[string]typeDefStructure, 10)
	myModule.Units = make(map[string]unit, 1000)
	myModule.userRights = make(map[string]userRights, 1000)
	var err error

forLoop:
	for {
		tok.next()
		if tok.current() == emptyToken {
			err = errors.New("unexpected end of file")
			log.Err(err).Msg("module could not be parsed")
			break forLoop
		} else if !myModule.nameSet {
			myModule.Name = tok.current()
			myModule.nameSet = true
			log.Info().Msg("module name successfully parsed")
		} else if !myModule.longIdentifierSet {
			myModule.longIdentifier = tok.current()
			myModule.longIdentifierSet = true
			log.Info().Msg("module longIdentifier successfully parsed")
			break forLoop
		}
	}
	wgParsers := new(sync.WaitGroup)
	wgParsers.Add(numProc)
	// every parser goroutine collects its objects in its own moduleParts;
	// no channels, so no lock contention between the parsers
	parts := make([]moduleParts, numProc)

	var startIndex int
	var endIndex int
	startIndex = tok.index

	log.Info().Int("startIndex", startIndex).Msg("MODULE begins at index")
	//find /end MODULE token
	for i := len(tokenList) - 1; i >= 0; i-- {
		if tokenList[i] == endModuleToken {
			endIndex = i
		}
	}
	if endIndex <= startIndex {
		err = errors.New("no '/end module' token found")
		myModule.prepareLayouts()
		return myModule, err
	}
	log.Info().Int("endIndex", endIndex).Msg("MODULE ends at index")
	for i := 0; i < numProc; i++ {
		//Starte parser Threads
		minIndex := startIndex + ((endIndex-startIndex)/numProc)*i
		maxIndex := minIndex + ((endIndex - startIndex) / numProc) - 1
		if i+1 == numProc {
			maxIndex = endIndex
		}
		log.Info().Msg(("goroutine " + fmt.Sprint(i) + " starting index: " + fmt.Sprint(minIndex) + " until end at index: " + fmt.Sprint(maxIndex) + " of " + fmt.Sprint(endIndex)))
		go parseModuleMainLoop(wgParsers, minIndex, maxIndex, &parts[i])
	}
	wgParsers.Wait()
	mergeModuleParts(&myModule, parts)

	tok.index = endIndex
	if len(myModule.errors) > 0 {
		err = myModule.errors[0]
		log.Warn().Int("Number of errors", len(myModule.errors)).Msg("error while parsing module in parallel")
	}
	myModule.prepareLayouts()
	return myModule, err
}

// parseModuleMainLoop is used by the parseModuleMultithreaded function to run the module parser in individual goroutines
func parseModuleMainLoop(wg *sync.WaitGroup, minIndex int, maxIndex int, parts *moduleParts) {

	defer wg.Done()

	tg := tokenGenerator{}
	tg.index = minIndex
	var err error
	var bufAxisPts axisPts
	var bufBlob blob
	var bufCharacteristic Characteristic
	var bufCompuMethod CompuMethod
	var bufCompuTab CompuTab
	var bufCompuVtab CompuVTab
	var bufCompuVtabRange CompuVTabRange
	var bufFunction function
	var bufGroup group
	var bufIfData IfData
	var bufInstance instance
	var bufMeasurement measurement
	var bufRecordLayout RecordLayout
	var bufTransformer transformer
	var bufTypeDefAxis typeDefAxis
	var bufTypeDefBlob typeDefBlob
	var bufTypeDefCharacteristic typeDefCharacteristic
	var bufTypeDefMeasurement typeDefMeasurement
	var bufTypeDefStructure typeDefStructure
	var bufUnit unit
	var bufUserRights userRights

forLoop:
	for {
		if tg.index >= maxIndex {
			break forLoop
		}
		switch tg.next() {
		case beginA2mlToken:
			var bufA2ml a2ml
			bufA2ml, err = parseA2ML(&tg)
			if err != nil {
				log.Err(err).Msg("module a2ml could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.a2ml = append(parts.a2ml, bufA2ml)
			log.Info().Msg("module a2ml successfully parsed")
		case beginAxisPtsToken:
			bufAxisPts, err = parseAxisPts(&tg)
			if err != nil {
				log.Err(err).Msg("module axisPts could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.axisPts = append(parts.axisPts, bufAxisPts)
			log.Info().Msg("module axisPts successfully parsed")
		case beginBlobToken:
			bufBlob, err = parseBlob(&tg)
			if err != nil {
				log.Err(err).Msg("module blob could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.blob = append(parts.blob, bufBlob)
			log.Info().Msg("module blob successfully parsed")
		case beginCharacteristicToken:
			bufCharacteristic, err = parseCharacteristic(&tg)
			if err != nil {
				log.Err(err).Msg("module characteristic could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.characteristic = append(parts.characteristic, bufCharacteristic)
			log.Info().Msg("module characteristic successfully parsed")
		case beginCompuMethodToken:
			bufCompuMethod, err = parseCompuMethod(&tg)
			if err != nil {
				log.Err(err).Msg("module compuMethod could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuMethod = append(parts.compuMethod, bufCompuMethod)
			log.Info().Msg("module compuMethod successfully parsed")
		case beginCompuTabToken:
			bufCompuTab, err = parseCompuTab(&tg)
			if err != nil {
				log.Err(err).Msg("module compuTab could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuTab = append(parts.compuTab, bufCompuTab)
			log.Info().Msg("module compuTab successfully parsed")
		case beginCompuVtabToken:
			bufCompuVtab, err = parseCompuVtab(&tg)
			if err != nil {
				log.Err(err).Msg("module compuVtab could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuVtab = append(parts.compuVtab, bufCompuVtab)
			log.Info().Msg("module compuVtab successfully parsed")
		case beginCompuVtabRangeToken:
			bufCompuVtabRange, err = parseCompuVtabRange(&tg)
			if err != nil {
				log.Err(err).Msg("module compuVtabRange could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuVtabRange = append(parts.compuVtabRange, bufCompuVtabRange)
			log.Info().Msg("module compuVtabRange successfully parsed")
		case beginFrameToken:
			var bufFrame frame
			bufFrame, err = parseFrame(&tg)
			if err != nil {
				log.Err(err).Msg("module frame could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.frame = append(parts.frame, bufFrame)
			log.Info().Msg("module frame successfully parsed")
		case beginFunctionToken:
			bufFunction, err = parseFunction(&tg)
			if err != nil {
				log.Err(err).Msg("module function could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.function = append(parts.function, bufFunction)
			log.Info().Msg("module function successfully parsed")
		case beginGroupToken:
			bufGroup, err = parseGroup(&tg)
			if err != nil {
				log.Err(err).Msg("module group could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.group = append(parts.group, bufGroup)
			log.Info().Msg("module group successfully parsed")
		case beginIfDataToken:
			bufIfData, err = parseIfData(&tg)
			if err != nil {
				log.Err(err).Msg("module ifData could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.ifData = append(parts.ifData, bufIfData)
			log.Info().Msg("module ifData successfully parsed")
		case beginInstanceToken:
			bufInstance, err = parseInstance(&tg)
			if err != nil {
				log.Err(err).Msg("module instance could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.instance = append(parts.instance, bufInstance)
			log.Info().Msg("module instance successfully parsed")
		case beginMeasurementToken:
			bufMeasurement, err = parseMeasurement(&tg)
			if err != nil {
				log.Err(err).Msg("module measurement could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.measurement = append(parts.measurement, bufMeasurement)
			log.Info().Msg("module measurement successfully parsed")
		case beginModCommonToken:
			var bufModCommon modCommon
			bufModCommon, err = parseModCommon(&tg)
			if err != nil {
				log.Err(err).Msg("module modCommon could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.modCommon = append(parts.modCommon, bufModCommon)
			log.Info().Msg("module modCommon successfully parsed")
		case beginModParToken:
			var bufModPar modPar
			bufModPar, err = parseModPar(&tg)
			if err != nil {
				log.Err(err).Msg("module modPar could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.modPar = append(parts.modPar, bufModPar)
			log.Info().Msg("module modPar successfully parsed")
		case beginRecordLayoutToken:
			bufRecordLayout, err = parseRecordLayout(&tg)
			if err != nil {
				log.Err(err).Msg("module recordLayout could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.recordLayout = append(parts.recordLayout, bufRecordLayout)
			log.Info().Msg("module recordLayout successfully parsed")
		case beginTransformerToken:
			bufTransformer, err = parseTransformer(&tg)
			if err != nil {
				log.Err(err).Msg("module transformer could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.transformer = append(parts.transformer, bufTransformer)
			log.Info().Msg("module transformer successfully parsed")
		case beginTypeDefAxisToken:
			bufTypeDefAxis, err = parseTypeDefAxis(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefAxis could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefAxis = append(parts.typeDefAxis, bufTypeDefAxis)
			log.Info().Msg("module typeDefAxis successfully parsed")
		case beginTypeDefBlobToken:
			bufTypeDefBlob, err = parseTypeDefBlob(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefBlob could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefBlob = append(parts.typeDefBlob, bufTypeDefBlob)
			log.Info().Msg("module typeDefBlob successfully parsed")
		case beginTypeDefCharacteristicToken:
			bufTypeDefCharacteristic, err = parseTypeDefCharacteristic(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefCharacteristic could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefCharacteristic = append(parts.typeDefCharacteristic, bufTypeDefCharacteristic)
			log.Info().Msg("module typeDefCharacteristic successfully parsed")
		case beginTypeDefMeasurementToken:
			bufTypeDefMeasurement, err = parseTypeDefMeasurement(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefMeasurement could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefMeasurement = append(parts.typeDefMeasurement, bufTypeDefMeasurement)
			log.Info().Msg("module typeDefMeasurement successfully parsed")
		case beginTypeDefStructureToken:
			bufTypeDefStructure, err = parseTypeDefStructure(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefStructure could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefStructure = append(parts.typeDefStructure, bufTypeDefStructure)
			log.Info().Msg("module typeDefStructure successfully parsed")
		case beginUnitToken:
			bufUnit, err = parseUnit(&tg)
			if err != nil {
				log.Err(err).Msg("module unit could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.unit = append(parts.unit, bufUnit)
			log.Info().Msg("module unit successfully parsed")
		case beginUserRightsToken:
			bufUserRights, err = parseUserRights(&tg)
			if err != nil {
				log.Err(err).Msg("module userRights could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.userRights = append(parts.userRights, bufUserRights)
			log.Info().Msg("module userRights successfully parsed")
		case beginVariantCodingToken:
			var bufVariantCoding variantCoding
			bufVariantCoding, err = parseVariantCoding(&tg)
			if err != nil {
				log.Err(err).Msg("module variantCoding could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.variantCoding = append(parts.variantCoding, bufVariantCoding)
			log.Info().Msg("module variantCoding successfully parsed")
		default:
			if tg.current() == emptyToken {
				fmt.Println("empty_token")
				err = errors.New("unexpected end of file")
				log.Err(err).Msg("module could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			} else if tg.current() == endModuleToken {
				break forLoop
			} else if tg.index >= maxIndex {
				break forLoop
			}
		}
	}
}

// moduleParts collects the objects one parser goroutine found in its token range.
type moduleParts struct {
	a2ml                  []a2ml
	axisPts               []axisPts
	blob                  []blob
	characteristic        []Characteristic
	compuMethod           []CompuMethod
	compuTab              []CompuTab
	compuVtab             []CompuVTab
	compuVtabRange        []CompuVTabRange
	frame                 []frame
	function              []function
	group                 []group
	ifData                []IfData
	measurement           []measurement
	modCommon             []modCommon
	modPar                []modPar
	recordLayout          []RecordLayout
	instance              []instance
	transformer           []transformer
	typeDefAxis           []typeDefAxis
	typeDefBlob           []typeDefBlob
	typeDefCharacteristic []typeDefCharacteristic
	typeDefMeasurement    []typeDefMeasurement
	typeDefStructure      []typeDefStructure
	unit                  []unit
	userRights            []userRights
	variantCoding         []variantCoding
	errors                []error
}

// mergeModuleParts moves the objects of all parser goroutines into the module maps.
// Every map is filled by exactly one goroutine, so no locking is needed; objects of
// later token ranges win for duplicate names, as they appear later in the file.
func mergeModuleParts(myModule *Module, parts []moduleParts) {
	var wg sync.WaitGroup
	for i := range parts {
		if n := len(parts[i].a2ml); n > 0 {
			myModule.a2ml = parts[i].a2ml[n-1]
		}
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].axisPts {
				myModule.AxisPts[parts[i].axisPts[j].name] = parts[i].axisPts[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].blob {
				myModule.blobs[parts[i].blob[j].name] = parts[i].blob[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].characteristic {
				myModule.Characteristics[parts[i].characteristic[j].Name] = parts[i].characteristic[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].compuMethod {
				myModule.CompuMethods[parts[i].compuMethod[j].Name] = parts[i].compuMethod[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].compuTab {
				myModule.CompuTabs[parts[i].compuTab[j].Name] = parts[i].compuTab[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].compuVtab {
				myModule.CompuVTabs[parts[i].compuVtab[j].Name] = parts[i].compuVtab[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].compuVtabRange {
				myModule.CompuVTabRanges[parts[i].compuVtabRange[j].Name] = parts[i].compuVtabRange[j]
			}
		}
	}()
	for i := range parts {
		if n := len(parts[i].frame); n > 0 {
			myModule.frame = parts[i].frame[n-1]
		}
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].function {
				myModule.Functions[parts[i].function[j].name] = parts[i].function[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].group {
				myModule.Groups[parts[i].group[j].groupName] = parts[i].group[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].ifData {
				myModule.ifData[parts[i].ifData[j].name] = parts[i].ifData[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].measurement {
				myModule.Measurements[parts[i].measurement[j].name] = parts[i].measurement[j]
			}
		}
	}()
	for i := range parts {
		if n := len(parts[i].modCommon); n > 0 {
			myModule.ModCommon = parts[i].modCommon[n-1]
		}
	}
	for i := range parts {
		if n := len(parts[i].modPar); n > 0 {
			myModule.ModPar = parts[i].modPar[n-1]
		}
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].recordLayout {
				myModule.RecordLayouts[parts[i].recordLayout[j].Name] = parts[i].recordLayout[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].instance {
				myModule.instances[parts[i].instance[j].name] = parts[i].instance[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].transformer {
				myModule.transformers[parts[i].transformer[j].name] = parts[i].transformer[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].typeDefAxis {
				myModule.typeDefAxis[parts[i].typeDefAxis[j].name] = parts[i].typeDefAxis[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].typeDefBlob {
				myModule.typeDefBlobs[parts[i].typeDefBlob[j].name] = parts[i].typeDefBlob[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].typeDefCharacteristic {
				myModule.typeDefCharacteristics[parts[i].typeDefCharacteristic[j].name] = parts[i].typeDefCharacteristic[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].typeDefMeasurement {
				myModule.typeDefMeasurements[parts[i].typeDefMeasurement[j].name] = parts[i].typeDefMeasurement[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].typeDefStructure {
				myModule.typeDefStructures[parts[i].typeDefStructure[j].name] = parts[i].typeDefStructure[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].unit {
				myModule.Units[parts[i].unit[j].name] = parts[i].unit[j]
			}
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range parts {
			for j := range parts[i].userRights {
				myModule.userRights[parts[i].userRights[j].userLevelId] = parts[i].userRights[j]
			}
		}
	}()
	for i := range parts {
		if n := len(parts[i].variantCoding); n > 0 {
			myModule.variantCoding = parts[i].variantCoding[n-1]
		}
	}
	wg.Wait()
	for i := range parts {
		myModule.errors = append(myModule.errors, parts[i].errors...)
	}
}
