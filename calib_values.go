package calibrationReader

import (
	"fmt"

	"github.com/asap2Go/calibrationReader/a2l"
)

// hexMemory adapts the parsed hex/s19 image to a2l.Memory.
type hexMemory map[uint32]byte

func (h hexMemory) ReadBytes(addr uint32, n uint32) ([]byte, error) {
	out := make([]byte, n)
	for i := uint32(0); i < n; i++ {
		b, ok := h[addr+i]
		if !ok {
			return nil, fmt.Errorf("address 0x%X not contained in data file", addr+i)
		}
		out[i] = b
	}
	return out, nil
}

// Module returns the module selected by ModuleIndex.
func (cd *CalibrationData) Module() (*a2l.Module, error) {
	if int(cd.ModuleIndex) >= len(cd.A2l.Project.Modules) {
		return nil, fmt.Errorf("module index %d out of range", cd.ModuleIndex)
	}
	return &cd.A2l.Project.Modules[cd.ModuleIndex], nil
}

// ReadValues decodes the CHARACTERISTIC, AXIS_PTS or BLOB with the given name
// from the data file, including axes and physical conversion.
func (cd *CalibrationData) ReadValues(name string) (a2l.CalibrationValues, error) {
	m, err := cd.Module()
	if err != nil {
		return a2l.CalibrationValues{}, err
	}
	return m.ReadValues(name, hexMemory(cd.Hex))
}

// ReadAllValues decodes every calibration object of the module.
// Objects that fail are reported in the error map and do not stop the others.
func (cd *CalibrationData) ReadAllValues() (map[string]a2l.CalibrationValues, map[string]error) {
	vals := map[string]a2l.CalibrationValues{}
	errs := map[string]error{}
	m, err := cd.Module()
	if err != nil {
		errs[""] = err
		return vals, errs
	}
	mem := hexMemory(cd.Hex)
	for _, n := range m.CalibrationObjectNames() {
		v, err := m.ReadValues(n, mem)
		if err != nil {
			errs[n] = err
			continue
		}
		vals[n] = v
	}
	return vals, errs
}
