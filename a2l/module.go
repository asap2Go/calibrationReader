package a2l

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"

)

type Module struct {
	Name                   string
	nameSet                bool
	longIdentifier         string
	longIdentifierSet      bool
	a2ml                   a2ml
	// a2mlCache holds the interpreted A2ML block (see Module.A2ML)
	a2mlCache              *a2mlCache
	errors                 []error
	// warnings: what the parser put right (see Warnings)
	warnings               []string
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
	// converters holds the resolved COMPU_METHODs (see prepareConversions)
	converters map[string]*converter
	// curvesOnAxis holds the curves stored with FNC_VALUES ALTERNATE_CURVES
	// by the AXIS_PTS object of their common axis (see alternateCurvesRow)
	curvesOnAxis map[string][]string
	// formulas holds the compiled VIRTUAL_CHARACTERISTIC formulas
	formulas map[string]*compiledOrErr
	// objects created from INSTANCEs (see expandInstances): address paths
	// with pointers, the instance of each object and expansion problems
	instancePaths   map[string]addrPath
	instanceObjects map[string]string
	instanceErrors  []error
	// variant coded objects (see expandVariants)
	variants      map[string]*variantSet
	variantErrors []error
}

// keep stores an object of a module under its name. When the module holds
// an object of that kind and name already, the new one takes its place
// and the module gets a warning.
func keep[T any](m *Module, dst map[string]T, keyword string, name string, object T) {
	n := len(dst)
	dst[name] = object
	if len(dst) == n {
		m.warnings = append(m.warnings, keyword+" "+name+": defined more than once, the last definition is used")
	}
}

// Warnings returns what the parser put right while it read the module: in
// the order of the file the objects that are defined more than once, of
// which the last definition is kept, and after them, by name, the objects
// with a keyword the standard does not have in their block and that is read
// all the same (READ_WRITE in a CHARACTERISTIC). Empty for a module without
// such findings. What stops the parser is its error; what is wrong with the
// objects themselves is found by UnresolvedReferences and by reading them.
func (m *Module) Warnings() []string {
	return m.warnings
}

