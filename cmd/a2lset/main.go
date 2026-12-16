// Command a2lset changes calibration values of an A2L/HEX (or S19) pair and
// writes the result as a new data file. The original data file is never
// modified.
//
//	a2lset -a2l ecu.a2l -data ecu.hex -out new.hex -set 'NAME=12.5' -set 'MAP[2,1]=40' -set 'TEXT="abc"'
//
// Forms of -set (repeatable):
//
//	NAME=1.5            all values of the object (one value, or a comma separated list)
//	NAME[3]=1.5         one element, index X[,Y[,Z]] counted from 0
//	NAME@X=1,2,3        the points of a STD_AXIS (X, Y, Z, 4, 5); NAME@X[0]=1 for one point
//	NAME="text"         an ASCII object, or the text of a verbal conversion
//
// Values are physical values unless -raw is given. DEPENDENT_CHARACTERISTICs
// of changed objects are recalculated unless -no-dependents is given.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	cr "github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
	"log/slog"
)

type setFlags []string

func (s *setFlags) String() string     { return strings.Join(*s, " ") }
func (s *setFlags) Set(v string) error { *s = append(*s, v); return nil }

var axisNames = map[string]int{"X": 0, "Y": 1, "Z": 2, "4": 3, "5": 4}

type edit struct {
	name  string
	axis  int // -1: function values
	index []int
	value string
}

// parseEdit splits NAME[@AXIS][[i,j]]=VALUE. Names may contain brackets
// themselves, so an index is only split off when the rest is a known object.
func parseEdit(arg string, known func(string) bool) (edit, error) {
	eq := strings.Index(arg, "=")
	if eq <= 0 {
		return edit{}, fmt.Errorf("-set %q: expected NAME=VALUE", arg)
	}
	e := edit{axis: -1, value: strings.TrimSpace(arg[eq+1:])}
	left := strings.TrimSpace(arg[:eq])
	if known(left) {
		e.name = left
		return e, nil
	}
	if strings.HasSuffix(left, "]") {
		if i := strings.LastIndex(left, "["); i > 0 {
			for _, p := range strings.Split(left[i+1:len(left)-1], ",") {
				n, err := strconv.Atoi(strings.TrimSpace(p))
				if err != nil || n < 0 {
					return edit{}, fmt.Errorf("-set %q: bad index", arg)
				}
				e.index = append(e.index, n)
			}
			left = left[:i]
		}
	}
	if i := strings.LastIndex(left, "@"); i > 0 {
		ax, ok := axisNames[strings.ToUpper(left[i+1:])]
		if !ok {
			return edit{}, fmt.Errorf("-set %q: unknown axis %q", arg, left[i+1:])
		}
		e.axis, left = ax, left[:i]
	}
	if !known(left) {
		return edit{}, fmt.Errorf("-set %q: no CHARACTERISTIC or AXIS_PTS named %q", arg, left)
	}
	e.name = left
	return e, nil
}

func flatIndex(idx, dims []int) (int, error) {
	if len(idx) > len(dims) {
		return 0, fmt.Errorf("%d indices for %d dimensions", len(idx), len(dims))
	}
	k, stride := 0, 1
	for d, i := range idx {
		if i >= dims[d] {
			return 0, fmt.Errorf("index %d out of range (dimension has %d)", i, dims[d])
		}
		k += i * stride
		stride *= dims[d]
	}
	return k, nil
}

func parseNumbers(s string) ([]float64, error) {
	var out []float64
	for _, p := range strings.Split(s, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return nil, fmt.Errorf("bad number %q", p)
		}
		out = append(out, v)
	}
	return out, nil
}

