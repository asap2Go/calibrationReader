# calibrationReader
[![Codacy Badge](https://app.codacy.com/project/badge/Grade/e19560faf3484ccb88922ad3548b19ad)](https://www.codacy.com/gh/asap2Go/calibrationReader/dashboard?utm_source=github.com&amp;utm_medium=referral&amp;utm_content=asap2Go/calibrationReader&amp;utm_campaign=Badge_Grade) [![Codacy Badge](https://app.codacy.com/project/badge/Coverage/e19560faf3484ccb88922ad3548b19ad)](https://www.codacy.com/gh/asap2Go/calibrationReader/dashboard?utm_source=github.com&utm_medium=referral&utm_content=asap2Go/calibrationReader&utm_campaign=Badge_Coverage) [![Go](https://github.com/asap2Go/calibrationReader/actions/workflows/go-build-test-and-license.yml/badge.svg)](https://github.com/asap2Go/calibrationReader/actions/workflows/go-build-test-and-license.yml) [![CodeQL](https://github.com/asap2Go/calibrationReader/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/asap2Go/calibrationReader/actions/workflows/codeql-analysis.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/asap2Go/calibrationReader/v2.svg)](https://pkg.go.dev/github.com/asap2Go/calibrationReader/v2)

calibrationReader is a Go library for ECU calibration data. It parses an ASAP2
description file (A2L, ASAM MCD-2 MC 1.7.1) together with the matching data file
(Intel HEX or Motorola S19) and gives you the calibration values: as internal
and physical values, with axes, units and texts. Values can also be changed and
saved as a new data file.

## Contents
- [What it does](#what-it-does)
- [Installation](#installation)
- [Versioning](#versioning)
- [Changes from v1](#changes-from-v1)
- [Quick start](#quick-start)
- [Examples](#examples)
- [The result of ReadValues](#the-result-of-readvalues)
- [Using it as a library](#using-it-as-a-library)
- [Command line tools](#command-line-tools)
- [Scope](#scope)
- [Tests](#tests)
- [Repository layout](#repository-layout)

## What it does
- **Parse** A2L, Intel HEX and Motorola S19 files in parallel: a real world A2L (80 MB) with its
  HEX file (10 MB) is parsed in less than a second.
- **Read values** of every CHARACTERISTIC, AXIS_PTS and BLOB: scalars, arrays, curves, maps, cuboids,
  strings, with all axis types and the conversion to physical values.
- **Describe measurements**: data type, address, scaling, unit and format of every MEASUREMENT.
- **Change values** with range, limit and read-only checks, recalculate dependent characteristics
  and save the result as a new HEX or S19 file.
- **Check** that a data file belongs to the A2L (EPK, memory segments) and that an A2L is complete
  (unresolved references).
- **Browse the description**: every object of a module (characteristics, measurements, functions,
  groups, conversions, record layouts, memory segments, ...) as a tree of properties in which the
  names of other objects are references, and for every object the objects that name it.
- **Read CDF files** (`.cdfx`, ASAM CDF 2.0 and 2.1): the physical values an MC tool exported.
- **Read the interface description**: IF_DATA blocks (XCP, CCP, ETK, ...) as a tree, structured
  along the A2ML block of the A2L.

## Installation
```
go get github.com/asap2Go/calibrationReader/v2
```
```go
import (
    "github.com/asap2Go/calibrationReader/v2"
    "github.com/asap2Go/calibrationReader/v2/a2l"
)
```
The module needs Go 1.27.5 or newer: go.mod asks for that release, so that every program that
uses the library is built with the security fixes of the standard library up to it. The tests
run on Linux and Windows.
Its only dependency is [float16](https://github.com/x448/float16).

## Versioning
From version 2 on the module follows [semantic versioning](https://semver.org): a patch
version (v2.0.1) fixes errors and leaves the API as it is, a minor version (v2.1.0) adds to the
API, and a program written for v2.0.0 builds and works with every later v2 release. A change
that would break such programs only comes with a new major version, which has a module path
of its own (`github.com/asap2Go/calibrationReader/v3`), so that programs move to it when they
choose to. Every commit is checked against the last release with
[gorelease](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease) (job `api` of the workflow
`go-build-test-and-license.yml`).

- The API is what the packages `calibrationReader`, `a2l`, `cdfx`, `ihex32`, `srec19` and
  `memory` export. `internal/` and the command line tools in `cmd/` are not part of it.
- The names of the properties that `Module.Element` returns are kept like the API: programs
  show them and look for them (`Unit`). A test compares them with golden files
  (`a2l/testdata/golden`).
- The texts of errors and of log messages may become clearer in any release. Programs tell
  errors apart with `errors.Is` and `errors.As` (see [Errors](#using-it-as-a-library)), not by
  their text.
- The Go release that go.mod requires may rise with a minor version, when security fixes of
  the standard library call for it.

## Changes from v1
- **Module path.** The module is `github.com/asap2Go/calibrationReader/v2`; the import paths of
  all packages begin with it.
- **Logging with log/slog.** `SetLogger` takes a `*slog.Logger` instead of a zerolog logger, in
  every package. Nothing is logged by default. `SetLogger` and `a2l.SetParallelism` may be called
  at any time, also while files are being read.
- **Options per call.** `ReadCalibration`, `ReadDescription`, `ReadDataFile`, `ParseFromFile` of
  `a2l`, `ihex32` and `srec19`, and `ReadFile` and `Parse` of `cdfx` take options:
  `WithLogger(l)` and `WithParallelism(n)` (`cdfx` has a logger only). Calls without options
  stay as they are.
- **ReadFile.** `a2l`, `ihex32` and `srec19` have `ReadFile`, as `cdfx` has; `ParseFromFile`
  stays and does the same (`a2l.ReadFile` returns a `*A2L`, `a2l.ParseFromFile` an `A2L`).
- **Typed errors.** `a2l.ObjectError` names the object an error is about; `a2l.ErrNotFound`,
  `a2l.ErrReadOnly`, `a2l.ErrOutOfLimits`, `a2l.ErrNotMonotonic`,
  `calibrationReader.ErrNoDataFile` and `calibrationReader.ErrUnsupportedFile` name the cause.
  The texts are those of v1, except that errors of a BLOB begin with `BLOB` instead of `blob`,
  errors of virtual and dependent characteristics with the CHARACTERISTIC
  (`CHARACTERISTIC X: VIRTUAL_CHARACTERISTIC: ...`), and that the readers of data files add
  the cause to `could not read file`.
- **Data files by extension.** `ReadDataFile` chooses the reader by the extension of the name
  alone: `data.hex.bak` is no longer read as Intel HEX.
- **Choosing a module.** `CalibrationData.Modules` and `SelectModule`.
- **CDF files.** `cdfx.SetLogger`; the reader logs the instances of which it reads the first
  variant only.
- **Go 1.27.5** or newer is required.
- `vendor/` is gone from the repository; programs that use the module never saw it.

## Quick start
```go
cd, err := calibrationReader.ReadCalibration("ecu.a2l", "ecu.hex") // or .s19
if err != nil {
    return err
}
v, err := cd.ReadValues("ASAM.C.SCALAR.SWORD.RAT_FUNC_DIV_10")
if err != nil {
    return err
}
fmt.Printf("%s %s: raw %v, phys %v %s\n", v.Kind, v.Name, v.Raw[0], v.Phys[0], v.Unit)
// VALUE ASAM.C.SCALAR.SWORD.RAT_FUNC_DIV_10: raw 2, phys 0.2 km/h
```

## Examples
All examples below are part of the test suite (`example_test.go`); the shown output is what
`go test` checks against the ASAM demo files in `testing/`.

### A map with its axes
Multi-dimensional values are flattened with X varying fastest, independent of how the ECU
stores them (ROW_DIR, COLUMN_DIR, descending axes).
```go
v, err := cd.ReadValues("ASAM.C.MAP.STD_AXIS.STD_AXIS")
nx, ny := v.Dims[0], v.Dims[1]
fmt.Println("size:", nx, "x", ny)
fmt.Println("X axis:", v.Axes[0].Attribute, v.Axes[0].Phys)
fmt.Println("Y axis:", v.Axes[1].Attribute, v.Axes[1].Phys)
for y := 0; y < ny; y++ {
    fmt.Println(v.Phys[y*nx : (y+1)*nx])
}
// size: 4 x 5
// X axis: STD_AXIS [1 2 3 4]
// Y axis: STD_AXIS [2 3 4 5 6]
// [0 1 2 3]
// [4 5 6 7]
// [8 9 10 11]
// [12 13 14 15]
// [16 17 18 19]
```

### Texts and strings
```go
v, _ := cd.ReadValues("ASAM.C.SCALAR.SWORD.TAB_VERB_DEFAULT_VALUE")
fmt.Println(v.Raw, v.Text)          // [2] [Square]

s, _ := cd.ReadValues("ASAM.C.ASCII.UBYTE.NUMBER_42")
fmt.Printf("%s %q\n", s.Kind, s.String) // ASCII "ASAM Test"
```

### All values at once
`ReadAllValues` decodes every object in parallel. Objects that cannot be decoded are returned
in a second map and do not stop the others.
```go
values, errs := cd.ReadAllValues()
fmt.Println(len(values), "objects decoded,", len(errs), "failed")
// 111 objects decoded, 0 failed
```

### Measurements
A MEASUREMENT has no value in the data file, but the A2L says how to decode one that was read
from the ECU.
```go
m, _ := cd.Module()
mi, err := m.MeasurementInfo("ASAM.M.SCALAR.UBYTE.RAT_FUNC.DIV_10")
fmt.Printf("%s at 0x%X: phys = %v * raw + %v [%s], format %s\n",
    mi.DataType, mi.Address, mi.Factor, mi.Offset, mi.Unit, mi.Format)
// UBYTE at 0x13A00: phys = 0.1 * raw + 0 [km/h], format %5.0
```
`mi.Linear` tells whether the conversion can be written as factor and offset. Any other
conversion (tables, formulas) goes through `m.ConvertToPhys(mi.Conversion, raw)`.

### Changing values and saving a new data file
```go
m, _ := cd.Module()
const name = "ASAM.C.SCALAR.UBYTE.IDENTICAL"

// write a physical value into the memory image
err := m.WritePhys(name, cd.Memory, []float64{42}, a2l.WriteOptions{})

// recalculate the DEPENDENT_CHARACTERISTICs that use it
dependents, err := m.UpdateDependents(cd.Memory, []string{name}, a2l.WriteOptions{})
fmt.Println("recalculated:", len(dependents), "dependent objects") // 5

// save a copy of the original file with the changed bytes
records, err := cd.SaveData("ecu.hex", "changed.hex")
fmt.Println("records rewritten:", records) // 6

// values outside the limits of the object are refused, and nothing is written
err = m.WritePhys(name, cd.Memory, []float64{300}, a2l.WriteOptions{})
// CHARACTERISTIC ASAM.C.SCALAR.UBYTE.IDENTICAL: element 0: 300 is outside the limits [0, 256]
```
The other write functions follow the same pattern:

| Function | Writes |
|---|---|
| `WritePhys`, `WriteRaw` | all function values of a CHARACTERISTIC, or the points of an AXIS_PTS object |
| `WriteAxisPhys`, `WriteAxisRaw` | the points of a STD_AXIS of a CHARACTERISTIC |
| `WriteText` | values of a verbal conversion by their texts |
| `WriteString` | an ASCII object |

Before anything is written the values are checked, and a value that fails leaves the memory
as it was: the limits of the object, READ_ONLY, and for axis points the monotony their axis
declares with MONOTONY (STRICT_INCREASE, MON_DECREASE, ...; without the keyword the points must
not change their direction). `a2l.WriteOptions` switches each of these checks off.

`SaveData` takes the original file record by record and rewrites only the records whose data
bytes changed, so a diff of the two files shows exactly the change. It refuses to overwrite the
original and reads the new file back before it returns.

**Checksums are not updated.** An ECU usually keeps checksums over its calibration data. They
are not described by the A2L and differ per ECU, so a changed file will normally be rejected by
the ECU until its checksums are corrected with the tool chain of that ECU.

### Does the data file belong to the A2L?
```go
epk, _ := cd.CheckEPK()
fmt.Println("EPK declared:", epk.Declared, "match:", epk.Match)

segments, _ := cd.SegmentCoverage()
for _, s := range segments {
    fmt.Printf("%s %s 0x%X: %d of %d bytes in the data file\n", s.Name, s.PrgType, s.Address, s.Covered, s.Size)
}
// ECU_Data DATA 0x810000: 65536 of 65536 bytes in the data file
// ...
```
A declared EPK that does not match means the values would be read from the wrong places.

### Only the A2L, or only the data file
```go
desc, err := a2l.ReadFile("ecu.a2l")
m := &desc.Project.Modules[0]
fmt.Println(len(m.Characteristics), len(m.Measurements), len(m.CompuMethods)) // 107 31 19

c := m.Characteristics["ASAM.C.SCALAR.UBYTE.IDENTICAL"]
fmt.Println(c.Name, c.Type, c.Address) // ASAM.C.SCALAR.UBYTE.IDENTICAL VALUE 0x810000

for _, err := range m.UnresolvedReferences() {
    fmt.Println(err) // objects that reference something the A2L does not define
}
```
```go
image, err := ihex32.ReadFile("ecu.hex") // srec19.ReadFile for S19
data, err := image.ReadBytes(0x810000, 16)
```
`ReadFile` of each package takes the same options as `ReadCalibration` (`a2l.WithLogger`,
`ihex32.WithParallelism`, ...). `ParseFromFile` is the name these functions have in version 1;
it is still there and does the same (`a2l.ParseFromFile` returns the `A2L` as a value).
All objects of a module are in maps by name: `Characteristics`, `AxisPts`, `Measurements`,
`CompuMethods`, `CompuTabs`, `CompuVTabs`, `CompuVTabRanges`, `RecordLayouts`, `Functions`,
`Groups`, `Units`, `ModPar.SystemConstants` and more.

`calibrationReader.ReadDescription(a2lPath)` and `calibrationReader.ReadDataFile(path)` do the
same and return what `ReadCalibration` returns: a `CalibrationData` without data file, and the
memory image of a HEX or S19 file. Assign the image to `cd.Memory` to put both together later.

### Every object and its references
Many kinds of object have no exported fields. `Elements` lists all objects of a module, `Element`
returns one of them as a tree of properties, and `References` tells which objects name a given
one. This is what a program needs to show and search a description file as a whole.
`cd.A2l.Properties()` returns in the same form what the file says outside its modules: ASAP2_VERSION,
A2ML_VERSION, the PROJECT with its HEADER and the names of the modules. Texts come without their
quotation marks and with their escape sequences resolved.
```go
cd, err := calibrationReader.ReadDescription("ecu.a2l")
m, _ := cd.Module()
fmt.Println(len(m.Elements()), "objects") // 250 objects

e, _ := m.Element("CHARACTERISTIC", "ASAM.C.MAP.COM_AXIS.FIX_AXIS")
fmt.Println(e.Description) // Map with 1x standard axis and 1x fix axis
for _, p := range e.Properties {
    if p.Ref != nil {
        fmt.Printf("%s: %s %s\n", p.Name, p.Ref.Kind, p.Ref.Name)
    }
}
// Deposit: RECORD_LAYOUT RL.FNC.SWORD.ROW_DIR
// Conversion: COMPU_METHOD CM.IDENTICAL

users := m.References()[a2l.ElementRef{Kind: "AXIS_PTS", Name: "ASAM.C.AXIS_PTS.UBYTE_8"}]
fmt.Println("the common axis is used by", len(users), "objects, for example", users[0].Name)
// the common axis is used by 9 objects, for example ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS
```
- A parameter is a property with the name it has in the standard's prototype (`Address`,
  `LowerLimit`). An optional keyword is a property named like the keyword: with one parameter it
  carries it as `Value`, with several as `Children`, and a list of names (REF_CHARACTERISTIC,
  SUB_GROUP, ...) has one child per name.
- The kinds are the keywords: CHARACTERISTIC, AXIS_PTS, BLOB, MEASUREMENT, INSTANCE, the
  TYPEDEF_ keywords, COMPU_METHOD, COMPU_TAB, COMPU_VTAB, COMPU_VTAB_RANGE, RECORD_LAYOUT,
  FUNCTION, GROUP, UNIT, FRAME, TRANSFORMER, USER_RIGHTS, MEMORY_SEGMENT, SYSTEM_CONSTANT,
  IF_DATA (of the module), and MOD_PAR, MOD_COMMON and VARIANT_CODING, which exist once.
- IF_DATA blocks inside an object are structured along the A2ML block where that works and shown
  as their words otherwise.
- `References` looks at every object: about 0.2 s for a description with 60,000 objects. Call it
  once and keep the result.

### CDF files
```go
f, err := cdfx.ReadFile("ecu.cdfx")
fmt.Println(len(f.Instances), "objects exported from", f.A2L) // 86 objects exported from ASAP2_Demo_V171.a2l
for _, in := range f.Instances {
    if in.Name == "ASAM.C.MAP.COM_AXIS.FIX_AXIS" {
        fmt.Println(in.Category, in.Dims, in.Unit, in.Values[0], in.Values[1], in.Values[23]) // MAP [8 3] hours 1 2 24
        fmt.Println(in.Axes[0].Category, in.Axes[0].Ref)    // COM_AXIS ASAM.C.AXIS_PTS.UBYTE_8
        fmt.Println(in.Axes[1].Category, in.Axes[1].Values) // FIX_AXIS [1 2 3]
    }
}
```
A CDF file holds physical values only, without addresses and data types. The components of a
structure are listed under the name `<structure>.<component>`, like the elements of an INSTANCE.
For an object with variants (CDF 2.0) the values of the first variant are returned and `Variants`
holds their number. The change history and the quality information of the format are not read.

### The interface description (IF_DATA)
An IF_DATA block is a list of words; what they mean is described by the A2ML block of the same
A2L. `DecodeIfData` reads a block along that description and returns it as a tree of values and
tagged groups. Nothing of this happens while parsing: the A2ML block is interpreted at the first
call, so programs that do not need it pay nothing for it.
```go
m := &desc.Project.Modules[0]
for _, id := range m.IfData() { // the blocks at module level
    if id.Name() != "XCP" {
        continue
    }
    xcp, err := m.DecodeIfData(id)
    can := xcp.Find("XCP_ON_CAN")
    baud, _ := can.Find("BAUDRATE").Values()[0].Uint()
    master, _ := can.Find("CAN_ID_MASTER").Values()[0].Uint()
    fmt.Printf("XCP on CAN: %d bit/s, master 0x%X\n", baud, master)
    for _, event := range xcp.Find("DAQ").FindAll("EVENT") {
        fmt.Println("event:", event.Values()[0].Text)
    }
}
// XCP on CAN: 500000 bit/s, master 0x51
// event: 5ms
// event: extEvent
```
A node is a value (`number`, `string`, `enum`, with its text in `Text`) or a group (`tag`, or
`block` when it is written as `/begin ... /end`) with its `Tag` and `Children`. `Find` and
`FindAll` search the groups below a node by tag, `Values` returns the values of a group itself.

| IF_DATA blocks of | are returned by |
|---|---|
| the module | `m.IfData()` |
| a MEMORY_SEGMENT | `m.SegmentIfData(name)`, names from `m.MemorySegmentNames()` |
| a CHARACTERISTIC, AXIS_PTS, MEASUREMENT, FUNCTION, GROUP | `m.Characteristics[name].IfData()` and so on |

`m.A2ML()` returns the interpreted A2ML block itself. A block that does not follow its A2ML
block is decoded as far as possible; the error names the first word that does not fit. The
meaning of the values is not part of the A2L: it is defined by the standard of the interface
(XCP, CCP, ...) or by the vendor of the hardware.

## The result of ReadValues
`ReadValues` returns an `a2l.CalibrationValues`:

| Field | Content |
|---|---|
| `Kind` | `VALUE`, `VAL_BLK`, `CURVE`, `MAP`, `CUBOID`, `CUBE_4`, `CUBE_5`, `ASCII`, `AXIS_PTS`, `BLOB` |
| `Dims` | size per dimension, X first |
| `Raw`, `Phys` | internal and physical values, flattened with X varying fastest |
| `Text` | set when the conversion is verbal (TAB_VERB) |
| `String`, `Bytes` | content of ASCII and BLOB objects |
| `DataType` | data type of the values in memory (`UBYTE`, `SWORD`, `FLOAT32_IEEE`, ...) |
| `Axes` | per dimension: `Attribute` (STD_AXIS, COM_AXIS, FIX_AXIS, RES_AXIS, CURVE_AXIS), `Ref`, `Raw`, `Phys`, `Text`, `DataType`, `Unit`, `Format` |
| `Unit`, `Format` | physical unit and display format; `Decimals()` gives the decimal places |
| `LowerLimit`, `UpperLimit`, `LimitsSet` | limits of the object (EXTENDED_LIMITS when present) |

## Using it as a library
- **Several modules.** An A2L can hold several MODULEs; nearly all real files have one.
  `cd.Modules()` lists them, and `cd.SelectModule(i)` chooses the one that `ReadValues`,
  `ReadAllValues`, `CheckEPK`, `SegmentCoverage` and `Module()` use (default 0, kept in
  `cd.ModuleIndex`).
- **Concurrency.** After loading, reading is safe from several goroutines (`ReadAllValues`
  does exactly that). Several files can be loaded from several goroutines; their A2L files
  are parsed one after the other. Writing changes the memory image and must not run at the same time as
  reads or other writes on the same `CalibrationData`.
- **Transformers.** `m.TransformerInfo(name)` describes a TRANSFORMER: the names of its 32 and
  64 bit library, timeout, trigger, the inverse transformer and its input and output objects.
- **Curves stored as an array of structures.** With FNC_VALUES ALTERNATE_CURVES a row of memory
  holds one value of every curve on the same common axis. The row is taken from the addresses
  of these curves, so they must lie next to each other; a description with a gap is reported
  as an error of the object.
- **Instances and variants.** The components of an INSTANCE of a TYPEDEF_STRUCTURE appear as
  ordinary objects named `instance.component`, elements of arrays as `...[i]`. The variants of
  an object with VARIANT_CODING are listed by `m.Variants(name)`.
- **Parallelism.** The A2L parser uses twice as many goroutines as CPUs, the readers of the data
  files one per CPU. `calibrationReader.WithParallelism(n)` changes that for one call, for example
  to limit memory use; `a2l.SetParallelism(n)` changes the default of the A2L parser.
- **Errors.** Problems are reported as errors that name the object and the reason.
  `ReadAllValues` collects the error of each failing object. A program does not have to read the
  text: an `*a2l.ObjectError` holds the kind and the name of the object, and `errors.Is` tells
  the causes apart.
  ```go
  err := m.WritePhys(name, cd.Memory, []float64{300}, a2l.WriteOptions{})
  var oe *a2l.ObjectError
  if errors.As(err, &oe) {
      fmt.Println(oe.Kind, oe.Name, "-", oe.Err) // CHARACTERISTIC ASAM.C.SCALAR.UBYTE.IDENTICAL - element 0: 300 is outside the limits [0, 256]
  }
  fmt.Println(errors.Is(err, a2l.ErrOutOfLimits)) // true
  ```
  | Error | Cause |
  |---|---|
  | `a2l.ErrNotFound` | an object that is asked for, or one it refers to, does not exist |
  | `a2l.ErrReadOnly` | the object is READ_ONLY (`WriteOptions.IgnoreReadOnly`) |
  | `a2l.ErrOutOfLimits` | a value is outside the limits (`WriteOptions.IgnoreLimits`) |
  | `a2l.ErrNotMonotonic` | axis points without the monotony of their axis (`WriteOptions.IgnoreMonotony`) |
  | `calibrationReader.ErrNoDataFile` | values are read or saved without a data file |
  | `calibrationReader.ErrUnsupportedFile` | a data file that is neither Intel HEX nor S19 |
- **Incomplete description files are refused.** A block that ends before the parameters its
  keyword requires, a block that is not closed, a keyword where none belongs and a file
  without PROJECT are errors of `ReadCalibration` and `ReadDescription`, for example
  `unexpected /end MEASUREMENT of N_Engine: UpperLimit is missing`. Lists may be empty
  (`/begin REF_CHARACTERISTIC /end REF_CHARACTERISTIC`).
- **Warnings.** What the readers put right or left out without stopping comes back with the
  result, `cd.Warnings()` lists it:
  ```go
  for _, w := range cd.Warnings() {
      fmt.Println(w)
  }
  // INSTANCE MyInstance: defined more than once, the last definition is used
  // CHARACTERISTIC KI2: READ_WRITE is a keyword of MEASUREMENT and INSTANCE, it is ignored here
  // data file: line 4297 skipped: its byte count does not fit its length
  ```
  These are objects of the description file that are defined more than once, a CHARACTERISTIC
  marked READ_WRITE (a keyword the standard has at MEASUREMENT and INSTANCE only), and lines of
  the data file that are no valid records (a file that was cut off ends with one). Of a file with
  very many such lines the first hundred are listed and the others counted. The same lists
  are `Module.Warnings()`, `A2L.Warnings()` and the field `Warnings` of the memory image.
  A wrong checksum of a record is not a warning but an error.
- **Findings about the objects.** What is wrong with the objects themselves is returned by
  functions of their own: `m.UnresolvedReferences()` (an object names a record layout, a
  conversion or an axis that does not exist), `m.InstanceErrors()`, `m.VariantErrors()`,
  `cd.CheckEPK()`, `cd.SegmentCoverage()`, and the errors of `ReadValues` and `ReadAllValues`.
- **Logging.** The library is silent by default: it writes nothing to stderr, creates no files
  and leaves the default logger of `log/slog` alone. To see what the parsers report, pass a
  logger of the standard library, to one call or as the default of all calls:
  ```go
  logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
  cd, err := calibrationReader.ReadCalibration("ecu.a2l", "ecu.hex", calibrationReader.WithLogger(logger))

  calibrationReader.SetLogger(logger) // the default; nil switches it off
  ```
  Errors of the parsers are logged at error level (and returned), what a parser put right or
  left out at warn level, and everything else at debug level: the A2L parser reports every
  parsed keyword there, so `slog.LevelWarn` is the level for normal use. The parsers log from
  several goroutines, which the handlers of `log/slog` are made for.
  `calibrationReader.LogToFile("calibReader.log")` logs warnings and errors to a
  file and to stderr. The packages `a2l`, `ihex32`, `srec19` and `cdfx` each have their own
  `WithLogger` option and `SetLogger` for use on their own. `SetLogger` may be called at any
  time; a file that is being read keeps the logger it started with.

## Command line tools
```
go run ./cmd/a2lvalues -a2l ecu.a2l -data ecu.hex                 all values as JSON
go run ./cmd/a2lvalues -a2l ecu.a2l -data ecu.hex -name NAME      one object
go run ./cmd/a2lvalues -a2l ecu.a2l -data ecu.hex -report         quality report: error categories, EPK, segments, warnings
go run ./cmd/a2lvalues -a2l ecu.a2l -measurements                 scaling, unit and format of all MEASUREMENTs
go run ./cmd/a2lvalues -a2l ecu.a2l -ifdata                       IF_DATA of the module and its memory segments
```
```
go run ./cmd/a2lset -a2l ecu.a2l -data ecu.hex -out new.hex \
    -set "NAME=12.5" -set "MAP[2,1]=40" -set "CURVE@X[0]=1" -set "TEXT=\"abc\""
```
Both tools take `-verbose` to print warnings and errors of the parsers.

`a2lset` prints the old and new value of every changed object, recalculates dependent
characteristics and writes the new file. Forms of `-set`: `NAME=1.5` (all values, or a comma
separated list), `NAME[i,j]=1.5` (one element, counted from 0), `NAME@X=1,2,3` (points of a
STD_AXIS), `NAME="text"` (ASCII object or verbal text). `-raw` takes internal values.

## Scope
The keywords of ASAM MCD-2 MC 1.7.1 are parsed into the data model.

Evaluated when reading values:
- RECORD_LAYOUT with positions, alignment (record layout, MOD_COMMON, defaults), all byte orders,
  STATIC_RECORD_LAYOUT, STATIC_ADDRESS_OFFSETS, pointer address types, RESERVED
- FNC_VALUES with ROW_DIR, COLUMN_DIR, ALTERNATE_WITH_X / _WITH_Y, ALTERNATE_CURVES;
  INDEX_INCR / INDEX_DECR
- STD_AXIS, COM_AXIS, FIX_AXIS (FIX_AXIS_PAR, _DIST, _LIST, OFFSET / SHIFT_OP / DIST_OP),
  RES_AXIS, CURVE_AXIS, DEPOSIT DIFFERENCE
- COMPU_METHOD: IDENTICAL, LINEAR, RAT_FUNC, FORM, TAB_INTP, TAB_NOINTP, TAB_VERB
  (COMPU_VTAB, COMPU_VTAB_RANGE, default values), STATUS_STRING_REF
- formulas of appendix F (operators, functions, sysc(), min(), max()) for FORM and
  VIRTUAL_CHARACTERISTIC
- BIT_MASK, ENCODING (UTF8, UTF16, UTF32), PHYS_UNIT, REF_UNIT, EXTENDED_LIMITS
- INSTANCE, TYPEDEF_STRUCTURE, TYPEDEF_CHARACTERISTIC, TYPEDEF_AXIS, STRUCTURE_COMPONENT, OVERWRITE
- VARIANT_CODING, ECU_CALIBRATION_OFFSET, EPK, MEMORY_SEGMENT
- file encoding: UTF-8, UTF-16 and UTF-32 with byte order mark, ISO-8859-1 otherwise

Evaluated on request:
- A2ML: the complete metalanguage (struct, taggedstruct, taggedunion, enum, block, arrays,
  repetitions, references to named types). Four spellings outside the metalanguage that real
  files use are accepted: a semicolon inside `( ... )*`, a missing semicolon before a closing
  brace, a tagged entry directly in a struct, and an entry written as `/begin ... /end` although
  it is declared without `block`.
- IF_DATA at MODULE, MEMORY_SEGMENT, CHARACTERISTIC, AXIS_PTS, MEASUREMENT, FUNCTION, GROUP and
  INSTANCE

Not implemented:
- TRANSFORMER: the description is available (`m.TransformerNames()`, `m.TransformerInfo(name)`:
  libraries, trigger, input and output objects); the external library is never loaded or called
- evaluation of interp() in formulas of dependent characteristics
- changing the number of axis points, writing rescale axes
- checksums of the ECU over its calibration data

## Tests
- Decoded values are compared with the CDFX file of the ASAM demo container, from HEX and S19
  (`values_test.go`): 85 of 86 instances match. The remaining one is the cuboid
  `ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS`: its common axis is stored with INDEX_DECR, and the
  reference mirrors the values along such an axis for the curves and maps on it, but not for
  this cuboid. calibrationReader mirrors all of them alike.
- Writing is checked by round trips (`write_test.go`): every object written back with the values
  just read must leave the memory image unchanged, and an unchanged image must reproduce the
  data file byte for byte.
- Further data sets can be passed to both tests through the environment variables `CDFX_SETS`
  and `ROUNDTRIP_PAIRS`.
- The index modes ALTERNATE_WITH_X, ALTERNATE_WITH_Y and ALTERNATE_CURVES are tested with
  constructed memory, among it the example of the standard for ALTERNATE_CURVES
  (`a2l/values_alternate_test.go`). The demo files do not use them, so there is no reference
  file for these three.
- The element view is tested with the demo file that uses all keywords: every keyword it shows
  must be a keyword of that file, every reference must lead to an object that exists, and the
  tables behind it must name fields that exist (`a2l/elements_test.go`). What it shows of the
  demo files, every object with its properties and references, and the texts of the errors of
  reading and of refused writes are kept in golden files (`a2l/golden_test.go`,
  `a2l/testdata/golden`); `go test ./a2l -run TestGolden -update` writes them anew when a change
  is meant.
- The CDF reader is tested with the CDFX file of the demo (`cdfx/cdfx_test.go`); the comparison
  of decoded values with that file uses the same reader.
- A2ML and IF_DATA are tested with the demo files and with constructed cases
  (`a2l/a2ml_grammar_test.go`, `a2l/if_data_decode_test.go`). `REAL_A2L_DIR` runs the decoding
  over every IF_DATA block of further A2L files.
- The parser is tested for what the demo files leave out with `a2l/testdata/every_parameter.a2l`,
  a constructed module that gives every optional parameter a value of its own
  (`a2l/everything_test.go`): each field of the data model must be set by one of the test files,
  and each value of the file must be found again in what was parsed.
- Every block of the demo file and of that module is cut after each of its tokens; the parser
  must refuse all of these files. A block that is closed but lacks its first value must be
  refused by the sequential and by the parallel parser.
- Tables check the parts that the demo data reaches only partly: every keyword of a record
  layout with its position and data type, every enumeration, the conversions in both directions,
  the operators and functions of formulas, arrays of instances with their overwrites, variants,
  fixed axes, strings, and the errors `ReadValues` reports (`a2l/record_layout_test.go`,
  `a2l/enums_test.go`, `a2l/values_*_test.go`).
- Changing a data file in place is tested with Intel HEX and S-records of every address length
  (`save_test.go`), the readers of both formats with wrong records and files that cannot be read.
- The command line tools run inside the tests with the demo files (`cmd/a2lvalues/main_test.go`,
  `cmd/a2lset/main_test.go`): their output, their exit codes, and the data file `a2lset` writes.
- The examples of this README run as part of `go test` (`example_test.go`).
- The tests reach 94 % of the statements, counted over all packages together:
  ```
  go test -coverpkg=./... -coverprofile=cover.out ./...
  go tool cover -func=cover.out
  ```
- Fuzz targets exist for the A2L parser, the A2ML grammar, formulas, quoted strings, the file
  encodings, both data file readers and the CDF reader, for example
  `go test -run '^$' -fuzz FuzzParseA2L -fuzztime 1m ./a2l`. `tools/fuzz.sh` and
  `tools/fuzz.ps1` run all targets one after the other, each for one minute or for the time given
  (`tools/fuzz.sh 10s`). With `-keep` (`-Keep`) the inputs a run collects are written to
  `testdata/fuzz` of the packages instead of the build cache of Go, to be committed now and then.

## Repository layout
```
calib_data.go, calib_values.go, save.go, object_lookup.go, options.go, logger.go, errors.go
                 package calibrationReader: ReadCalibration, ReadValues, SaveData
a2l/             data model and parser of the A2L (one file per keyword) and the
                 decoding / encoding of values (values*.go), see a2l/doc.go
ihex32/, srec19/ parsers for Intel HEX and Motorola S19
cdfx/            reader for CDF files (.cdfx)
memory/          the memory image both parsers produce
internal/fastio/ parallel file reading
internal/logging/ the logger that writes nothing, which every package has by default
internal/options/ what the options of the readers (WithLogger, WithParallelism) set
cmd/a2lvalues/   dump all values of an A2L/HEX pair as JSON, quality report
cmd/a2lset/      change values and write a new data file
testing/         all test data: the ASAM demo files used by the tests of every package
```

## Disclaimer
 I am a mechanical engineer, so any code you see might not be up to the standards of true/correct/modern/acceptable software development ;)
 Feedback is always appreciated.

## Dependencies and Licensing
 The only dependency outside the Go standard library is float16.
 The package is - and will always be - released under MIT license.
 Feel free to do with it what you want :)
