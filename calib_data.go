/*reads characteristics information from a2l and fills it with the data from a hex file. At least that is the plan.
Currently it can parse a2l-files as well as the corresponding IntelHex32 or Motorola S19 files. And it is quite fast at that.
At the moment a real world A2L(80MB) with its corresponding Hex File(10MB) will be parsed in less than a second.
But it still lacks the last bit of work which is implementing the methods for
axis_pts, axis_descr, record_layout and fnc_values in order to understand the memory layout and position of a specific characteristic.
This is somewhat of a convoluted mess in the a2l standard due to its historic growth and will be implemented when I have a little more spare time.
The only dependency outside the go standard library is currently zerolog.*/

package calibrationReader

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/asap2Go/calibrationReader/a2l"

	"github.com/asap2Go/calibrationReader/ihex32"
	"github.com/asap2Go/calibrationReader/memory"

	"github.com/asap2Go/calibrationReader/srec19"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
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
// parses them in parallel and returns a CalibrationData struct
func ReadCalibration(a2lFilePath string, hexFilePath string) (CalibrationData, error) {
	var err error
	var cd CalibrationData
	//set ModuleIndex to zero as default as it covers 99% of use cases.
	cd.ModuleIndex = 0

	//set up channels for concurrent parsing of a2l and hex file as well as for the communication of potential parsing errors.
	var errChan = make(chan error, 2)
	var a2lChan = make(chan a2l.A2L, 1)
	var hexChan = make(chan *memory.Image, 1)

	//wait group to determine when both parsers have finished
	wgReaders := new(sync.WaitGroup)

	//initialize logging
	err = configureLogger()
	if err != nil {
		log.Err(err).Msg("could not create logger:")
		return cd, err
	}
	//Log Level per Default is warning as info and debug lead to excessive log files
	//and should only be used for debugging.
	zerolog.SetGlobalLevel(zerolog.WarnLevel)

	//start concurrent parsers as individual go routines
	wgReaders.Add(2)
	go readA2L(wgReaders, a2lChan, errChan, a2lFilePath)
	go readHex(wgReaders, hexChan, errChan, hexFilePath)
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
			}
			log.Err(e).Msg("parser encountered an error:")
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
func readA2L(wg *sync.WaitGroup, ca chan a2l.A2L, ce chan error, a2lFilePath string) {
	defer wg.Done()
	a, err := a2l.ParseFromFile(a2lFilePath)
	if err != nil {
		log.Err(err).Msg("could not parse a2l:")
		ce <- err //send an error via channel to signal it to the main thread
		close(ca)
	} else {
		ca <- a
		close(ca) //send the successfully parsed a2l structure to the main thread
		log.Info().Msg("parsed a2l file")
	}
}

// readHex is a helper function intended to be run in a separate go routine to call the hex parser
// in order to be able to parse hex and a2l in parallel
func readHex(wg *sync.WaitGroup, ch chan *memory.Image, ce chan error, hexFilePath string) {
	defer wg.Done()

	//check whether the hex or the s19 parser needs to be used.
	//probably improve this by putting the determination logic into a single unified hex parsing package

	//intel hex
	if strings.Contains(strings.ToLower(hexFilePath), ".hex") {
		h, err := ihex32.ParseFromFile(hexFilePath)
		if err != nil {
			log.Err(err).Msg("could not parse hex:")
			ce <- err //send an error via channel to signal it to the main thread
			close(ch)
		} else {
			ch <- h //send the successfully parsed hex map to the main thread
			close(ch)
			log.Info().Msg("parsed hex file")
		}
		//Motorola S19
	} else if strings.Contains(strings.ToLower(hexFilePath), ".s19") {
		h, err := srec19.ParseFromFile(hexFilePath)
		if err != nil {
			log.Err(err).Msg("could not parse hex:")
			ce <- err //send an error via channel to signal it to the main thread
			close(ch)
		} else {
			ch <- h //send the successfully parsed hex map to the main thread
			close(ch)
			log.Info().Msg("parsed hex file")
		}
	} else {
		err := errors.New("unsupported hex file type")
		log.Err(err).Msg("could not parse hex:")
		ce <- err //send an error via channel to signal it to the main thread
		close(ch)
	}

}