// noteMisplacedKeywords adds a warning for every object that was read with
// a keyword of another block. It is called once, when the module is parsed.
func (m *Module) noteMisplacedKeywords() {
	var names []string
	for name := range m.Characteristics {
		if c := m.Characteristics[name]; c.readWrite.valueSet {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		m.warnings = append(m.warnings, "CHARACTERISTIC "+name+": READ_WRITE is a keyword of MEASUREMENT and INSTANCE, it is ignored here")
	}
}

// parseModuleHead reads the name and the long identifier of a MODULE. They
// stand before everything else in it, so the sequential and the parallel
// parser read them the same way.
func parseModuleHead(tok *tokenGenerator, m *Module) error {
	for !m.longIdentifierSet {
		tok.next()
		if tok.current() == emptyToken {
			return errors.New("unexpected end of file")
		} else if isKeyword(tok.current()) {
			return missing(tok.current(), m.Name, required{"Name", m.nameSet}, required{"LongIdentifier", m.longIdentifierSet})
		} else if !m.nameSet {
			m.Name = tok.current()
			m.nameSet = true
		} else {
			m.longIdentifier = tok.current()
			m.longIdentifierSet = true
		}
	}
	return nil
}

func parseModule(tok *tokenGenerator) (Module, error) {
	//Bulk init of an average number of objects contained in a modern a2l-file.
	myModule := Module{a2mlCache: &a2mlCache{}}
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

	err = parseModuleHead(tok, &myModule)
	if err != nil {
		log.Err(err).Msg("module could not be parsed")
		myModule.prepareLayouts()
		return myModule, err
	}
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
			keep(&myModule, myModule.AxisPts, "AXIS_PTS", bufAxisPts.name, bufAxisPts)
			log.Info().Msg("module axisPts successfully parsed")
		case beginBlobToken:
			bufBlob, err = parseBlob(tok)
			if err != nil {
				log.Err(err).Msg("module blob could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.blobs, "BLOB", bufBlob.name, bufBlob)
			log.Info().Msg("module blob successfully parsed")
		case beginCharacteristicToken:
			bufCharacteristic, err = parseCharacteristic(tok)
			if err != nil {
				log.Err(err).Msg("module characteristic could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.Characteristics, "CHARACTERISTIC", bufCharacteristic.Name, bufCharacteristic)
			log.Info().Msg("module characteristic successfully parsed")
		case beginCompuMethodToken:
			bufCompuMethod, err = parseCompuMethod(tok)
			if err != nil {
				log.Err(err).Msg("module compuMethod could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.CompuMethods, "COMPU_METHOD", bufCompuMethod.Name, bufCompuMethod)
			log.Info().Msg("module compuMethod successfully parsed")
		case beginCompuTabToken:
			bufCompuTab, err = parseCompuTab(tok)
			if err != nil {
				log.Err(err).Msg("module compuTab could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.CompuTabs, "COMPU_TAB", bufCompuTab.Name, bufCompuTab)
			log.Info().Msg("module compuTab successfully parsed")
		case beginCompuVtabToken:
			bufCompuVtab, err = parseCompuVtab(tok)
			if err != nil {
				log.Err(err).Msg("module compuVtab could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.CompuVTabs, "COMPU_VTAB", bufCompuVtab.Name, bufCompuVtab)
			log.Info().Msg("module compuVtab successfully parsed")
		case beginCompuVtabRangeToken:
			bufCompuVtabRange, err = parseCompuVtabRange(tok)
			if err != nil {
				log.Err(err).Msg("module compuVtabRange could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.CompuVTabRanges, "COMPU_VTAB_RANGE", bufCompuVtabRange.Name, bufCompuVtabRange)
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
			keep(&myModule, myModule.Functions, "FUNCTION", bufFunction.name, bufFunction)
			log.Info().Msg("module function successfully parsed")
		case beginGroupToken:
			bufGroup, err = parseGroup(tok)
			if err != nil {
				log.Err(err).Msg("module group could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.Groups, "GROUP", bufGroup.groupName, bufGroup)
			log.Info().Msg("module group successfully parsed")
		case beginIfDataToken:
			bufIfData, err = parseIfData(tok)
			if err != nil {
				log.Err(err).Msg("module ifData could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.ifData, "IF_DATA", bufIfData.name, bufIfData)
			log.Info().Msg("module ifData successfully parsed")
		case beginInstanceToken:
			bufInstance, err = parseInstance(tok)
			if err != nil {
				log.Err(err).Msg("module instance could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.instances, "INSTANCE", bufInstance.name, bufInstance)
			log.Info().Msg("module instance successfully parsed")
		case beginMeasurementToken:
			bufMeasurement, err = parseMeasurement(tok)
			if err != nil {
				log.Err(err).Msg("module measurement could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.Measurements, "MEASUREMENT", bufMeasurement.name, bufMeasurement)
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
			keep(&myModule, myModule.RecordLayouts, "RECORD_LAYOUT", bufRecordLayout.Name, bufRecordLayout)
			log.Info().Msg("module recordLayout successfully parsed")
		case beginTransformerToken:
			bufTransformer, err = parseTransformer(tok)
			if err != nil {
				log.Err(err).Msg("module transformer could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.transformers, "TRANSFORMER", bufTransformer.name, bufTransformer)
			log.Info().Msg("module transformer successfully parsed")
		case beginTypeDefAxisToken:
			bufTypeDefAxis, err = parseTypeDefAxis(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefAxis could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.typeDefAxis, "TYPEDEF_AXIS", bufTypeDefAxis.name, bufTypeDefAxis)
			log.Info().Msg("module typeDefAxis successfully parsed")
		case beginTypeDefBlobToken:
			bufTypeDefBlob, err = parseTypeDefBlob(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefBlob could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.typeDefBlobs, "TYPEDEF_BLOB", bufTypeDefBlob.name, bufTypeDefBlob)
			log.Info().Msg("module typeDefBlob successfully parsed")
		case beginTypeDefCharacteristicToken:
			bufTypeDefCharacteristic, err = parseTypeDefCharacteristic(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefCharacteristic could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.typeDefCharacteristics, "TYPEDEF_CHARACTERISTIC", bufTypeDefCharacteristic.name, bufTypeDefCharacteristic)
			log.Info().Msg("module typeDefCharacteristic successfully parsed")
		case beginTypeDefMeasurementToken:
			bufTypeDefMeasurement, err = parseTypeDefMeasurement(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefMeasurement could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.typeDefMeasurements, "TYPEDEF_MEASUREMENT", bufTypeDefMeasurement.name, bufTypeDefMeasurement)
			log.Info().Msg("module typeDefMeasurement successfully parsed")
		case beginTypeDefStructureToken:
			bufTypeDefStructure, err = parseTypeDefStructure(tok)
			if err != nil {
				log.Err(err).Msg("module typeDefStructure could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.typeDefStructures, "TYPEDEF_STRUCTURE", bufTypeDefStructure.name, bufTypeDefStructure)
			log.Info().Msg("module typeDefStructure successfully parsed")
		case beginUnitToken:
			bufUnit, err = parseUnit(tok)
			if err != nil {
				log.Err(err).Msg("module unit could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.Units, "UNIT", bufUnit.name, bufUnit)
			log.Info().Msg("module unit successfully parsed")
		case beginUserRightsToken:
			bufUserRights, err = parseUserRights(tok)
			if err != nil {
				log.Err(err).Msg("module userRights could not be parsed")
				break forLoop
			}
			keep(&myModule, myModule.userRights, "USER_RIGHTS", bufUserRights.userLevelId, bufUserRights)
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
	entryIndex := tok.index
	//Bulk init of an average number of objects contained in a modern a2l-file.
	log.Info().Msg("creating maps for module subtypes")
	myModule := Module{a2mlCache: &a2mlCache{}}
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
	err := parseModuleHead(tok, &myModule)
	if err != nil {
		log.Err(err).Msg("module could not be parsed")
		myModule.prepareLayouts()
		return myModule, err
	}
	var startIndex int
	var endIndex int
	startIndex = tok.index

	log.Info().Int("startIndex", startIndex).Msg("MODULE begins at index")
	//find the first /end MODULE token; the tokenizer already recorded it
	if tokenList == nil && endModuleIndex >= 0 && endModuleIndex < tokenCount() && tokenAt(endModuleIndex) == endModuleToken {
		endIndex = endModuleIndex
	} else {
		for i := 0; i < tokenCount(); i++ {
			if tokenAt(i) == endModuleToken {
				endIndex = i
				break
			}
		}
	}
	if endIndex <= startIndex {
		err = errors.New("no '/end module' token found")
		myModule.prepareLayouts()
		return myModule, err
	}
	log.Info().Int("endIndex", endIndex).Msg("MODULE ends at index")
	ranges := moduleRanges(startIndex, endIndex, numProc)
	if len(ranges) == 0 {
		// nothing to share out, or blocks that are not closed: the
		// sequential parser reads it, and says what is wrong with it
		tok.index = entryIndex
		return parseModule(tok)
	}
	wgParsers := new(sync.WaitGroup)
	wgParsers.Add(len(ranges))
	// every parser goroutine sends its objects in batches to the collectors
	parts := make([]moduleParts, len(ranges))
	collectors := startCollectors(&myModule, parts)
	for i, r := range ranges {
		log.Info().Msg(("goroutine " + fmt.Sprint(i) + " starting index: " + fmt.Sprint(r[0]) + " until end at index: " + fmt.Sprint(r[1]) + " of " + fmt.Sprint(endIndex)))
		go parseModuleMainLoop(wgParsers, r[0], r[1], &parts[i])
	}
	wgParsers.Wait()
	collectors.finish()
	for i := range parts {
		if parts[i].overrun {
			// An object did not end where the next goroutine started:
			// the blocks inside it are not closed in pairs, so what the
			// tokenizer took for the start of an object was none.
			log.Warn().Msg("blocks of the module are not closed in pairs, parsing it sequentially")
			tok.index = entryIndex
			return parseModule(tok)
		}
	}
	if collectors.dups > 0 {
		// duplicate names: only sequential parsing keeps the file order
		// (the last definition wins) deterministically
		log.Warn().Int32("duplicates", collectors.dups).Msg("duplicate object names in module, parsing it sequentially")
		tok.index = entryIndex
		return parseModule(tok)
	}
	mergeModuleParts(&myModule, parts)

	tok.index = endIndex
	if len(myModule.errors) > 0 {
		err = myModule.errors[0]
		log.Warn().Int("Number of errors", len(myModule.errors)).Msg("error while parsing module in parallel")
	}
	myModule.prepareLayouts()
	return myModule, err
}

// moduleRanges splits the module body (tokens after startIndex up to the
// "/end MODULE" at endIndex) into at most n token ranges of similar size for
// the parser goroutines. A range [min, max] makes a goroutine parse the
// objects that start after min until its index reaches max.
//
// Each range begins right before the start of a module level object, which
// the tokenizer found, so no goroutine starts inside an object. There are
// no ranges when the tokenizer found no such start: the module holds no
// object, or its blocks are not closed.
func moduleRanges(startIndex, endIndex, n int) [][2]int {
	var starts []int32
	if tokenList == nil {
		lo := sort.Search(len(moduleObjectStarts), func(i int) bool { return int(moduleObjectStarts[i]) > startIndex })
		hi := sort.Search(len(moduleObjectStarts), func(i int) bool { return int(moduleObjectStarts[i]) >= endIndex })
		starts = moduleObjectStarts[lo:hi]
	}
	if len(starts) == 0 {
		return nil
	}
	// first object start at or after each even split point
	var firsts []int
	for i := 0; i < n; i++ {
		target := startIndex + (endIndex-startIndex)*i/n
		k := sort.Search(len(starts), func(j int) bool { return int(starts[j]) >= target })
		if k == len(starts) {
			break
		}
		if i == 0 {
			k = 0
		}
		if len(firsts) == 0 || int(starts[k]) > firsts[len(firsts)-1] {
			firsts = append(firsts, int(starts[k]))
		}
	}
	ranges := make([][2]int, len(firsts))
	for i, f := range firsts {
		maxIndex := endIndex
		if i+1 < len(firsts) {
			maxIndex = firsts[i+1] - 1
		}
		minIndex := f - 1
		if i == 0 {
			// what stands between the head of the module and its first
			// object is read too: a keyword there is an error
			minIndex = startIndex
		}
		ranges[i] = [2]int{minIndex, maxIndex}
	}
	return ranges
}

// parseModuleMainLoop is used by the parseModuleMultithreaded function to run the module parser in individual goroutines
func parseModuleMainLoop(wg *sync.WaitGroup, minIndex int, maxIndex int, parts *moduleParts) {

	defer wg.Done()
	defer parts.flush() // deferred calls run in reverse order: flush before wg.Done

	tg := tokenGenerator{}
	defer func() { parts.overrun = tg.index > maxIndex }()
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
			parts.axisPts.add(bufAxisPts)
			log.Info().Msg("module axisPts successfully parsed")
		case beginBlobToken:
			bufBlob, err = parseBlob(&tg)
			if err != nil {
				log.Err(err).Msg("module blob could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.blob.add(bufBlob)
			log.Info().Msg("module blob successfully parsed")
		case beginCharacteristicToken:
			bufCharacteristic, err = parseCharacteristic(&tg)
			if err != nil {
				log.Err(err).Msg("module characteristic could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.characteristic.add(bufCharacteristic)
			log.Info().Msg("module characteristic successfully parsed")
		case beginCompuMethodToken:
			bufCompuMethod, err = parseCompuMethod(&tg)
			if err != nil {
				log.Err(err).Msg("module compuMethod could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuMethod.add(bufCompuMethod)
			log.Info().Msg("module compuMethod successfully parsed")
		case beginCompuTabToken:
			bufCompuTab, err = parseCompuTab(&tg)
			if err != nil {
				log.Err(err).Msg("module compuTab could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuTab.add(bufCompuTab)
			log.Info().Msg("module compuTab successfully parsed")
		case beginCompuVtabToken:
			bufCompuVtab, err = parseCompuVtab(&tg)
			if err != nil {
				log.Err(err).Msg("module compuVtab could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuVtab.add(bufCompuVtab)
			log.Info().Msg("module compuVtab successfully parsed")
		case beginCompuVtabRangeToken:
			bufCompuVtabRange, err = parseCompuVtabRange(&tg)
			if err != nil {
				log.Err(err).Msg("module compuVtabRange could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.compuVtabRange.add(bufCompuVtabRange)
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
			parts.function.add(bufFunction)
			log.Info().Msg("module function successfully parsed")
		case beginGroupToken:
			bufGroup, err = parseGroup(&tg)
			if err != nil {
				log.Err(err).Msg("module group could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.group.add(bufGroup)
			log.Info().Msg("module group successfully parsed")
		case beginIfDataToken:
			bufIfData, err = parseIfData(&tg)
			if err != nil {
				log.Err(err).Msg("module ifData could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.ifData.add(bufIfData)
			log.Info().Msg("module ifData successfully parsed")
		case beginInstanceToken:
			bufInstance, err = parseInstance(&tg)
			if err != nil {
				log.Err(err).Msg("module instance could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.instance.add(bufInstance)
			log.Info().Msg("module instance successfully parsed")
		case beginMeasurementToken:
			bufMeasurement, err = parseMeasurement(&tg)
			if err != nil {
				log.Err(err).Msg("module measurement could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.measurement.add(bufMeasurement)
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
			parts.recordLayout.add(bufRecordLayout)
			log.Info().Msg("module recordLayout successfully parsed")
		case beginTransformerToken:
			bufTransformer, err = parseTransformer(&tg)
			if err != nil {
				log.Err(err).Msg("module transformer could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.transformer.add(bufTransformer)
			log.Info().Msg("module transformer successfully parsed")
		case beginTypeDefAxisToken:
			bufTypeDefAxis, err = parseTypeDefAxis(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefAxis could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefAxis.add(bufTypeDefAxis)
			log.Info().Msg("module typeDefAxis successfully parsed")
		case beginTypeDefBlobToken:
			bufTypeDefBlob, err = parseTypeDefBlob(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefBlob could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefBlob.add(bufTypeDefBlob)
			log.Info().Msg("module typeDefBlob successfully parsed")
		case beginTypeDefCharacteristicToken:
			bufTypeDefCharacteristic, err = parseTypeDefCharacteristic(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefCharacteristic could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefCharacteristic.add(bufTypeDefCharacteristic)
			log.Info().Msg("module typeDefCharacteristic successfully parsed")
		case beginTypeDefMeasurementToken:
			bufTypeDefMeasurement, err = parseTypeDefMeasurement(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefMeasurement could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefMeasurement.add(bufTypeDefMeasurement)
			log.Info().Msg("module typeDefMeasurement successfully parsed")
		case beginTypeDefStructureToken:
			bufTypeDefStructure, err = parseTypeDefStructure(&tg)
			if err != nil {
				log.Err(err).Msg("module typeDefStructure could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.typeDefStructure.add(bufTypeDefStructure)
			log.Info().Msg("module typeDefStructure successfully parsed")
		case beginUnitToken:
			bufUnit, err = parseUnit(&tg)
			if err != nil {
				log.Err(err).Msg("module unit could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.unit.add(bufUnit)
			log.Info().Msg("module unit successfully parsed")
		case beginUserRightsToken:
			bufUserRights, err = parseUserRights(&tg)
			if err != nil {
				log.Err(err).Msg("module userRights could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			}
			parts.userRights.add(bufUserRights)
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
				err = errors.New("unexpected end of file")
				log.Err(err).Msg("module could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			} else if tg.current() == endModuleToken {
				break forLoop
			} else if isKeyword(tg.current()) {
				// as the sequential parser: a keyword that does not belong here
				err = errors.New("unexpected token " + tg.current())
				log.Err(err).Msg("module could not be parsed")
				parts.errors = append(parts.errors, err)
				break forLoop
			} else if tg.index >= maxIndex {
				break forLoop
			}
		}
	}
}

// parseBatchSize is the number of objects a parser goroutine sends at once.
// Sending batches instead of single objects divides the channel operations
// (and their lock contention on many cores) by this factor, while the
// collectors still fill the maps concurrently with parsing.
const parseBatchSize = 256

// batcher buffers objects of one type and sends them in batches. Emptied
// batches come back from the collector through free and are reused, so the
// large batch buffers are not allocated (and zeroed) again and again.
type batcher[T any] struct {
	buf  []T
	ch   chan []T
	free chan []T
}

func (b *batcher[T]) add(x T) {
	if b.buf == nil {
		select {
		case b.buf = <-b.free:
		default:
			b.buf = make([]T, 0, parseBatchSize)
		}
	}
	b.buf = append(b.buf, x)
	if len(b.buf) == parseBatchSize {
		b.ch <- b.buf
		b.buf = nil
	}
}

func (b *batcher[T]) flush() {
	if len(b.buf) > 0 {
		b.ch <- b.buf
		b.buf = nil
	}
}

// collect inserts all batches of one object type into its module map.
// Batches of different goroutines arrive in no particular order, so for a
// name that occurs twice the winner would be random; such duplicates are
// counted in dups and make the caller fall back to sequential parsing.
func collect[T any](wg *sync.WaitGroup, ch chan []T, free chan []T, dst map[string]T, key func(*T) string, dups *int32) {
	defer wg.Done()
	var zero T
	for batch := range ch {
		for i := range batch {
			n := len(dst)
			dst[key(&batch[i])] = batch[i]
			if len(dst) == n {
				atomic.AddInt32(dups, 1)
			}
			batch[i] = zero // drop references so the reused buffer does not keep objects alive
		}
		select {
		case free <- batch[:0]:
		default:
		}
	}
}

// moduleParts is the output of one parser goroutine: batchers for the object
// types stored in maps, slices for the per-module singletons and errors.
type moduleParts struct {
	axisPts               batcher[axisPts]
	blob                  batcher[blob]
	characteristic        batcher[Characteristic]
	compuMethod           batcher[CompuMethod]
	compuTab              batcher[CompuTab]
	compuVtab             batcher[CompuVTab]
	compuVtabRange        batcher[CompuVTabRange]
	function              batcher[function]
	group                 batcher[group]
	ifData                batcher[IfData]
	measurement           batcher[measurement]
	recordLayout          batcher[RecordLayout]
	instance              batcher[instance]
	transformer           batcher[transformer]
	typeDefAxis           batcher[typeDefAxis]
	typeDefBlob           batcher[typeDefBlob]
	typeDefCharacteristic batcher[typeDefCharacteristic]
	typeDefMeasurement    batcher[typeDefMeasurement]
	typeDefStructure      batcher[typeDefStructure]
	unit                  batcher[unit]
	userRights            batcher[userRights]
	a2ml                  []a2ml
	frame                 []frame
	modCommon             []modCommon
	modPar                []modPar
	variantCoding         []variantCoding
	errors                []error
	// overrun: the goroutine read past the end of its range
	overrun               bool
}

func (p *moduleParts) flush() {
	p.axisPts.flush()
	p.blob.flush()
	p.characteristic.flush()
	p.compuMethod.flush()
	p.compuTab.flush()
	p.compuVtab.flush()
	p.compuVtabRange.flush()
	p.function.flush()
	p.group.flush()
	p.ifData.flush()
	p.measurement.flush()
	p.recordLayout.flush()
	p.instance.flush()
	p.transformer.flush()
	p.typeDefAxis.flush()
	p.typeDefBlob.flush()
	p.typeDefCharacteristic.flush()
	p.typeDefMeasurement.flush()
	p.typeDefStructure.flush()
	p.unit.flush()
	p.userRights.flush()
}

// collectors owns one channel and one collector goroutine per object type.
type collectors struct {
	axisPts                   chan []axisPts
	axisPtsFree               chan []axisPts
	blob                      chan []blob
	blobFree                  chan []blob
	characteristic            chan []Characteristic
	characteristicFree        chan []Characteristic
	compuMethod               chan []CompuMethod
	compuMethodFree           chan []CompuMethod
	compuTab                  chan []CompuTab
	compuTabFree              chan []CompuTab
	compuVtab                 chan []CompuVTab
	compuVtabFree             chan []CompuVTab
	compuVtabRange            chan []CompuVTabRange
	compuVtabRangeFree        chan []CompuVTabRange
	function                  chan []function
	functionFree              chan []function
	group                     chan []group
	groupFree                 chan []group
	ifData                    chan []IfData
	ifDataFree                chan []IfData
	measurement               chan []measurement
	measurementFree           chan []measurement
	recordLayout              chan []RecordLayout
	recordLayoutFree          chan []RecordLayout
	instance                  chan []instance
	instanceFree              chan []instance
	transformer               chan []transformer
	transformerFree           chan []transformer
	typeDefAxis               chan []typeDefAxis
	typeDefAxisFree           chan []typeDefAxis
	typeDefBlob               chan []typeDefBlob
	typeDefBlobFree           chan []typeDefBlob
	typeDefCharacteristic     chan []typeDefCharacteristic
	typeDefCharacteristicFree chan []typeDefCharacteristic
	typeDefMeasurement        chan []typeDefMeasurement
	typeDefMeasurementFree    chan []typeDefMeasurement
	typeDefStructure          chan []typeDefStructure
	typeDefStructureFree      chan []typeDefStructure
	unit                      chan []unit
	unitFree                  chan []unit
	userRights                chan []userRights
	userRightsFree            chan []userRights
	wg                        sync.WaitGroup
	dups                      int32 // objects whose name was already in their map
}

func startCollectors(myModule *Module, parts []moduleParts) *collectors {
	c := &collectors{}
	buf := 2 * len(parts)
	c.axisPts = make(chan []axisPts, buf)
	c.axisPtsFree = make(chan []axisPts, buf)
	c.blob = make(chan []blob, buf)
	c.blobFree = make(chan []blob, buf)
	c.characteristic = make(chan []Characteristic, buf)
	c.characteristicFree = make(chan []Characteristic, buf)
	c.compuMethod = make(chan []CompuMethod, buf)
	c.compuMethodFree = make(chan []CompuMethod, buf)
	c.compuTab = make(chan []CompuTab, buf)
	c.compuTabFree = make(chan []CompuTab, buf)
	c.compuVtab = make(chan []CompuVTab, buf)
	c.compuVtabFree = make(chan []CompuVTab, buf)
	c.compuVtabRange = make(chan []CompuVTabRange, buf)
	c.compuVtabRangeFree = make(chan []CompuVTabRange, buf)
	c.function = make(chan []function, buf)
	c.functionFree = make(chan []function, buf)
	c.group = make(chan []group, buf)
	c.groupFree = make(chan []group, buf)
	c.ifData = make(chan []IfData, buf)
	c.ifDataFree = make(chan []IfData, buf)
	c.measurement = make(chan []measurement, buf)
	c.measurementFree = make(chan []measurement, buf)
	c.recordLayout = make(chan []RecordLayout, buf)
	c.recordLayoutFree = make(chan []RecordLayout, buf)
	c.instance = make(chan []instance, buf)
	c.instanceFree = make(chan []instance, buf)
	c.transformer = make(chan []transformer, buf)
	c.transformerFree = make(chan []transformer, buf)
	c.typeDefAxis = make(chan []typeDefAxis, buf)
	c.typeDefAxisFree = make(chan []typeDefAxis, buf)
	c.typeDefBlob = make(chan []typeDefBlob, buf)
	c.typeDefBlobFree = make(chan []typeDefBlob, buf)
	c.typeDefCharacteristic = make(chan []typeDefCharacteristic, buf)
	c.typeDefCharacteristicFree = make(chan []typeDefCharacteristic, buf)
	c.typeDefMeasurement = make(chan []typeDefMeasurement, buf)
	c.typeDefMeasurementFree = make(chan []typeDefMeasurement, buf)
	c.typeDefStructure = make(chan []typeDefStructure, buf)
	c.typeDefStructureFree = make(chan []typeDefStructure, buf)
	c.unit = make(chan []unit, buf)
	c.unitFree = make(chan []unit, buf)
	c.userRights = make(chan []userRights, buf)
	c.userRightsFree = make(chan []userRights, buf)
	for i := range parts {
		parts[i].axisPts.ch = c.axisPts
		parts[i].axisPts.free = c.axisPtsFree
		parts[i].blob.ch = c.blob
		parts[i].blob.free = c.blobFree
		parts[i].characteristic.ch = c.characteristic
		parts[i].characteristic.free = c.characteristicFree
		parts[i].compuMethod.ch = c.compuMethod
		parts[i].compuMethod.free = c.compuMethodFree
		parts[i].compuTab.ch = c.compuTab
		parts[i].compuTab.free = c.compuTabFree
		parts[i].compuVtab.ch = c.compuVtab
		parts[i].compuVtab.free = c.compuVtabFree
		parts[i].compuVtabRange.ch = c.compuVtabRange
		parts[i].compuVtabRange.free = c.compuVtabRangeFree
		parts[i].function.ch = c.function
		parts[i].function.free = c.functionFree
		parts[i].group.ch = c.group
		parts[i].group.free = c.groupFree
		parts[i].ifData.ch = c.ifData
		parts[i].ifData.free = c.ifDataFree
		parts[i].measurement.ch = c.measurement
		parts[i].measurement.free = c.measurementFree
		parts[i].recordLayout.ch = c.recordLayout
		parts[i].recordLayout.free = c.recordLayoutFree
		parts[i].instance.ch = c.instance
		parts[i].instance.free = c.instanceFree
		parts[i].transformer.ch = c.transformer
		parts[i].transformer.free = c.transformerFree
		parts[i].typeDefAxis.ch = c.typeDefAxis
		parts[i].typeDefAxis.free = c.typeDefAxisFree
		parts[i].typeDefBlob.ch = c.typeDefBlob
		parts[i].typeDefBlob.free = c.typeDefBlobFree
		parts[i].typeDefCharacteristic.ch = c.typeDefCharacteristic
		parts[i].typeDefCharacteristic.free = c.typeDefCharacteristicFree
		parts[i].typeDefMeasurement.ch = c.typeDefMeasurement
		parts[i].typeDefMeasurement.free = c.typeDefMeasurementFree
		parts[i].typeDefStructure.ch = c.typeDefStructure
		parts[i].typeDefStructure.free = c.typeDefStructureFree
		parts[i].unit.ch = c.unit
		parts[i].unit.free = c.unitFree
		parts[i].userRights.ch = c.userRights
		parts[i].userRights.free = c.userRightsFree
	}
	c.wg.Add(1)
	go collect(&c.wg, c.axisPts, c.axisPtsFree, myModule.AxisPts, func(x *axisPts) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.blob, c.blobFree, myModule.blobs, func(x *blob) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.characteristic, c.characteristicFree, myModule.Characteristics, func(x *Characteristic) string { return x.Name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.compuMethod, c.compuMethodFree, myModule.CompuMethods, func(x *CompuMethod) string { return x.Name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.compuTab, c.compuTabFree, myModule.CompuTabs, func(x *CompuTab) string { return x.Name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.compuVtab, c.compuVtabFree, myModule.CompuVTabs, func(x *CompuVTab) string { return x.Name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.compuVtabRange, c.compuVtabRangeFree, myModule.CompuVTabRanges, func(x *CompuVTabRange) string { return x.Name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.function, c.functionFree, myModule.Functions, func(x *function) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.group, c.groupFree, myModule.Groups, func(x *group) string { return x.groupName }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.ifData, c.ifDataFree, myModule.ifData, func(x *IfData) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.measurement, c.measurementFree, myModule.Measurements, func(x *measurement) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.recordLayout, c.recordLayoutFree, myModule.RecordLayouts, func(x *RecordLayout) string { return x.Name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.instance, c.instanceFree, myModule.instances, func(x *instance) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.transformer, c.transformerFree, myModule.transformers, func(x *transformer) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.typeDefAxis, c.typeDefAxisFree, myModule.typeDefAxis, func(x *typeDefAxis) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.typeDefBlob, c.typeDefBlobFree, myModule.typeDefBlobs, func(x *typeDefBlob) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.typeDefCharacteristic, c.typeDefCharacteristicFree, myModule.typeDefCharacteristics, func(x *typeDefCharacteristic) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.typeDefMeasurement, c.typeDefMeasurementFree, myModule.typeDefMeasurements, func(x *typeDefMeasurement) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.typeDefStructure, c.typeDefStructureFree, myModule.typeDefStructures, func(x *typeDefStructure) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.unit, c.unitFree, myModule.Units, func(x *unit) string { return x.name }, &c.dups)
	c.wg.Add(1)
	go collect(&c.wg, c.userRights, c.userRightsFree, myModule.userRights, func(x *userRights) string { return x.userLevelId }, &c.dups)
	return c
}

// finish closes the channels after all parsers are done and waits for the collectors.
func (c *collectors) finish() {
	close(c.axisPts)
	close(c.blob)
	close(c.characteristic)
	close(c.compuMethod)
	close(c.compuTab)
	close(c.compuVtab)
	close(c.compuVtabRange)
	close(c.function)
	close(c.group)
	close(c.ifData)
	close(c.measurement)
	close(c.recordLayout)
	close(c.instance)
	close(c.transformer)
	close(c.typeDefAxis)
	close(c.typeDefBlob)
	close(c.typeDefCharacteristic)
	close(c.typeDefMeasurement)
	close(c.typeDefStructure)
	close(c.unit)
	close(c.userRights)
	c.wg.Wait()
}

// mergeModuleParts takes over the per-module singletons and the errors.
func mergeModuleParts(myModule *Module, parts []moduleParts) {
	for i := range parts {
		if n := len(parts[i].a2ml); n > 0 {
			myModule.a2ml = parts[i].a2ml[n-1]
		}
	}
	for i := range parts {
		if n := len(parts[i].frame); n > 0 {
			myModule.frame = parts[i].frame[n-1]
		}
	}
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
	for i := range parts {
		if n := len(parts[i].variantCoding); n > 0 {
			myModule.variantCoding = parts[i].variantCoding[n-1]
		}
	}
	for i := range parts {
		myModule.errors = append(myModule.errors, parts[i].errors...)
	}
}