func run() error {
	a2lPath := flag.String("a2l", "", "A2L file")
	dataPath := flag.String("data", "", "Intel HEX or S19 file to read")
	outPath := flag.String("out", "", "data file to write (must differ from -data)")
	raw := flag.Bool("raw", false, "values are ECU internal values instead of physical values")
	ignoreLimits := flag.Bool("ignore-limits", false, "write values outside the limits of the object")
	ignoreReadOnly := flag.Bool("ignore-read-only", false, "write objects marked READ_ONLY")
	ignoreMonotony := flag.Bool("ignore-monotony", false, "write axis points that do not have the monotony of their axis (MONOTONY, or without it: neither rising nor falling throughout)")
	noDeps := flag.Bool("no-dependents", false, "do not recalculate DEPENDENT_CHARACTERISTICs")
	verbose := flag.Bool("verbose", false, "print warnings and errors of the parsers to stderr")
	var sets setFlags
	flag.Var(&sets, "set", "change to apply, repeatable (see package comment)")
	flag.Parse()
	if *a2lPath == "" || *dataPath == "" || *outPath == "" || len(sets) == 0 {
		flag.Usage()
		return fmt.Errorf("-a2l, -data, -out and at least one -set are required")
	}
	var logger *slog.Logger // nil logs nothing
	if *verbose {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	}
	cd, err := cr.ReadCalibration(*a2lPath, *dataPath, cr.WithLogger(logger))
	if err != nil {
		return err
	}
	m, err := cd.Module()
	if err != nil {
		return err
	}
	mem := cd.Memory
	opt := a2l.WriteOptions{IgnoreLimits: *ignoreLimits, IgnoreReadOnly: *ignoreReadOnly, IgnoreMonotony: *ignoreMonotony}
	known := func(n string) bool {
		_, c := m.Characteristics[n]
		_, a := m.AxisPts[n]
		return c || a
	}
	var changed []string
	for _, arg := range sets {
		e, err := parseEdit(arg, known)
		if err != nil {
			return err
		}
		cur, err := m.ReadValues(e.name, mem)
		if err != nil {
			return err
		}
		isText := len(e.value) >= 2 && strings.HasPrefix(e.value, `"`) && strings.HasSuffix(e.value, `"`)
		text := strings.Trim(e.value, `"`)
		switch {
		case cur.Kind == "ASCII":
			err = m.WriteString(e.name, mem, text, opt)
		case isText:
			texts := append([]string(nil), cur.Text...)
			if len(texts) == 0 {
				return fmt.Errorf("-set %q: %s has no verbal conversion", arg, e.name)
			}
			if e.index == nil {
				for i := range texts {
					texts[i] = text
				}
			} else {
				k, ierr := flatIndex(e.index, cur.Dims)
				if ierr != nil {
					return fmt.Errorf("-set %q: %v", arg, ierr)
				}
				texts[k] = text
			}
			err = m.WriteText(e.name, mem, texts, opt)
		default:
			nums, perr := parseNumbers(e.value)
			if perr != nil {
				return fmt.Errorf("-set %q: %v", arg, perr)
			}
			// current values in the unit that is written
			vals, dims := cur.Phys, cur.Dims
			if *raw {
				vals = cur.Raw
			}
			if e.axis >= 0 {
				if e.axis >= len(cur.Axes) {
					return fmt.Errorf("-set %q: %s has no axis %d", arg, e.name, e.axis)
				}
				vals, dims = cur.Axes[e.axis].Phys, []int{len(cur.Axes[e.axis].Phys)}
				if *raw {
					vals = cur.Axes[e.axis].Raw
				}
			}
			vals = append([]float64(nil), vals...)
			switch {
			case e.index != nil:
				k, ierr := flatIndex(e.index, dims)
				if ierr != nil || len(nums) != 1 {
					return fmt.Errorf("-set %q: one value for one element expected (%v)", arg, ierr)
				}
				vals[k] = nums[0]
			case len(nums) == 1:
				for i := range vals {
					vals[i] = nums[0]
				}
			case len(nums) == len(vals):
				vals = nums
			default:
				return fmt.Errorf("-set %q: %d values given, object has %d", arg, len(nums), len(vals))
			}
			switch {
			case e.axis >= 0 && *raw:
				err = m.WriteAxisRaw(e.name, e.axis, mem, vals, opt)
			case e.axis >= 0:
				err = m.WriteAxisPhys(e.name, e.axis, mem, vals, opt)
			case *raw:
				err = m.WriteRaw(e.name, mem, vals, opt)
			default:
				err = m.WritePhys(e.name, mem, vals, opt)
			}
		}
		if err != nil {
			return err
		}
		now, err := m.ReadValues(e.name, mem)
		if err != nil {
			return err
		}
		fmt.Printf("%s: %s -> %s\n", e.name, show(cur, e.axis), show(now, e.axis))
		changed = append(changed, e.name)
	}
	if !*noDeps {
		deps, err := m.UpdateDependents(mem, changed, opt)
		if err != nil {
			return err
		}
		for _, d := range deps {
			v, _ := m.ReadValues(d, mem)
			fmt.Printf("%s (dependent): -> %s\n", d, show(v, -1))
		}
	}
	n, err := cd.SaveData(*dataPath, *outPath)
	if err != nil {
		return err
	}
	fmt.Printf("%s written: %d records differ from %s\n", *outPath, n, *dataPath)
	fmt.Println("note: checksums the ECU software keeps over its data are not updated")
	return nil
}

func show(v a2l.CalibrationValues, axis int) string {
	if v.Kind == "ASCII" {
		return strconv.Quote(v.String)
	}
	phys, text := v.Phys, v.Text
	if axis >= 0 && axis < len(v.Axes) {
		phys, text = v.Axes[axis].Phys, v.Axes[axis].Text
	}
	if text != nil {
		return fmt.Sprintf("%q", clip(text))
	}
	return fmt.Sprint(clip(phys))
}

func clip[T any](s []T) []T {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
