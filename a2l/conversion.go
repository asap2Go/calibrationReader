package a2l

import (
	"fmt"
	"math"
	"strings"
)

// noCompuMethod is the reserved conversion name for "no conversion".
const noCompuMethod = "NO_COMPU_METHOD"

// ConvertToPhys converts an ECU internal value into its physical
// representation using the named COMPU_METHOD.
// For verbal conversions (TAB_VERB) the text is returned and isText is true;
// phys then still holds the internal value.
func (m *Module) ConvertToPhys(compuMethod string, raw float64) (phys float64, text string, isText bool, err error) {
	if compuMethod == "" || compuMethod == noCompuMethod {
		return raw, "", false, nil
	}
	cm, ok := m.CompuMethods[compuMethod]
	if !ok {
		return raw, "", false, fmt.Errorf("compu method %q not found", compuMethod)
	}
	switch cm.ConversionType {
	case Identical:
		return raw, "", false, nil
	case Linear:
		return cm.CoeffsLinear.A*raw + cm.CoeffsLinear.B, "", false, nil
	case RatFunc:
		p, err := invertRatFunc(cm.Coeffs, raw)
		return p, "", false, err
	case Form:
		if len(cm.Formula) == 0 || len(cm.Formula[0].fx) == 0 {
			return raw, "", false, fmt.Errorf("compu method %q: FORMULA missing", cm.Name)
		}
		env := &FormulaEnv{Vars: map[string][]float64{"X1": {raw}}, SystemConstants: m.ModPar.SystemConstants}
		p, err := EvalFormula(strings.Join(cm.Formula[0].fx, " "), env)
		return p, "", false, err
	case TabIntp, TabNointp:
		ct, ok := m.CompuTabs[cm.CompuTabRef.ConversionTable]
		if !ok {
			return raw, "", false, fmt.Errorf("compu tab %q not found", cm.CompuTabRef.ConversionTable)
		}
		return evalCompuTab(&ct, cm.ConversionType == TabIntp, raw)
	case TabVerb:
		ref := cm.CompuTabRef.ConversionTable
		if vt, ok := m.CompuVTabs[ref]; ok {
			for i, in := range vt.InVal {
				if in == raw && i < len(vt.OutVal) {
					return raw, unquote(vt.OutVal[i]), true, nil
				}
			}
			return raw, unquote(vt.DefaultValue.DisplayString), true, nil
		}
		if vr, ok := m.CompuVTabRanges[ref]; ok {
			isInt := raw == math.Trunc(raw)
			for i := range vr.OutVal {
				if i >= len(vr.InValMin) || i >= len(vr.InValMax) {
					break
				}
				lo, hi := vr.InValMin[i], vr.InValMax[i]
				// integer values: [min, max]; float values: [min, max)
				if raw >= lo && (raw < hi || isInt && raw == hi) {
					return raw, unquote(vr.OutVal[i]), true, nil
				}
			}
			return raw, unquote(vr.DefaultValue.DisplayString), true, nil
		}
		return raw, "", false, fmt.Errorf("verbal conversion table %q not found", ref)
	}
	return raw, "", false, fmt.Errorf("compu method %q: unsupported conversion type %q", cm.Name, cm.ConversionType)
}

func evalCompuTab(ct *CompuTab, interpolate bool, raw float64) (float64, string, bool, error) {
	n := len(ct.InVal)
	if n == 0 || len(ct.OutVal) < n {
		return raw, "", false, fmt.Errorf("compu tab %q is empty", ct.Name)
	}
	outOfRange := func() (float64, string, bool, error) {
		if ct.DefaultValueNumeric.DisplayValueSet {
			return ct.DefaultValueNumeric.DisplayValue, "", false, nil
		}
		if ct.DefaultValue.DisplayStringSet {
			return raw, unquote(ct.DefaultValue.DisplayString), true, nil
		}
		// no default: saturate at the table borders
		if raw < ct.InVal[0] {
			return ct.OutVal[0], "", false, nil
		}
		return ct.OutVal[n-1], "", false, nil
	}
	if raw < ct.InVal[0] || raw > ct.InVal[n-1] {
		return outOfRange()
	}
	for i := 0; i < n; i++ {
		if ct.InVal[i] == raw {
			return ct.OutVal[i], "", false, nil
		}
	}
	if !interpolate {
		// TAB_NOINTP: no exact match → nearest lower table entry
		for i := n - 1; i >= 0; i-- {
			if ct.InVal[i] <= raw {
				return ct.OutVal[i], "", false, nil
			}
		}
		return outOfRange()
	}
	for i := 0; i < n-1; i++ {
		x0, x1 := ct.InVal[i], ct.InVal[i+1]
		if raw >= x0 && raw <= x1 {
			y0, y1 := ct.OutVal[i], ct.OutVal[i+1]
			return y0 + (raw-x0)*(y1-y0)/(x1-x0), "", false, nil
		}
	}
	return outOfRange()
}

// invertRatFunc solves INT = (a*P² + b*P + c) / (d*P² + e*P + f) for P.
func invertRatFunc(cf Coeffs, in float64) (float64, error) {
	a, b, c, d, e, f := cf.A, cf.B, cf.C, cf.D, cf.E, cf.F
	// (a - in*d) P² + (b - in*e) P + (c - in*f) = 0
	qa, qb, qc := a-in*d, b-in*e, c-in*f
	if math.Abs(qa) < 1e-300 {
		if math.Abs(qb) < 1e-300 {
			return math.NaN(), fmt.Errorf("RAT_FUNC not invertible for value %v", in)
		}
		return -qc / qb, nil
	}
	disc := qb*qb - 4*qa*qc
	if disc < 0 {
		return math.NaN(), fmt.Errorf("RAT_FUNC has no real inverse for value %v", in)
	}
	r1 := (-qb + math.Sqrt(disc)) / (2 * qa)
	r2 := (-qb - math.Sqrt(disc)) / (2 * qa)
	// prefer the non-negative / smaller magnitude root (spec requires invertibility
	// within the object limits, which the caller does not pass in here)
	if math.Abs(r1) <= math.Abs(r2) {
		return r1, nil
	}
	return r2, nil
}

// unquote strips the double quotes the tokenizer keeps around A2L strings.
func unquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
