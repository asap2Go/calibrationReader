package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	cr "github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
)

const (
	demoA2L  = "../../testing/ASAP2_Demo_V171.a2l"
	demoData = "../../testing/ASAP2_Demo_V171.hex"
)

// command runs the command with the arguments and returns what it
// printed and its exit status.
func command(t *testing.T, args ...string) (string, int) {
	t.Helper()
	oldArgs, oldFlags, oldOut, oldErr, oldRate := os.Args, flag.CommandLine, os.Stdout, os.Stderr, runtime.MemProfileRate
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		os.Args, flag.CommandLine, os.Stdout, os.Stderr, runtime.MemProfileRate = oldArgs, oldFlags, oldOut, oldErr, oldRate
		out.Close()
		null.Close()
	}()
	os.Args = append([]string{"a2lvalues"}, args...)
	flag.CommandLine = flag.NewFlagSet("a2lvalues", flag.ContinueOnError)
	flag.CommandLine.SetOutput(io.Discard)
	os.Stdout, os.Stderr = out, null
	code := run()
	printed, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(printed), code
}

// decode reads what the command printed.
func decode(t *testing.T, printed string, into interface{}) {
	t.Helper()
	if err := json.Unmarshal([]byte(printed), into); err != nil {
		t.Fatalf("%v in what was printed: %.300s", err, printed)
	}
}

type printedValues struct {
	Values  map[string]a2l.CalibrationValues `json:"values"`
	Errors  map[string]string                `json:"errors"`
	ParseMs float64                          `json:"parse_ms"`
}

// All values of the demo, and the ways to print fewer.
func TestValuesOfTheDemo(t *testing.T) {
	printed, code := command(t, "-a2l", demoA2L, "-data", demoData, "-workers", "2", "-verbose")
	var all printedValues
	decode(t, printed, &all)
	scalar, curve := all.Values["ASAM.C.SCALAR.UBYTE.IDENTICAL"], all.Values["ASAM.C.CURVE.STD_AXIS"]
	if code != 0 || len(all.Values) != 111 || len(all.Errors) != 0 || all.ParseMs <= 0 || !reflect.DeepEqual(scalar.Phys, []float64{20}) || scalar.Unit != "hours" ||
		len(curve.Axes) != 1 || !reflect.DeepEqual(curve.Axes[0].Phys, []float64{-5, -1, 2, 4, 5, 8, 14, 22}) {
		t.Errorf("all values: status %d, %d values, errors %v, the scalar %+v, the curve %+v", code, len(all.Values), all.Errors, scalar, curve)
	}
	if !strings.Contains(printed, "\n \"values\": {") {
		t.Errorf("the values are not printed on lines of their own: %.80q", printed)
	}

	var one struct {
		Values a2l.CalibrationValues `json:"values"`
		Errors map[string]string     `json:"errors"`
	}
	printed, code = command(t, "-a2l", demoA2L, "-data", demoData, "-name", "ASAM.C.SCALAR.UBYTE.IDENTICAL")
	decode(t, printed, &one)
	if code != 0 || one.Values.Name != "ASAM.C.SCALAR.UBYTE.IDENTICAL" || !reflect.DeepEqual(one.Values.Raw, []float64{20}) || len(one.Errors) != 0 {
		t.Errorf("one value: status %d, %+v, %v", code, one.Values, one.Errors)
	}
	one.Errors = nil
	printed, code = command(t, "-a2l", demoA2L, "-data", demoData, "-name", "NoSuchObject")
	decode(t, printed, &one)
	if code != 0 || !strings.Contains(one.Errors["NoSuchObject"], "NoSuchObject") || one.Values.Name != "" {
		t.Errorf("an object that is not there: status %d, %+v, %v", code, one.Values, one.Errors)
	}

	var summary map[string]float64
	printed, code = command(t, "-a2l", demoA2L, "-data", demoData, "-summary")
	decode(t, printed, &summary)
	if code != 0 || summary["objects"] != 111 || summary["errors"] != 0 || len(summary) != 4 {
		t.Errorf("the summary: status %d, %v", code, summary)
	}
	var parsed printedValues
	printed, code = command(t, "-a2l", demoA2L, "-data", demoData, "-parse-only")
	decode(t, printed, &parsed)
	if code != 0 || parsed.Values != nil || parsed.ParseMs <= 0 {
		t.Errorf("parsing alone: status %d, %.200s", code, printed)
	}
}

