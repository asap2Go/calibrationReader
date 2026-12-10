package a2l

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
)

//transformer may represent a voluminous description.
//Its purpose is to be e.g. an application note which explains the function of an identifier for the calibration engineer.
type transformer struct {
	name                  string
	nameSet               bool
	version               string
	versionSet            bool
	executable32          string
	executable32Set       bool
	executable64          string
	executable64Set       bool
	timeOut               uint32
	timeOutSet            bool
	trigger               triggerEnum
	triggerSet            bool
	inverseTransformer    string
	inverseTransformerSet bool
	transformerInObjects  transformerInObject
	transformerOutObjects transformerOutObject
}

func parseTransformer(tok *tokenGenerator) (transformer, error) {
	t := transformer{}
	var err error
forLoop:
	for {
		switch tok.next() {
		case beginTransformerInObjectsToken:
			t.transformerInObjects, err = parseTransformerInObject(tok)
			if err != nil {
				log.Err(err).Msg("transformer transformerInObjects could not be parsed")
				break forLoop
			}
			log.Info().Msg("transformer transformerInObjects successfully parsed")
		case beginTransformerOutObjectsToken:
			t.transformerOutObjects, err = parseTransformerOutObject(tok)
			if err != nil {
				log.Err(err).Msg("transformer transformerOutObjects could not be parsed")
				break forLoop
			}
			log.Info().Msg("transformer transformerOutObjects successfully parsed")
		default:
			if tok.current() == emptyToken {
				err = errors.New("unexpected end of file")
				log.Err(err).Msg("transformer could not be parsed")
				break forLoop
			} else if tok.current() == endTransformerToken {
				if !t.inverseTransformerSet {
					err = missing(endTransformerToken, t.name, required{"Name", t.nameSet}, required{"Version", t.versionSet}, required{"Executable32", t.executable32Set}, required{"Executable64", t.executable64Set}, required{"TimeOut", t.timeOutSet}, required{"Trigger", t.triggerSet}, required{"InverseTransformer", t.inverseTransformerSet})
					log.Err(err).Msg("transformer could not be parsed")
					break forLoop
				}
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Err(err).Msg("transformer could not be parsed")
				break forLoop
			} else if !t.nameSet {
				t.name = tok.current()
				t.nameSet = true
				log.Info().Msg("transformer name successfully parsed")
			} else if !t.versionSet {
				t.version = tok.current()
				t.versionSet = true
				log.Info().Msg("transformer version successfully parsed")
			} else if !t.executable32Set {
				t.executable32 = tok.current()
				t.executable32Set = true
				log.Info().Msg("transformer executable32 successfully parsed")
			} else if !t.executable64Set {
				t.executable64 = tok.current()
				t.executable64Set = true
				log.Info().Msg("transformer executable64 successfully parsed")
			} else if !t.timeOutSet {
				var buf uint64
				buf, err = strconv.ParseUint(tok.current(), 10, 32)
				if err != nil {
					log.Err(err).Msg("transformer timeOut could not be parsed")
					break forLoop
				}
				t.timeOut = uint32(buf)
				t.timeOutSet = true
				log.Info().Msg("transformer timeOut successfully parsed")
			} else if !t.triggerSet {
				t.trigger, err = parseTriggerEnum(tok)
				if err != nil {
					log.Err(err).Msg("transformer trigger could not be parsed")
					break forLoop
				}
				t.triggerSet = true
				log.Info().Msg("transformer trigger successfully parsed")
			} else if !t.inverseTransformerSet {
				t.inverseTransformer = tok.current()
				t.inverseTransformerSet = true
				log.Info().Msg("transformer inverseTransformer successfully parsed")
			}
		}
	}
	return t, err
}

// TransformerInfo describes a TRANSFORMER: an algorithm outside the ECU, in
// a library of the ECU supplier, that calculates the output objects from the
// input objects. The library is named but never loaded or called here.
type TransformerInfo struct {
	Name    string
	Version string
	// Executable32 and Executable64 are the file names of the 32 bit and
	// 64 bit library, without path; empty when there is none.
	Executable32 string
	Executable64 string
	// TimeoutMs is the longest expected calculation time in milliseconds;
	// 0 means that none is given.
	TimeoutMs uint32
	// Trigger says when the transformer runs: ON_CHANGE (whenever an input
	// object changes) or ON_USER_REQUEST.
	Trigger string
	// Inverse is the name of the TRANSFORMER for the opposite direction, or
	// NO_INVERSE_TRANSFORMER.
	Inverse string
	// InObjects and OutObjects are the names of the adjustable objects the
	// transformer reads and writes, in the order of the A2L.
	InObjects  []string
	OutObjects []string
}

// TransformerNames lists all TRANSFORMER identifiers (sorted).
func (m *Module) TransformerNames() []string {
	names := make([]string, 0, len(m.transformers))
	for n := range m.transformers {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// TransformerInfo returns the description of a TRANSFORMER.
func (m *Module) TransformerInfo(name string) (TransformerInfo, error) {
	t, ok := m.transformers[name]
	if !ok {
		return TransformerInfo{}, fmt.Errorf("TRANSFORMER %q not found", name)
	}
	return TransformerInfo{
		Name:         t.name,
		Version:      unquote(t.version),
		Executable32: unquote(t.executable32),
		Executable64: unquote(t.executable64),
		TimeoutMs:    t.timeOut,
		Trigger:      string(t.trigger),
		Inverse:      t.inverseTransformer,
		InObjects:    append([]string(nil), t.transformerInObjects.identifier...),
		OutObjects:   append([]string(nil), t.transformerOutObjects.identifier...),
	}, nil
}
