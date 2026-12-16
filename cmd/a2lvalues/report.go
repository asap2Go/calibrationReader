package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"

	cr "github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
)

// report is a compact quality summary of one A2L/data pair (flag -report).
type report struct {
	ParseMs        float64           `json:"parse_ms"`
	ReadMs         float64           `json:"read_ms"`
	Objects        int               `json:"objects"`
	Decoded        int               `json:"decoded"`
	ByKind         map[string]int    `json:"by_kind"`
	ErrCats        map[string]int    `json:"err_cats,omitempty"`
	ErrSamples     map[string]string `json:"err_samples,omitempty"`
	Values         int               `json:"values_checked"`
	OutOfLimits    int               `json:"out_of_limits"`
	ObjOutOfLimits int               `json:"objects_out_of_limits"`
	OOLSamples     []string          `json:"ool_samples,omitempty"`
	NaN            int               `json:"nan_values"`
	AxesChecked    int               `json:"axes_checked"`
	AxesNonMono    int               `json:"axes_non_monotonic"`
	NonMonoSamples []string          `json:"nonmono_samples,omitempty"`
	EPK            a2l.EPKCheck      `json:"epk"`
	FlashSize      uint64            `json:"flash_code_data_size"`
	FlashCovered   uint64            `json:"flash_code_data_covered"`
	Warnings       []string          `json:"warnings,omitempty"`
}

var (
	reQuoted = regexp.MustCompile(`"[^"]*"`)
	reHex    = regexp.MustCompile(`0x[0-9A-Fa-f]+`)
	reNum    = regexp.MustCompile(`-?\b\d+(\.\d+)?\b`)
)

// errCategory removes object names and numbers so that errors can be counted by kind.
func errCategory(e error) string {
	// what is wrong with the last object the error leads to; an object
	// that does not exist keeps its kind
	for {
		var oe *a2l.ObjectError
		if !errors.As(e, &oe) || oe.Err == a2l.ErrNotFound {
			break
		}
		e = oe.Err
	}
	s := e.Error()
	s = reQuoted.ReplaceAllString(s, `"…"`)
	s = reHex.ReplaceAllString(s, "0x…")
	return reNum.ReplaceAllString(s, "N")
}

func monotonic(v []float64) bool {
	inc, dec := true, true
	for i := 1; i < len(v); i++ {
		if v[i] < v[i-1] {
			inc = false
		}
		if v[i] > v[i-1] {
			dec = false
		}
	}
	return inc || dec
}

func head(v []float64) []float64 {
	if len(v) > 10 {
		return v[:10]
	}
	return v
}

func buildReport(cd *cr.CalibrationData, vals map[string]a2l.CalibrationValues, errs map[string]error) report {
	r := report{Objects: len(vals) + len(errs), Decoded: len(vals), ByKind: map[string]int{}, Warnings: cd.Warnings()}
	if len(errs) > 0 {
		r.ErrCats, r.ErrSamples = map[string]int{}, map[string]string{}
		for n, e := range errs {
			c := errCategory(e)
			r.ErrCats[c]++
			if _, ok := r.ErrSamples[c]; !ok {
				r.ErrSamples[c] = n + ": " + e.Error()
			}
		}
	}
	for n, v := range vals {
		r.ByKind[v.Kind]++
		if v.LimitsSet && v.Text == nil && v.RescalePairs == nil {
			tol := 1e-6 * math.Max(1, math.Max(math.Abs(v.LowerLimit), math.Abs(v.UpperLimit)))
			bad := 0
			for _, x := range v.Phys {
				r.Values++
				if math.IsNaN(x) {
					r.NaN++
				} else if x < v.LowerLimit-tol || x > v.UpperLimit+tol {
					bad++
				}
			}
			if bad > 0 {
				r.OutOfLimits += bad
				r.ObjOutOfLimits++
				if len(r.OOLSamples) < 5 {
					r.OOLSamples = append(r.OOLSamples, fmt.Sprintf("%s %s [%g,%g] %v", n, v.Kind, v.LowerLimit, v.UpperLimit, head(v.Phys)))
				}
			}
		}
		axes := v.Axes
		if v.Kind == "AXIS_PTS" && v.RescalePairs == nil {
			axes = append(axes, a2l.AxisValues{Attribute: "AXIS_PTS", Phys: v.Phys})
		}
		for _, ax := range axes {
			if (ax.Attribute == "STD_AXIS" || ax.Attribute == "COM_AXIS" || ax.Attribute == "AXIS_PTS") && ax.Text == nil && len(ax.Phys) >= 2 {
				r.AxesChecked++
				if !monotonic(ax.Phys) {
					r.AxesNonMono++
					if len(r.NonMonoSamples) < 5 {
						r.NonMonoSamples = append(r.NonMonoSamples, fmt.Sprintf("%s %s %v", n, ax.Attribute, head(ax.Phys)))
					}
				}
			}
		}
	}
	r.EPK, _ = cd.CheckEPK()
	segs, _ := cd.SegmentCoverage()
	for _, s := range segs {
		if s.MemoryType == "FLASH" && (s.PrgType == "CODE" || s.PrgType == "DATA" || s.PrgType == "OFFLINE_DATA") {
			r.FlashSize += uint64(s.Size)
			r.FlashCovered += uint64(s.Covered)
		}
	}
	return r
}