// The report counts what the values of the demo are like.
func TestReportOfTheDemo(t *testing.T) {
	printed, code := command(t, "-a2l", demoA2L, "-data", demoData, "-report")
	var r report
	decode(t, printed, &r)
	kinds := 0
	for _, n := range r.ByKind {
		kinds += n
	}
	if code != 0 || r.Objects != 111 || r.Decoded != 111 || kinds != 111 || r.ByKind["VALUE"] != 67 || r.ByKind["CURVE"] != 16 || r.ByKind["AXIS_PTS"] != 3 || r.ErrCats != nil {
		t.Errorf("status %d, the objects of the report: %+v", code, r)
	}
	// 16 objects of the demo hold values outside their limits, and two of
	// its axes are filled with bytes that are no axis
	if r.Values != 720 || r.OutOfLimits != 49 || r.ObjOutOfLimits != 16 || len(r.OOLSamples) != 5 || r.NaN != 0 || r.AxesChecked != 38 || r.AxesNonMono != 2 || len(r.NonMonoSamples) != 2 {
		t.Errorf("the values of the report: %+v", r)
	}
	if r.EPK.Declared || r.FlashSize != 133228 || r.FlashCovered != r.FlashSize || r.ParseMs <= 0 {
		t.Errorf("identifier and memory in the report: %+v", r)
	}
}

// What is counted, on values made for it.
func TestReportCounts(t *testing.T) {
	cd, err := cr.ReadCalibration(demoA2L, demoData)
	if err != nil {
		t.Fatal(err)
	}
	long := make([]float64, 12)
	for i := range long {
		long[i] = float64(i)
	}
	values := map[string]a2l.CalibrationValues{
		"inside":    {Kind: "VALUE", Phys: []float64{0, 10, 10.000001}, LowerLimit: 0, UpperLimit: 10, LimitsSet: true},
		"outside":   {Kind: "VALUE", Phys: []float64{-1, 5, 11, math.NaN()}, LowerLimit: 0, UpperLimit: 10, LimitsSet: true},
		"unlimited": {Kind: "VALUE", Phys: []float64{1e9}},
		"texts":     {Kind: "VALUE", Phys: []float64{99}, Text: []string{"x"}, LowerLimit: 0, UpperLimit: 1, LimitsSet: true},
		"rescaled":  {Kind: "AXIS_PTS", Phys: []float64{3, 1, 2}, RescalePairs: [][2]float64{{0, 0}}, LowerLimit: 0, UpperLimit: 1, LimitsSet: true},
		"points":    {Kind: "AXIS_PTS", Phys: []float64{3, 1, 2}},
		"falling":   {Kind: "AXIS_PTS", Phys: []float64{3, 2, 2, 1}},
		"curve": {Kind: "CURVE", Phys: long, Axes: []a2l.AxisValues{{Attribute: "STD_AXIS", Phys: long}, {Attribute: "FIX_AXIS", Phys: []float64{2, 1, 2}},
			{Attribute: "COM_AXIS", Phys: []float64{1}}, {Attribute: "STD_AXIS", Phys: []float64{2, 1, 2}, Text: []string{"a", "b", "c"}}}},
	}
	failed := map[string]error{
		"A": &a2l.ObjectError{Kind: "CHARACTERISTIC", Name: "A", Err: fmt.Errorf("COM_AXIS: %w",
			&a2l.ObjectError{Kind: "AXIS_PTS", Name: "A.x", Err: errors.New(`4 bytes at 0x1000 are not in the data file "a.hex"`)})},
		"B": &a2l.ObjectError{Kind: "CHARACTERISTIC", Name: "B", Err: fmt.Errorf("COM_AXIS: %w",
			&a2l.ObjectError{Kind: "AXIS_PTS", Name: "B.x", Err: errors.New(`16 bytes at 0x20FF are not in the data file "b.hex"`)})},
		"C": &a2l.ObjectError{Kind: "AXIS_PTS", Name: "C", Err: errors.New("element 3: -2.5 is no number")},
	}
	r := buildReport(&cd, values, failed)
	if r.Objects != 11 || r.Decoded != 8 || !reflect.DeepEqual(r.ByKind, map[string]int{"VALUE": 4, "AXIS_PTS": 3, "CURVE": 1}) {
		t.Errorf("the objects: %+v", r)
	}
	// the errors of A and B are of one kind, whatever object, address and file
	if want := map[string]int{`N bytes at 0x… are not in the data file "…"`: 2, "element N: N is no number": 1}; !reflect.DeepEqual(r.ErrCats, want) {
		t.Errorf("the kinds of errors: %v, want %v", r.ErrCats, want)
	}
	if s := r.ErrSamples["element N: N is no number"]; s != "C: AXIS_PTS C: element 3: -2.5 is no number" || len(r.ErrSamples) != 2 {
		t.Errorf("the examples of errors: %v", r.ErrSamples)
	}
	// seven values have limits and are numbers; two of one object are outside, one is no number
	if r.Values != 7 || r.OutOfLimits != 2 || r.ObjOutOfLimits != 1 || r.NaN != 1 || len(r.OOLSamples) != 1 || !strings.HasPrefix(r.OOLSamples[0], "outside VALUE [0,10] [-1 5 11 NaN]") {
		t.Errorf("the limits: %d values, %d outside in %d objects, %d no numbers, %q", r.Values, r.OutOfLimits, r.ObjOutOfLimits, r.NaN, r.OOLSamples)
	}
	// the axes with numbers and more than one point: of points, falling and the first of curve
	if r.AxesChecked != 3 || r.AxesNonMono != 1 || !reflect.DeepEqual(r.NonMonoSamples, []string{"points AXIS_PTS [3 1 2]"}) {
		t.Errorf("the axes: %d looked at, %d change direction, %q", r.AxesChecked, r.AxesNonMono, r.NonMonoSamples)
	}
	if got := head(long); len(got) != 10 || len(head(long[:3])) != 3 {
		t.Errorf("the first values of twelve: %v", got)
	}
	for _, c := range []struct {
		values []float64
		want   bool
	}{{nil, true}, {[]float64{1}, true}, {[]float64{1, 1, 2}, true}, {[]float64{2, 1, 1}, true}, {[]float64{1, 1}, true}, {[]float64{1, 2, 1}, false}, {[]float64{2, 1, 2}, false}} {
		if monotonic(c.values) != c.want {
			t.Errorf("%v goes one way: %v", c.values, !c.want)
		}
	}
}