// configureLogger adds a file logger, resets previous log file and does some formatting
func configureLogger() error {
	file, err := os.Create("calibReader.log")
	if err != nil {
		log.Error().Err(err).Msg("could not create calibration reader log-file")
		return err
	}
	fileWriter := zerolog.ConsoleWriter{Out: file, NoColor: true, TimeFormat: time.StampMicro}
	consoleWriter := zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.StampMicro}
	consoleWriter.FormatLevel = func(i interface{}) string {
		return strings.ToUpper(fmt.Sprintf("| %s |", i))
	}
	fileWriter.FormatLevel = func(i interface{}) string {
		return strings.ToUpper(fmt.Sprintf("| %s |", i))
	}
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMicro
	log.Logger = zerolog.New(zerolog.MultiLevelWriter(fileWriter, consoleWriter)).With().Timestamp().Caller().Logger()
	return nil
}

// getRecordLayout tries to retrieve the record layout for a specified characteristic
func (cd *CalibrationData) getRecordLayout(c *a2l.Characteristic) (*a2l.RecordLayout, error) {
	if !c.DepositSet {
		err := errors.New("no deposit set in characteristic " + c.Name)
		log.Err(err).Msg("record layout not found")
		return nil, err
	}
	module := cd.A2l.Project.Modules[cd.ModuleIndex]
	rl, exists := module.RecordLayouts[c.Deposit]
	if !exists {
		err := errors.New("no record layout found for deposit identifier" + c.Deposit + " of characteristic " + c.Name)
		log.Err(err).Msg("record layout not found")
		return nil, err
	}
	return &rl, nil
}

