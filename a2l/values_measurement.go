package a2l

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// MeasurementInfo describes how a MEASUREMENT is decoded and displayed.
type MeasurementInfo struct {
	Name           string
	LongIdentifier string
	DataType       string
	// Conversion is the COMPU_METHOD name, ConversionType its type
	// (IDENTICAL, LINEAR, RAT_FUNC, TAB_VERB, ...; empty for NO_COMPU_METHOD).
	Conversion     string
	ConversionType string
	// Linear is set when the conversion can be written as
	// phys = Factor*raw + Offset (IDENTICAL, LINEAR, RAT_FUNC with a = d = e = 0).
	Linear bool
	Factor float64
	Offset float64
	// Unit and Format as displayed: PHYS_UNIT / FORMAT of the object override
	// the COMPU_METHOD. Decimals is the number of decimal places, or -1.
	Unit     string
	Format   string
	Decimals int

	LowerLimit, UpperLimit float64
	// Address is the ECU_ADDRESS; AddressSet is false for measurements without one.
	Address    uint32
	AddressSet bool
	// BitMask is 0 when the object has none.
	BitMask uint64
}

// MeasurementNames lists all MEASUREMENT identifiers (sorted).
func (m *Module) MeasurementNames() []string {
	names := make([]string, 0, len(m.Measurements))
	for n := range m.Measurements {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// MeasurementInfo returns the decoding and display properties of a MEASUREMENT.
func (m *Module) MeasurementInfo(name string) (MeasurementInfo, error) {
	ms, ok := m.Measurements[name]
	if !ok {
		return MeasurementInfo{}, fmt.Errorf("MEASUREMENT %q not found", name)
	}
	mi := MeasurementInfo{
		Name:           name,
		LongIdentifier: unquote(ms.longIdentifier),
		DataType:       string(ms.datatype),
		Conversion:     ms.conversion,
		LowerLimit:     ms.lowerLimit,
		UpperLimit:     ms.upperLimit,
		Decimals:       -1,
	}
	mi.Format, mi.Unit = m.displayFormat(ms.format, ms.physUnit, ms.conversion)
	if i := strings.IndexByte(mi.Format, '.'); i >= 0 {
		if d, err := strconv.Atoi(strings.TrimSpace(mi.Format[i+1:])); err == nil {
			mi.Decimals = d
		}
	}
	if ms.ecuAddress.addressSet {
		if a, err := strconv.ParseUint(strings.TrimSpace(ms.ecuAddress.address), 0, 32); err == nil {
			mi.Address, mi.AddressSet = uint32(a), true
		}
	}
	if ms.bitMask.maskSet {
		mi.BitMask, _ = strconv.ParseUint(strings.TrimSpace(ms.bitMask.mask), 0, 64)
	}
	mi.ConversionType, mi.Linear, mi.Factor, mi.Offset = m.linearScaling(ms.conversion)
	return mi, nil
}

// linearScaling reports the conversion type and, where the conversion is
// linear, factor and offset of phys = factor*raw + offset.
func (m *Module) linearScaling(conversion string) (typ string, linear bool, factor, offset float64) {
	if conversion == "" || conversion == noCompuMethod {
		return "", true, 1, 0
	}
	cm, ok := m.CompuMethods[conversion]
	if !ok {
		return "", false, 0, 0
	}
	typ = string(cm.ConversionType)
	switch cm.ConversionType {
	case Identical:
		return typ, true, 1, 0
	case Linear:
		return typ, true, cm.CoeffsLinear.A, cm.CoeffsLinear.B
	case RatFunc:
		// raw = (a*phys² + b*phys + c) / (d*phys² + e*phys + f)
		c := cm.Coeffs
		if c.A == 0 && c.D == 0 && c.E == 0 && c.B != 0 && c.F != 0 {
			offset := -c.C / c.B
			if offset == 0 {
				offset = 0 // not -0
			}
			return typ, true, c.F / c.B, offset
		}
	}
	return typ, false, 0, 0
}