// Measurements and the data of the interfaces need the description
// alone.
func TestDescriptionOfTheDemo(t *testing.T) {
	printed, code := command(t, "-a2l", demoA2L, "-measurements")
	var m struct {
		A2L          string                `json:"a2l"`
		Measurements []a2l.MeasurementInfo `json:"measurements"`
	}
	decode(t, printed, &m)
	found := false
	for _, info := range m.Measurements {
		if info.Name == "ASAM.M.SCALAR.UBYTE.IDENTICAL" {
			found = info.DataType == "UBYTE" && info.Unit == "hours" && info.Address == 80384 && info.Linear && info.Factor == 1 && info.UpperLimit == 255
		}
	}
	if code != 0 || m.A2L != demoA2L || len(m.Measurements) != 31 || !found {
		t.Errorf("the measurements: status %d, %d of them, the scalar as expected: %v", code, len(m.Measurements), found)
	}
	printed, code = command(t, "-a2l", demoA2L, "-ifdata")
	var d struct {
		IfData []ifDataOut `json:"if_data"`
	}
	decode(t, printed, &d)
	var blocks []string
	for _, b := range d.IfData {
		blocks = append(blocks, b.Segment+"/"+b.Name+"/"+b.Error)
		if b.Data == nil || b.Data.Tag != "IF_DATA" || len(b.Data.Children) == 0 {
			t.Errorf("the data of %s: %+v", b.Name, b.Data)
		}
	}
	if want := []string{"/ETK/", "/XCP/", "ECU_Code/XCP/"}; code != 0 || !reflect.DeepEqual(blocks, want) {
		t.Errorf("the data of the interfaces: status %d, %q", code, blocks)
	}
}

