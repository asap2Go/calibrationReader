package a2l

import (
	"strings"
)

// EPKCheck is the result of comparing the EPROM identifier of the A2L
// (MOD_PAR EPK / ADDR_EPK) with the content of the data file.
type EPKCheck struct {
	Declared bool     // the A2L declares EPK and at least one ADDR_EPK
	Expected string   // EPK string from the A2L
	Address  []uint32 // ADDR_EPK entries
	Found    string   // printable content of the data file at the first ADDR_EPK
	Match    bool     // the data file contains Expected at one of the addresses
}

// CheckEPK compares the EPK of the A2L with the data file. A mismatch means the
// data file does not belong to this A2L (or is truncated), so decoded values
// would be wrong or missing.
func (m *Module) CheckEPK(mem Memory) EPKCheck {
	r := EPKCheck{Expected: unquote(m.ModPar.epk.identifier)}
	for _, a := range m.ModPar.addrEpk {
		if v, err := parseAddress(a.address); err == nil {
			r.Address = append(r.Address, v)
		}
	}
	r.Declared = m.ModPar.epk.identifierSet && len(r.Address) > 0 && r.Expected != ""
	if !r.Declared {
		return r
	}
	n := uint32(len(r.Expected))
	for i, a := range r.Address {
		b, err := mem.ReadBytes(a, n)
		if err != nil {
			continue
		}
		if i == 0 || r.Found == "" {
			r.Found = printable(b)
		}
		if string(b) == r.Expected {
			r.Match = true
			r.Found = printable(b)
			break
		}
	}
	return r
}

func printable(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		if c >= 0x20 && c < 0x7f {
			sb.WriteByte(c)
		} else {
			sb.WriteByte('.')
		}
	}
	return sb.String()
}

// SegmentCoverage describes how much of a MEMORY_SEGMENT is contained in the data file.
type SegmentCoverage struct {
	Name       string
	PrgType    string // CODE, DATA, OFFLINE_DATA, VARIABLES, RESERVED, ...
	MemoryType string // FLASH, RAM, EEPROM, ...
	Address    uint32
	Size       uint32
	Covered    uint32 // bytes of the segment present in the data file
}

// coverer is implemented by memory images that can report coverage cheaply.
type coverer interface {
	Covered(addr uint32, n uint32) uint32
}

// SegmentCoverage lists all MEMORY_SEGMENTs with the number of bytes the data file covers.
func (m *Module) SegmentCoverage(mem Memory) []SegmentCoverage {
	cv, _ := mem.(coverer)
	out := make([]SegmentCoverage, 0, len(m.ModPar.memorySegment))
	for _, s := range m.ModPar.memorySegment {
		addr, err1 := parseAddress(s.address)
		size, err2 := parseAddress(s.size)
		if err1 != nil || err2 != nil {
			continue
		}
		c := SegmentCoverage{Name: s.name, PrgType: string(s.prgType), MemoryType: string(s.memoryType), Address: addr, Size: size}
		if cv != nil {
			c.Covered = cv.Covered(addr, size)
		}
		out = append(out, c)
	}
	return out
}
