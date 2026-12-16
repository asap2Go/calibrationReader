// Package a2l holds the data model of an ASAP2 description file (ASAM MCD-2 MC),
// its parser, and everything that needs that model to interpret memory:
// decoding calibration values and writing them back.
//
// The files fall into four groups.
//
// Parser core:
//
//	a2l.go              ReadFile, ParseFromFile, top level of the file (ASAP2_VERSION, PROJECT)
//	options.go          WithLogger, WithParallelism
//	logger.go           SetLogger
//	module.go           MODULE: parallel parsing of its objects
//	token_generator.go  tokenizer
//	required.go         the error for a block that lacks a required parameter
//	errors.go           ObjectError and the errors a program may tell apart
//	tokens.go, enums.go keywords and enumerations
//	file_encoding.go    character encoding of the file (BOM, ISO-8859-1)
//
// One file per keyword, named after it (characteristic.go, axis_descr.go,
// no_axis_pts_x.go, ...): the struct for the keyword and its parser. They only
// describe what the A2L says; none of them touches memory.
//
// Values, all in files named values*.go:
//
//	values.go              ReadValues: record layout walk, axes, CHARACTERISTIC,
//	                       AXIS_PTS, BLOB
//	values_conversion.go   COMPU_METHOD: internal to physical values
//	values_formula.go      formulas (FORM, VIRTUAL_CHARACTERISTIC, DEPENDENT_CHARACTERISTIC)
//	values_instances.go    INSTANCE, TYPEDEF_*, STRUCTURE_COMPONENT
//	values_variants.go     VARIANT_CODING
//	values_measurement.go  MeasurementInfo: scaling, unit and format of a MEASUREMENT
//	values_references.go   UnresolvedReferences: what an object needs to be decoded
//	values_correlation.go  does the data file belong to the A2L (EPK, memory segments)
//	values_write.go        WritePhys, WriteRaw, ...: physical to internal values and
//	                       back into memory, UpdateDependents
//
// They are part of this package rather than a package of their own because
// they work on the unexported fields of the keyword structs.
//
// The description as a whole, for programs that show or search it:
//
//	elements.go  Elements, Element, References: every object as a tree of
//	             properties with references to other objects
//
// Interface description, evaluated only when it is asked for:
//
//	a2ml_grammar.go    Module.A2ML: the A2ML block as a tree of types
//	if_data_decode.go  DecodeIfData: an IF_DATA block as a tree of values, read
//	                   along the A2ML block; where IF_DATA blocks are found
package a2l
