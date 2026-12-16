// Command a2lvalues decodes all calibration objects of an A2L/HEX (or S19) pair
// and prints them as JSON.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sort"
	"time"

	cr "github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
	"log/slog"
)

type out struct {
	Values  any               `json:"values"`
	Errors  map[string]string `json:"errors"`
	ParseMs float64           `json:"parse_ms"`
	ReadMs  float64           `json:"read_ms"`
}

func main() {
	os.Exit(run())
}

// run is the command; it returns its exit status: 0, 1 for something
// that could not be read or written, 2 for a call without its files.
func run() int {
	a2lPath := flag.String("a2l", "", "A2L file")
	dataPath := flag.String("data", "", "Intel HEX or S19 file")
	only := flag.String("name", "", "decode only this object")
	parseOnly := flag.Bool("parse-only", false, "only parse A2L and data file, print timing")
	summary := flag.Bool("summary", false, "print only timing and counts instead of all values")
	reportFlag := flag.Bool("report", false, "print a quality report (error categories, plausibility, EPK, segment coverage) instead of all values")
	cpuProfile := flag.String("cpuprofile", "", "write CPU profile to file")
	memProfile := flag.String("memprofile", "", "write allocation profile (alloc_space/alloc_objects, inuse at the end) to file")
	heapAfterParse := flag.String("heapprofile-parse", "", "write heap profile (inuse) right after parsing to file")
	memRate := flag.Int("memprofilerate", 0, "runtime.MemProfileRate (0 = Go default 512 KiB)")
	workers := flag.Int("workers", 0, "goroutines of the parallel A2L parser (0 = default)")
	verbose := flag.Bool("verbose", false, "print warnings and errors of the parsers to stderr")
	measurements := flag.Bool("measurements", false, "print conversion, unit and format of all MEASUREMENTs (needs only -a2l)")
	ifData := flag.Bool("ifdata", false, "print the IF_DATA blocks of the module and its memory segments, structured along the A2ML block (needs only -a2l)")
	flag.Parse()
	var logger *slog.Logger // nil logs nothing
	if *verbose {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	}
	descriptionOnly := []a2l.Option{a2l.WithLogger(logger), a2l.WithParallelism(*workers)}
	if *measurements {
		if err := printMeasurements(*a2lPath, descriptionOnly...); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if *ifData {
		if err := printIfData(*a2lPath, descriptionOnly...); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if *memRate > 0 {
		runtime.MemProfileRate = *memRate
	}
	writeProfile := func(name, path string) {
		if path == "" {
			return
		}
		f, err := os.Create(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		defer f.Close()
		runtime.GC() // up-to-date inuse statistics
		_ = pprof.Lookup(name).WriteTo(f, 0)
	}
	defer writeProfile("allocs", *memProfile)
	if *cpuProfile != "" {
		f, err := os.Create(*cpuProfile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		_ = pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	if *a2lPath == "" || *dataPath == "" {
		flag.Usage()
		return 2
	}
	t0 := time.Now()
	cd, err := cr.ReadCalibration(*a2lPath, *dataPath, cr.WithLogger(logger), cr.WithParallelism(*workers))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	t1 := time.Now()
	writeProfile("heap", *heapAfterParse)
	defer runtime.KeepAlive(&cd)
	o := out{Errors: map[string]string{}}
	if *parseOnly {
		o.ParseMs = float64(t1.Sub(t0).Microseconds()) / 1000
		_ = json.NewEncoder(os.Stdout).Encode(o)
		return 0
	}
	if *only != "" {
		v, err := cd.ReadValues(*only)
		if err != nil {
			o.Errors[*only] = err.Error()
		}
		o.Values = v
	} else {
		vals, errs := cd.ReadAllValues()
		keys := make([]string, 0, len(errs))
		for k := range errs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			o.Errors[k] = errs[k].Error()
		}
		o.Values = vals
	}
	t2 := time.Now()
	o.ParseMs = float64(t1.Sub(t0).Microseconds()) / 1000
	o.ReadMs = float64(t2.Sub(t1).Microseconds()) / 1000
	if *reportFlag {
		vals, _ := o.Values.(map[string]a2l.CalibrationValues)
		errs := map[string]error{}
		for k, v := range o.Errors {
			errs[k] = fmt.Errorf("%s", v)
		}
		rep := buildReport(&cd, vals, errs)
		rep.ParseMs, rep.ReadMs = o.ParseMs, o.ReadMs
		_ = json.NewEncoder(os.Stdout).Encode(rep)
		return 0
	}
	if *summary {
		n := 0
		if m, ok := o.Values.(map[string]a2l.CalibrationValues); ok {
			n = len(m)
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"parse_ms": o.ParseMs, "read_ms": o.ReadMs, "objects": n, "errors": len(o.Errors)})
		return 0
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	if err := enc.Encode(o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// printMeasurements writes the MeasurementInfo of every MEASUREMENT as JSON.
func printMeasurements(a2lPath string, opts ...a2l.Option) error {
	if a2lPath == "" {
		return fmt.Errorf("-measurements needs -a2l")
	}
	a, err := a2l.ReadFile(a2lPath, opts...)
	if err != nil {
		return err
	}
	if len(a.Project.Modules) == 0 {
		return fmt.Errorf("no MODULE in %s", a2lPath)
	}
	m := &a.Project.Modules[0]
	names := m.MeasurementNames()
	infos := make([]a2l.MeasurementInfo, 0, len(names))
	for _, n := range names {
		mi, err := m.MeasurementInfo(n)
		if err != nil {
			return err
		}
		infos = append(infos, mi)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	return enc.Encode(map[string]any{"a2l": a2lPath, "measurements": infos})
}

// ifDataOut is one IF_DATA block in the output of -ifdata.
type ifDataOut struct {
	Segment string          `json:"segment,omitempty"` // MEMORY_SEGMENT the block belongs to
	Name    string          `json:"name"`
	Error   string          `json:"error,omitempty"`
	Data    *a2l.IfDataNode `json:"data,omitempty"`
}

// printIfData prints the interface description of the first module: the
// IF_DATA blocks of the module and of its memory segments.
func printIfData(a2lPath string, opts ...a2l.Option) error {
	if a2lPath == "" {
		return fmt.Errorf("-ifdata needs -a2l")
	}
	a, err := a2l.ReadFile(a2lPath, opts...)
	if err != nil {
		return err
	}
	if len(a.Project.Modules) == 0 {
		return fmt.Errorf("no MODULE in %s", a2lPath)
	}
	m := &a.Project.Modules[0]
	if _, err := m.A2ML(); err != nil {
		return err
	}
	var blocks []ifDataOut
	add := func(segment string, ids []a2l.IfData) {
		for _, id := range ids {
			o := ifDataOut{Segment: segment, Name: id.Name()}
			if o.Data, err = m.DecodeIfData(id); err != nil {
				o.Error = err.Error()
			}
			blocks = append(blocks, o)
		}
	}
	add("", m.IfData())
	for _, seg := range m.MemorySegmentNames() {
		add(seg, m.SegmentIfData(seg))
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	return enc.Encode(map[string]any{"a2l": a2lPath, "if_data": blocks})
}
