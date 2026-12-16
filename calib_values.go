package calibrationReader

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/asap2Go/calibrationReader/v2/a2l"
)

// dataMemory returns the memory image as a2l.Memory.
func (cd *CalibrationData) dataMemory() (a2l.Memory, error) {
	if cd.Memory == nil {
		return nil, ErrNoDataFile
	}
	return cd.Memory, nil
}

// Module returns the module selected by ModuleIndex.
func (cd *CalibrationData) Module() (*a2l.Module, error) {
	if int(cd.ModuleIndex) >= len(cd.A2l.Project.Modules) {
		return nil, fmt.Errorf("module index %d out of range", cd.ModuleIndex)
	}
	return &cd.A2l.Project.Modules[cd.ModuleIndex], nil
}

// Modules returns all modules of the description file in the order of the
// file, nil without description file. Nearly all files have one; the one
// that ReadValues and Module use is chosen with SelectModule.
func (cd *CalibrationData) Modules() []*a2l.Module {
	if len(cd.A2l.Project.Modules) == 0 {
		return nil
	}
	out := make([]*a2l.Module, len(cd.A2l.Project.Modules))
	for i := range out {
		out[i] = &cd.A2l.Project.Modules[i]
	}
	return out
}

// SelectModule chooses the module that ReadValues, ReadAllValues, CheckEPK,
// SegmentCoverage and Module use: index is its position in Modules,
// counted from 0. It sets ModuleIndex and refuses an index that is no
// module. The data file is the same for all modules.
func (cd *CalibrationData) SelectModule(index int) error {
	if index < 0 || index >= len(cd.A2l.Project.Modules) || index > math.MaxUint8 {
		return fmt.Errorf("module index %d out of range: the description file has %d modules", index, len(cd.A2l.Project.Modules))
	}
	cd.ModuleIndex = uint8(index)
	return nil
}

// ReadValues decodes the CHARACTERISTIC, AXIS_PTS or BLOB with the given name
// from the data file, including axes and physical conversion.
func (cd *CalibrationData) ReadValues(name string) (a2l.CalibrationValues, error) {
	m, err := cd.Module()
	if err != nil {
		return a2l.CalibrationValues{}, err
	}
	mem, err := cd.dataMemory()
	if err != nil {
		return a2l.CalibrationValues{}, err
	}
	return m.ReadValues(name, mem)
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
	mem, err := cd.dataMemory()
	if err != nil {
		errs[""] = err
		return vals, errs
	}
	names := m.CalibrationObjectNames()
	type result struct {
		name string
		v    a2l.CalibrationValues
		err  error
	}
	// decoding only reads the module and the memory image, so it can run in parallel
	workers := runtime.NumCPU()
	jobs := make(chan string, 1024)
	results := make(chan result, 1024)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range jobs {
				v, err := m.ReadValues(n, mem)
				results <- result{n, v, err}
			}
		}()
	}
	go func() {
		for _, n := range names {
			jobs <- n
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	vals = make(map[string]a2l.CalibrationValues, len(names))
	for r := range results {
		if r.err != nil {
			errs[r.name] = r.err
			continue
		}
		vals[r.name] = r.v
	}
	return vals, errs
}

// Warnings returns what was put right or left out while the files were
// read: objects of the description file that are defined more than once
// (the last definition is used) or that hold a keyword of another block
// (READ_WRITE in a CHARACTERISTIC, which is ignored), then the lines of the
// data file that are no valid records and were skipped. Such a file is read
// all the same, so these are no errors; nil when there is nothing to report.
//
// It does not say what is wrong with the objects themselves: for that see
// Module.UnresolvedReferences, CheckEPK, SegmentCoverage and the errors of
// ReadValues and ReadAllValues.
func (cd *CalibrationData) Warnings() []string {
	w := cd.A2l.Warnings()
	if cd.Memory != nil {
		for _, text := range cd.Memory.Warnings {
			w = append(w, "data file: "+text)
		}
	}
	return w
}

// CheckEPK compares the EPK of the A2L with the data file.
func (cd *CalibrationData) CheckEPK() (a2l.EPKCheck, error) {
	m, err := cd.Module()
	if err != nil {
		return a2l.EPKCheck{}, err
	}
	mem, err := cd.dataMemory()
	if err != nil {
		return a2l.EPKCheck{}, err
	}
	return m.CheckEPK(mem), nil
}

// SegmentCoverage lists the MEMORY_SEGMENTs of the A2L and how much of each the data file contains.
func (cd *CalibrationData) SegmentCoverage() ([]a2l.SegmentCoverage, error) {
	m, err := cd.Module()
	if err != nil {
		return nil, err
	}
	mem, err := cd.dataMemory()
	if err != nil {
		return nil, err
	}
	return m.SegmentCoverage(mem), nil
}
