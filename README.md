# calibrationReader
[![Go Report Card](https://goreportcard.com/badge/github.com/asap2Go/calibrationReader)](https://goreportcard.com/report/github.com/asap2Go/calibrationReader)  [![Codacy Badge](https://app.codacy.com/project/badge/Grade/e19560faf3484ccb88922ad3548b19ad)](https://www.codacy.com/gh/asap2Go/calibrationReader/dashboard?utm_source=github.com&amp;utm_medium=referral&amp;utm_content=asap2Go/calibrationReader&amp;utm_campaign=Badge_Grade) [![Codacy Badge](https://app.codacy.com/project/badge/Coverage/e19560faf3484ccb88922ad3548b19ad)](https://www.codacy.com/gh/asap2Go/calibrationReader/dashboard?utm_source=github.com&utm_medium=referral&utm_content=asap2Go/calibrationReader&utm_campaign=Badge_Coverage) [![Go](https://github.com/asap2Go/calibrationReader/actions/workflows/go-build-test-and-license.yml/badge.svg)](https://github.com/asap2Go/calibrationReader/actions/workflows/go-build-test-and-license.yml) [![CodeQL](https://github.com/asap2Go/calibrationReader/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/asap2Go/calibrationReader/actions/workflows/codeql-analysis.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/asap2Go/calibrationReader.svg)](https://pkg.go.dev/github.com/asap2Go/calibrationReader)
## Scope
 The calibrationReader package reads characteristics, system constants, measurement definitions etc. 
 from an a2l file and correlates it with the data from a corresponding hex oder s19 file. 
 It is build to cover the ASAM MCD 2MC specification in its current version 1.7.1
 As of now the package only uses the metadata part of the ASAM MCD 2MC standard. 
 The interface descriptions which are used to communicate with an ECU 
 and are defined in the AML datastructure are not within the scope of this package.

## Current capablilites
 Right now the package can parse a2l-files as well as the corresponding IntelHex32 or Motorola S19 files. 
 And it is quite fast at that. Currently a real world A2L(80MB) with its corresponding Hex File(10MB) will be parsed in less than a second.
### Reading calibration values
 Values of every CHARACTERISTIC, AXIS_PTS and BLOB can be decoded from the data file,
 including axes and the conversion to physical values:

 - RECORD_LAYOUT walk with positions, alignment (record layout / MOD_COMMON / defaults),
   all byte orders, STATIC_RECORD_LAYOUT, pointer address types and RESERVED
 - FNC_VALUES with ROW_DIR, COLUMN_DIR, ALTERNATE_WITH_X / _WITH_Y
 - VALUE, VAL_BLK, CURVE, MAP, CUBOID, CUBE_4, CUBE_5, ASCII, BLOB
 - STD_AXIS, COM_AXIS, FIX_AXIS (FIX_AXIS_PAR, _DIST, _LIST or OFFSET/SHIFT_OP/DIST_OP),
   RES_AXIS (AXIS_RESCALE_X), CURVE_AXIS, DEPOSIT DIFFERENCE
 - COMPU_METHOD: IDENTICAL, LINEAR, RAT_FUNC (inverted), FORM, TAB_INTP, TAB_NOINTP,
   TAB_VERB (COMPU_VTAB and COMPU_VTAB_RANGE incl. default values)
 - Formula evaluation according to appendix F (operators, functions, sysc(), min(), max())
   for FORM and VIRTUAL_CHARACTERISTIC
 - BIT_MASK

 Values are verified against the CDFX file the ASAM demo container ships for
 ASAP2_Demo_V171 (86 instances, from HEX and S19): 85 match.
 The remaining one is a convention the standard leaves open: with INDEX_DECR the axis
 points are stored with decreasing index. calibrationReader then also mirrors the
 function values along that axis - for STD_AXIS and COM_AXIS alike. The reference tool
 does so for curves and maps but not for the CUBOID `ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS`.

 Not implemented yet: FNC_VALUES ALTERNATE_CURVES, TRANSFORMER (external DLLs),
 STATUS_STRING_REF, interp() in extended formulas.

##  Usage
 This is only a preliminary explanation on how to access the datastructures 
 as the API will be formalized when version 1.0 releases with the full scope of the package implemented.

 `calibrationData, err := ReadCalibration(a2lFilePath, hexFilePath)`

 parses an a2l and hex file into datastructures.
 All relevant information e.g. Record Layouts, Measurements, Characterstics, etc. 
 are part of a module which is in turn part of the Project whithin the a2l data structure.
 An a2l file can contain several modules but in most real world applications only contains one. 
 So indexOfModuleInProject (see below) can basically assumed to be 0.
 In the future this will be solved more elegantly with a cd.SetModule method. 
 So the user can define the module he is going to work on.

 `mod := calibrationData.A2l.Project.Modules[indexOfModuleInProject]`

 Most datastructures that are directly below a module 
 within the a2l data structure hierarchy are accessible through maps by their identifiers.

 To access System Constants:

 `sc, exists := mod.SystemConstants["NameOfSystemConstant"]`

 To access Characteristics:

 `c, exists := mod.Characteristics["NameOfCharacteristic"]`

 and so on. 

 The data of the hex/s19 file is kept as sorted, contiguous segments
 (one byte of memory per data byte):

 `b, exists := calibrationData.Memory.Byte(0x810000)`

 `data, err := calibrationData.Memory.ReadBytes(0x810000, 16)` (read-only view into the image)

 Code that still needs the former `map[uint32]byte` can call `calibrationData.HexMap()`.

 To decode a calibration object (CHARACTERISTIC, AXIS_PTS or BLOB):

 ```go
 v, err := calibrationData.ReadValues("ASAM.C.MAP.STD_AXIS.STD_AXIS")
 // v.Dims    -> [4 5]          (X first)
 // v.Phys    -> physical values, flattened with X varying fastest
 // v.Text    -> set for verbal conversions (TAB_VERB)
 // v.Axes[i] -> axis points (Raw, Phys, Text) per dimension
 ```

 `calibrationData.ReadAllValues()` decodes every object and returns the failures separately.
 The command `cmd/a2lvalues` dumps all values of an A2L/HEX pair as JSON.
 
##  Test-Coverage
Coverage was previously at upper 60s but has temporarily plummeted.
60% includes all of the active paths in hex, s19 and a2l, 
excluding error handling for every specific error possible.
Because I recently started implementing reading characteristic values from hex the coverage keeps falling.
This will only be a temporary issue as test files and test cases will be added after implementation.
I'll cross verify the values against other knwon and "battle tested" parsers and 
then implement testcases to check that calibrationReader gets to the same values as the other parser.
However this will be done once the intial implementation is finished.
It makes no sense to implement test cases just for test coverage's sake 
until actual values can be read and cross verified.

 
##  Disclaimer
 I am a mechanical engineer, so any code you see might not be up to the standards of true/correct/modern/acceptable software development ;)
 Feedback is always appreciated.

## Dependencies and Licensing
 The only dependency outside the go standard library is currently zerolog.
 The package is - and will always be - released under MIT license.
 Feel free to do with it what you want :)
