// Package calibrationReader reads an ASAP2 description file (A2L) together with
// the matching data file (Intel HEX or Motorola S19) and gives access to the
// calibration values: reading them as internal and physical values, changing
// them and saving the result as a new data file.
//
// The package itself only ties the parts together:
//
//	calib_data.go     ReadCalibration: parses the A2L and the data file in parallel
//	calib_values.go   ReadValues, ReadAllValues, CheckEPK, SegmentCoverage
//	save.go           SaveData: writes a changed memory image as a copy of the data file
//	object_lookup.go  GetObjectByIdent
//	options.go        WithLogger, WithParallelism: the options of the read functions
//	logger.go         SetLogger, LogToFile: the default logger
//	errors.go         ErrNoDataFile, ErrUnsupportedFile
//
// The work is done in the sub packages: a2l (data model, parser, decoding and
// encoding of values), ihex32 and srec19 (data file parsers) and memory (the
// memory image).
//
// Nothing is logged unless a logger is passed with WithLogger, SetLogger or
// LogToFile.
package calibrationReader

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/asap2Go/calibrationReader/v2/a2l"

	"github.com/asap2Go/calibrationReader/v2/ihex32"
	"github.com/asap2Go/calibrationReader/v2/memory"

	"github.com/asap2Go/calibrationReader/v2/srec19"
)

// CalibrationData contains the parsed structs from the a2l as well as the byte data from the hex file
// that are parsed by ReadCalibration()
type CalibrationData struct {
	//A2L defines the Metadata for a given ECU-Project and its corresponding hex file
	A2l a2l.A2L
	//ModuleIndex defines which module within the a2l file is being used. Default is 0
	ModuleIndex uint8
	//Memory contains the flashable data for the ecu as sorted, contiguous segments
	//(one byte of memory per data byte). Use Memory.ReadBytes / Memory.Byte to access it,
	//or HexMap() if code still needs the former address → byte map.
	Memory *memory.Image
}

// HexMap returns the data as the former map[uint32]byte representation.
// It is built on every call and costs roughly 15 bytes per data byte;
// prefer Memory for new code.
func (cd *CalibrationData) HexMap() map[uint32]byte {
	if cd.Memory == nil {
		return map[uint32]byte{}
	}
	return cd.Memory.ToMap()
}

// ReadCalibration takes filepaths to the a2l file and the hex file,
// parses them in parallel and returns a CalibrationData struct.
// It logs nothing unless a logger was given with WithLogger or set with
// SetLogger or LogToFile.
func ReadCalibration(a2lFilePath string, hexFilePath string, opts ...Option) (CalibrationData, error) {
	var cd CalibrationData
	s := settingsOf(opts)
	log := s.log()
	//set ModuleIndex to zero as default as it covers 99% of use cases.
	cd.ModuleIndex = 0

	//set up channels for concurrent parsing of a2l and hex file as well as for the communication of potential parsing errors.
	var errChan = make(chan error, 2)
	var a2lChan = make(chan a2l.A2L, 1)
	var hexChan = make(chan *memory.Image, 1)

	//wait group to determine when both parsers have finished
	wgReaders := new(sync.WaitGroup)

	//start concurrent parsers as individual go routines
	wgReaders.Add(2)
	go readA2L(wgReaders, a2lChan, errChan, a2lFilePath, s)
	go readHex(wgReaders, hexChan, errChan, hexFilePath, s)
	//and wait until they're done
	wgReaders.Wait()
	//error channel is closed here while the other two channels are closed in the goroutines that use them exclusively.
	//this is safe because the a2l and hex channels are closed after a potential error message has been sent via the error channel.
	//meaning the waitgroup wgReaders blocks until all sending operations on the error channel are over.
	close(errChan)

	//check if any errors have occured within the readers
	//only the first error is returned

	var firstErr error
	if len(errChan) > 0 {
		for e := range errChan {
			if e != nil {
				firstErr = e
				log.Error("parser encountered an error", "err", e)
			}
		}
		return cd, firstErr
	}
	//in case no errors occured then read from the closed channels
	cd.A2l = <-a2lChan
	cd.Memory = <-hexChan

	return cd, nil
}

// readA2L is a helper function intended to be run in a separate go routine to call the a2l parser
// in order to be able to parse hex and a2l in parallel
func readA2L(wg *sync.WaitGroup, ca chan a2l.A2L, ce chan error, a2lFilePath string, s settings) {
	defer wg.Done()
	log := s.log()
	a, err := a2l.ParseFromFile(a2lFilePath, s.a2l()...)
	if err != nil {
		log.Error("could not parse a2l:", "err", err)
		ce <- err //send an error via channel to signal it to the main thread
		close(ca)
	} else {
		ca <- a
		close(ca) //send the successfully parsed a2l structure to the main thread
		log.Debug("parsed a2l file")
	}
}

// readHex is a helper function intended to be run in a separate go routine to call the hex parser
// in order to be able to parse hex and a2l in parallel
func readHex(wg *sync.WaitGroup, ch chan *memory.Image, ce chan error, hexFilePath string, s settings) {
	defer wg.Done()
	defer close(ch)
	log := s.log()
	h, err := readDataFile(hexFilePath, s)
	if err != nil {
		log.Error("could not parse hex:", "err", err)
		ce <- err //send an error via channel to signal it to the main thread
		return
	}
	ch <- h //send the successfully parsed memory image to the main thread
	log.Debug("parsed hex file")
}

// ReadDataFile reads a data file without a description file. The kind of
// file is taken from the extension of its name, in any letter case: ".hex"
// is read as Intel HEX, ".s19" as Motorola S19.
func ReadDataFile(path string, opts ...Option) (*memory.Image, error) {
	return readDataFile(path, settingsOf(opts))
}

func readDataFile(path string, s settings) (*memory.Image, error) {
	// only the extension counts: data.hex.bak is no HEX file, and the
	// name of a folder does not make a file one
	switch strings.ToLower(filepath.Ext(path)) {
	case ".hex":
		return ihex32.ReadFile(path, s.ihex32()...)
	case ".s19":
		return srec19.ReadFile(path, s.srec19()...)
	}
	return nil, ErrUnsupportedFile
}

// ReadDescription parses an A2L file without a data file. Everything the
// description says can be read from the result; reading values reports that
// no data file is loaded. A data file can be added later by setting Memory,
// for example to the result of ReadDataFile.
func ReadDescription(a2lFilePath string, opts ...Option) (CalibrationData, error) {
	var cd CalibrationData
	s := settingsOf(opts)
	a, err := a2l.ParseFromFile(a2lFilePath, s.a2l()...)
	if err != nil {
		s.log().Error("could not parse a2l:", "err", err)
		return cd, err
	}
	cd.A2l = a
	return cd, nil
}