// getNextAlignedAddress takes an adress of a record layout field and its datatype as well as a reference to the record layout itself.
// it computes whether the address given is aligned as defined by the alignemnts within the record layout for the given datatype.
// if the record layout does not provide an alignement the alignment from MOD_COMMON is used.
// if MOD_COMMON does not provide an alignment, then the default values (magic numbers below) are used.
func (cd *CalibrationData) getNextAlignedAddress(address uint32, dte a2l.DataTypeEnum, rl *a2l.RecordLayout) uint32 {
	switch dte {
	case a2l.UBYTE:
		if rl.AlignmentByte.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentByte.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentByte
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(1)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.SBYTE:
		if rl.AlignmentByte.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentByte.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentByte
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(1)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.UWORD:
		if rl.AlignmentWord.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentWord.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentWord
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(2)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.SWORD:
		if rl.AlignmentWord.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentWord.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentWord
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(2)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.ULONG:
		if rl.AlignmentLong.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentLong.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentLong
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(4)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.SLONG:
		if rl.AlignmentLong.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentLong.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentLong
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(4)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.AUint64:
		if rl.AlignmentInt64.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentInt64.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentInt64
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(8)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.AInt64:
		if rl.AlignmentInt64.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentInt64.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentInt64
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(8)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.Float16Ieee:
		if rl.AlignmentFloat16Ieee.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentFloat16Ieee.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentFloat16Ieee
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(2)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.Float32Ieee:
		if rl.AlignmentFloat32Ieee.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentFloat32Ieee.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentFloat32Ieee
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(4)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	case a2l.Float64Ieee:
		if rl.AlignmentFloat64Ieee.AlignmentBorderSet {
			modulo := address % uint32(rl.AlignmentFloat64Ieee.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
		a := cd.A2l.Project.Modules[cd.ModuleIndex].ModCommon.AlignmentFloat64Ieee
		if a.AlignmentBorderSet {
			modulo := address % uint32(a.AlignmentBorder)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		} else {
			modulo := address % uint32(8)
			if modulo != 0 {
				return address + modulo
			} else {
				return address
			}
		}
	default:
		return address
	}
}

// getBytes gets a number of bytes (length) from a given address and returns a byte slice
// if the address cannot be found an error is returned
func (cd *CalibrationData) getBytes(address uint32, length uint32) ([]byte, error) {
	if length%8 != 0 {
		err := errors.New("unexpected number of bits " + strconv.Itoa(int(length)) + ". Expected a multiple of 8.")
		log.Error().Err(err).Msg("invalid length")
		return nil, err
	}
	if cd.Memory == nil {
		return nil, errors.New("no data file loaded")
	}
	return cd.Memory.ReadBytes(address, length/8)
}

// getValuesFromHex Reads all values for ONE specific characteristic and its corresponding record layout from the hex file and converts it to decimal, and physical values.
func getValuesFromHex(cv *CharacteristicValues, cd *CalibrationData) {
	rl, err := cd.getRecordLayout(cv.characteristic)
	if err != nil {
		log.Err(err).Msg("record layout for identifier '" + cv.characteristic.Deposit + "' not found")
	}

	//determine relative positions of each field of the record layout struct
	relPos, err := rl.GetRecordLayoutRelativePositions()
	if err != nil {
		log.Err(err).Msg("could not retrieve positions for record layout '" + cv.characteristic.Deposit + "'")
	}
	rl.RelativePositions = relPos

	//curPos tracks the current position within the deposit structure as an uint32 address
	//with each field that gets parsed from the hex file curPos is incremented by the length of the datastructure.
	var curPos uint32
	//determine the start address of the characteristic
	curPos, err = cd.convertStringToUint32Address(cv.characteristic.Address)
	if err != nil {
		log.Err(err).Msg("could not convert address of characteristic '" + cv.characteristic.Name + "'")
	}

	for _, field := range cv.recordLayout.RelativePositions {
		switch field {
		case "AxisPtsX":
			cv.AxisXValues, err = cv.getAxisPointsX(cd, rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get values for X-Axis of characteristic '" + cv.characteristic.Name + "'")
			}
		case "AxisPtsY":
			cv.AxisYValues, err = cv.getAxisPointsY(cd, rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get values for Y-Axis of characteristic '" + cv.characteristic.Name + "'")
			}
		case "AxisPtsZ":
			cv.AxisZValues, err = cv.getAxisPointsZ(cd, rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get values for Z-Axis of characteristic '" + cv.characteristic.Name + "'")
			}
		case "AxisPts4":
			cv.Axis4Values, err = cv.getAxisPoints4(cd, rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get values for 4-Axis of characteristic '" + cv.characteristic.Name + "'")
			}
		case "AxisPts5":
			cv.Axis5Values, err = cv.getAxisPoints5(cd, rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get values for 5-Axis of characteristic '" + cv.characteristic.Name + "'")
			}
		case "AxisRescaleX":
			//To-Do?
			err = errors.New("undefined case in record layout")
			log.Err(err).Msg("axisRescaleX not implemented")
		case "DistOpX":
			cv.distOpXValue, err = cd.getDistOpX(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for distOpX of characteristic '" + cv.characteristic.Name + "'")
			}
		case "DistOpY":
			cv.distOpYValue, err = cd.getDistOpY(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for distOpY of characteristic '" + cv.characteristic.Name + "'")
			}
		case "DistOpZ":
			cv.distOpZValue, err = cd.getDistOpZ(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for distOpZ of characteristic '" + cv.characteristic.Name + "'")
			}
		case "DistOp4":
			cv.distOp4Value, err = cd.getDistOp4(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for distOp4 of characteristic '" + cv.characteristic.Name + "'")
			}
		case "DistOp5":
			cv.distOp5Value, err = cd.getDistOp5(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for distOp5 of characteristic '" + cv.characteristic.Name + "'")
			}
		case "FncValues":
			cv.fncValues, err = cd.getFncValues(rl, &curPos, cv)
			if err != nil {
				log.Err(err).Msg("could not get value for fncValues of characteristic '" + cv.characteristic.Name + "'")
			}
		case "Identification":
			cv.identificationValue, err = cd.getIdentification(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for identification of characteristic '" + cv.characteristic.Name + "'")
			}
		case "NoAxisPtsX":
			cv.noAxisPtsXValue, err = cd.getNoAxisPtsX(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for noAxisPtsX of characteristic '" + cv.characteristic.Name + "'")
			}
		case "NoAxisPtsY":
			cv.noAxisPtsYValue, err = cd.getNoAxisPtsY(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for noAxisPtsY of characteristic '" + cv.characteristic.Name + "'")
			}
		case "NoAxisPtsZ":
			cv.noAxisPtsZValue, err = cd.getNoAxisPtsZ(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for noAxisPtsZ of characteristic '" + cv.characteristic.Name + "'")
			}
		case "NoAxisPts4":
			cv.noAxisPts4Value, err = cd.getNoAxisPts4(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for noAxisPts4 of characteristic '" + cv.characteristic.Name + "'")
			}
		case "NoAxisPts5":
			cv.noAxisPts5Value, err = cd.getNoAxisPts5(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for noAxisPts5 of characteristic '" + cv.characteristic.Name + "'")
			}
		case "NoRescaleX":
			cv.noRescaleXValue, err = cd.getNoRescaleX(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for noRescaleX of characteristic '" + cv.characteristic.Name + "'")
			}
		case "OffsetX":
			cv.offsetXValue, err = cd.getOffsetX(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for offsetX of characteristic '" + cv.characteristic.Name + "'")
			}
		case "OffsetY":
			cv.offsetYValue, err = cd.getOffsetY(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for offsetY of characteristic '" + cv.characteristic.Name + "'")
			}
		case "OffsetZ":
			cv.offsetZValue, err = cd.getOffsetZ(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for offsetZ of characteristic '" + cv.characteristic.Name + "'")
			}
		case "Offset4":
			cv.offset4Value, err = cd.getOffset4(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for offset4 of characteristic '" + cv.characteristic.Name + "'")
			}
		case "Offset5":
			cv.offset5Value, err = cd.getOffset5(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for offset5 of characteristic '" + cv.characteristic.Name + "'")
			}
		case "Reserved":
			err = cd.getReserved(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get offset from reserved datasize characteristic '" + cv.characteristic.Name + "'")
			}
		/*RIP_ADDR_X-Y-Z-4-5-W
		are only used to store interpolation results,
		so they are not read from hex as there is nothing to read
		case "RipAddrW":
		case "RipAddrX":
		case "RipAddrY":
		case "RipAddrZ":
		case "RipAddr4":
		case "RipAddr5":

		/*SRC_ADDR_X-Y-Z-4-5
		define a input quantity meaning a measurement that determines which point of an axis is chosen for reading a value from a given characteristic.
		e.g. given a curve where the x-Axis is the rpm of the engine and the values are
		a defined relative engine load:
		x	1000	2000	3000	4000	5000	6000
		v	  12	  27	  38	  42	  49	  18
		then  if the input quantity for this curve would be the measurement of the current rpm of the engine
		depending on the rpm a value is chosen.
		case "SrcAddrX":
		case "SrcAddrY":
		case "SrcAddrZ":
		case "SrcAddr4":
		case "SrcAddr5":
		*/
		case "ShiftOpX":
			cv.shiftOpXValue, err = cd.getShiftOpX(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for shiftOpX of characteristic '" + cv.characteristic.Name + "'")
			}
		case "ShiftOpY":
			cv.shiftOpYValue, err = cd.getShiftOpY(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for shiftOpY of characteristic '" + cv.characteristic.Name + "'")
			}
		case "ShiftOpZ":
			cv.shiftOpZValue, err = cd.getShiftOpZ(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for shiftOpZ of characteristic '" + cv.characteristic.Name + "'")
			}
		case "ShiftOp4":
			cv.shiftOp4Value, err = cd.getShiftOp4(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for shiftOp4 of characteristic '" + cv.characteristic.Name + "'")
			}
		case "ShiftOp5":
			cv.shiftOp5Value, err = cd.getShiftOp5(rl, &curPos)
			if err != nil {
				log.Err(err).Msg("could not get value for shiftOp5 of characteristic '" + cv.characteristic.Name + "'")
			}
		default:
			err := errors.New("undefined case in record layout position")
			if err != nil {
				log.Err(err).Msg("unexpected case '" + field + "' in characteristic '" + cv.characteristic.Name + "'")
			}
		}
	}
}

func (cd *CalibrationData) getValue(curPos *uint32, dte a2l.DataTypeEnum, rl *a2l.RecordLayout) ([]byte, error) {
	bytes, err := cd.getBytes(cd.getNextAlignedAddress(*curPos, dte, rl), uint32(dte.GetDatatypeLength()))
	if err != nil {
		log.Err(err).Msg("could not retrieve value as byteSlice")
		return nil, err
	}
	return bytes, nil
}

func (cd *CalibrationData) getFncValues(rl *a2l.RecordLayout, curPos *uint32, cv *CharacteristicValues) (interface{}, error) {
	//check access type. DIRECT is the most used. Just read value from a given address.
	//in case other access types are set this gets more complicated as either offsets or pointers are leveraged to
	//define the position of the calibration objects.
	//for VALUE Type: just read one value at curPos
	//for higher level objects: read the number of elements defined by the matrix dim or NoAxisPts fields with the direction (row, column, alternate, ...) specified.
	//for applicable objects check whether STATIC_RECORD_LAYOUT and STATIC_ ADDRESS_OFFSET are set
	//to determine how to read the FNC_Values correctly, this can lead to hard to detect errors when not implemented.
	//for now just read the values as they are defined in the A2L file.
	if !rl.FncValues.AddresstypeSet {
		rl.FncValues.Addresstype = a2l.DIRECT
	}
	switch rl.FncValues.Addresstype {
	case a2l.DIRECT:
		valBytes, err := cd.getValue(curPos, a2l.UBYTE, rl)
		if err != nil {
			log.Err(err).Msg("could not get byte of new adress for fncValues of characteristic '" + cv.characteristic.Name + "'")
			return nil, err
		}
		val, err := cd.convertByteSliceToDatatype(valBytes, a2l.UBYTE)
		if err != nil {
			log.Err(err).Msg("could not get adress from new adress bytes for fncValues of characteristic '" + cv.characteristic.Name + "'")
			return nil, err
		}
		log.Info().Msg(strconv.FormatFloat(val, 'f', 0, 64))
	case a2l.PBYTE:
		newAdressBytes, err := cd.getValue(curPos, a2l.UBYTE, rl)
		if err != nil {
			log.Err(err).Msg("could not get byte of new adress for fncValues of characteristic '" + cv.characteristic.Name + "'")
			return nil, err
		}
		newAdress, err := cd.convertByteSliceToDatatype(newAdressBytes, a2l.UBYTE)
		if err != nil {
			log.Err(err).Msg("could not get adress from new adress bytes for fncValues of characteristic '" + cv.characteristic.Name + "'")
			return nil, err
		}
		log.Info().Msg(strconv.FormatFloat(newAdress, 'f', 0, 64))
		//the address contains an one byte pointer to the first axis point or value
	case a2l.PWORD:
		//the address contains an two byte pointer to the first axis point or value
	case a2l.PLONG:
		//the address contains an four byte pointer to the first axis point or value
	case a2l.PLONGLONG:
		//the address contains an eight byte pointer to the first axis point or value
	default:
		//no valid address type
		err := errors.New("invalid address type for fncValues")
		log.Err(err).Msg("invalid address type for fncValues of characteristic '" + cv.characteristic.Name + "'")
		return nil, err
	}
	return nil, nil
}