// Calls that cannot work end with a status that is not 0 and print
// no values.
func TestCallsThatFail(t *testing.T) {
	dir := t.TempDir()
	noModule := filepath.Join(dir, "empty.a2l")
	if err := os.WriteFile(noModule, []byte("ASAP2_VERSION 1 71\n/begin PROJECT p \"\"\n/end PROJECT\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		want int
	}{
		{nil, 2},
		{[]string{"-a2l", demoA2L}, 2},
		{[]string{"-data", demoData}, 2},
		{[]string{"-a2l", filepath.Join(dir, "gone.a2l"), "-data", demoData}, 1},
		{[]string{"-a2l", demoA2L, "-data", filepath.Join(dir, "gone.hex")}, 1},
		{[]string{"-measurements"}, 1},
		{[]string{"-measurements", "-a2l", filepath.Join(dir, "gone.a2l")}, 1},
		{[]string{"-measurements", "-a2l", noModule}, 1},
		{[]string{"-ifdata"}, 1},
		{[]string{"-ifdata", "-a2l", filepath.Join(dir, "gone.a2l")}, 1},
		{[]string{"-ifdata", "-a2l", noModule}, 1},
		{[]string{"-a2l", demoA2L, "-data", demoData, "-cpuprofile", filepath.Join(dir, "no", "such", "folder", "cpu.prof")}, 1},
	} {
		if printed, code := command(t, c.args...); code != c.want || strings.Contains(printed, "values") || strings.Contains(printed, "measurements") {
			t.Errorf("%q: status %d, want %d; printed %.100q", c.args, code, c.want, printed)
		}
	}
}

// The profiles that are asked for are written.
func TestProfiles(t *testing.T) {
	dir := t.TempDir()
	cpu, mem, heap := filepath.Join(dir, "cpu.prof"), filepath.Join(dir, "mem.prof"), filepath.Join(dir, "heap.prof")
	printed, code := command(t, "-a2l", demoA2L, "-data", demoData, "-summary", "-cpuprofile", cpu, "-memprofile", mem, "-heapprofile-parse", heap, "-memprofilerate", "4096")
	if code != 0 || !strings.Contains(printed, `"objects":111`) {
		t.Errorf("status %d, printed %.200q", code, printed)
	}
	for _, name := range []string{cpu, mem, heap} {
		if info, err := os.Stat(name); err != nil || info.Size() == 0 {
			t.Errorf("the profile %s: %v", filepath.Base(name), err)
		}
	}
	// a profile that cannot be written does not keep the values back
	printed, code = command(t, "-a2l", demoA2L, "-data", demoData, "-summary", "-memprofile", filepath.Join(dir, "no", "such", "folder", "mem.prof"))
	if code != 0 || !strings.Contains(printed, `"objects":111`) {
		t.Errorf("a profile of the memory that cannot be written: status %d, printed %.200q", code, printed)
	}
}

// The kind of an error is the error without what differs from object
// to object: names, addresses, numbers, texts.
func TestErrorCategories(t *testing.T) {
	object := func(kind, name string, err error) error { return &a2l.ObjectError{Kind: kind, Name: name, Err: err} }
	for _, c := range []struct {
		err  error
		want string
	}{
		{object("CHARACTERISTIC", "ASAM.C.X", errors.New("element 3: 300 is outside the limits [0, 256]")), "element N: N is outside the limits [N, N]"},
		{object("CHARACTERISTIC", "A", fmt.Errorf("CURVE_AXIS: %w", object("CHARACTERISTIC", "B", errors.New(`no record layout "RL.1"`)))), `no record layout "…"`},
		{object("AXIS_PTS", "P", errors.New("4 bytes at 0x80FFEE are not there")), "N bytes at 0x… are not there"},
		{object("BLOB", "B", fmt.Errorf("VIRTUAL_CHARACTERISTIC: %w", object("CHARACTERISTIC", "V", fmt.Errorf("RES_AXIS: %w", object("AXIS_PTS", "R", errors.New("-1.5 points")))))), "N points"},
		{object("CHARACTERISTIC", "A", fmt.Errorf("COM_AXIS: %w", object("AXIS_PTS", "X", a2l.ErrNotFound))), `COM_AXIS: AXIS_PTS "…" not found`},
		{errors.New("something else"), "something else"},
	} {
		if got := errCategory(c.err); got != c.want {
			t.Errorf("%v\n is of the kind %q, want %q", c.err, got, c.want)
		}
	}
}
