package a2l

import (
	"fmt"
	"math"
	"strings"
)

// noCompuMethod is the reserved conversion name for "no conversion".
const noCompuMethod = "NO_COMPU_METHOD"

// converter is a COMPU_METHOD with all its references resolved: compiled
// formula, conversion tables and the STATUS_STRING_REF table. Converters are
// built once after parsing and only read afterwards.
type converter struct {
	cm      *CompuMethod
	formula *CompiledFormula
	tab     *CompuTab
	vtab    *CompuVTab
	vrange  *CompuVTabRange
	// status texts that replace the numeric conversion (STATUS_STRING_REF)
	statusTab   *CompuVTab
	statusRange *CompuVTabRange
	// err is a resolution problem (missing table, invalid formula); it is
	// reported when a value has to be converted with this method
	err error
}

func (m *Module) newConverter(cm *CompuMethod) *converter {
	cv := &converter{cm: cm}
	if ref := cm.StatusStringRef.ConversionTable; cm.StatusStringRef.ConversionTableSet && ref != "" {
		if vt, ok := m.CompuVTabs[ref]; ok {
			cv.statusTab = &vt
		} else if vr, ok := m.CompuVTabRanges[ref]; ok {
			cv.statusRange = &vr
		} else {
			cv.err = because(ErrNotFound, "compu method %q: STATUS_STRING_REF table %q not found", cm.Name, ref)
			return cv
		}
	}
	switch cm.ConversionType {
	case Form:
		if len(cm.Formula) == 0 || len(cm.Formula[0].fx) == 0 {
			cv.err = fmt.Errorf("compu method %q: FORMULA missing", cm.Name)
			break
		}
		cv.formula, cv.err = CompileFormula(strings.Join(cm.Formula[0].fx, " "), m.ModPar.SystemConstants)
	case TabIntp, TabNointp:
		if ct, ok := m.CompuTabs[cm.CompuTabRef.ConversionTable]; ok {
			cv.tab = &ct
		} else {
			cv.err = because(ErrNotFound, "compu tab %q not found", cm.CompuTabRef.ConversionTable)
		}
	case TabVerb:
		ref := cm.CompuTabRef.ConversionTable
		if vt, ok := m.CompuVTabs[ref]; ok {
			cv.vtab = &vt
		} else if vr, ok := m.CompuVTabRanges[ref]; ok {
			cv.vrange = &vr
		} else {
			cv.err = because(ErrNotFound, "verbal conversion table %q not found", ref)
		}
	case Identical, Linear, RatFunc:
	default:
		cv.err = fmt.Errorf("compu method %q: unsupported conversion type %q", cm.Name, cm.ConversionType)
	}
	return cv
}

// prepareConversions resolves every COMPU_METHOD once after parsing; the
// converters are only read afterwards, so conversion may run concurrently.
func (m *Module) prepareConversions() {
	m.converters = make(map[string]*converter, len(m.CompuMethods))
	for name := range m.CompuMethods {
		cm := m.CompuMethods[name]
		m.converters[name] = m.newConverter(&cm)
	}
}

// converter returns the prepared converter; modules that were not built by
// the parser get an uncached one.
func (m *Module) converter(name string) (*converter, bool) {
	if cv, ok := m.converters[name]; ok {
		return cv, true
	}
	cm, ok := m.CompuMethods[name]
	if !ok {
		return nil, false
	}
	return m.newConverter(&cm), true
}

// ConvertToPhys converts an ECU internal value into its physical
// representation using the named COMPU_METHOD.
// For verbal conversions (TAB_VERB) and status texts (STATUS_STRING_REF) the
// text is returned and isText is true; phys then still holds the internal value.
func (m *Module) ConvertToPhys(compuMethod string, raw float64) (phys float64, text string, isText bool, err error) {
	if compuMethod == "" || compuMethod == noCompuMethod {
		return raw, "", false, nil
	}
	cv, ok := m.converter(compuMethod)
	if !ok {
		return raw, "", false, because(ErrNotFound, "compu method %q not found", compuMethod)
	}
	return cv.convert(raw)
}

func (cv *converter) convert(raw float64) (float64, string, bool, error) {
	// status texts are checked first and regardless of the limits
	if cv.statusTab != nil {
		if t, ok := lookupVTab(cv.statusTab, raw); ok {
			return raw, t, true, nil
		}
	} else if cv.statusRange != nil {
		if t, ok := lookupVTabRange(cv.statusRange, raw); ok {
			return raw, t, true, nil
		}
	}
	if cv.err != nil {
		return raw, "", false, cv.err
	}
	cm := cv.cm
	switch cm.ConversionType {
	case Identical:
		return raw, "", false, nil
	case Linear:
		return cm.CoeffsLinear.A*raw + cm.CoeffsLinear.B, "", false, nil
	case RatFunc:
		p, err := invertRatFunc(cm.Coeffs, raw)
		return p, "", false, err
	case Form:
		p, err := cv.formula.EvalX(raw)
		return p, "", false, err
	case TabIntp, TabNointp:
		return evalCompuTab(cv.tab, cm.ConversionType == TabIntp, raw)
	case TabVerb:
		if cv.vtab != nil {
			if t, ok := lookupVTab(cv.vtab, raw); ok {
				return raw, t, true, nil
			}
			return raw, unquote(cv.vtab.DefaultValue.DisplayString), true, nil
		}
		if t, ok := lookupVTabRange(cv.vrange, raw); ok {
			return raw, t, true, nil
		}
		return raw, unquote(cv.vrange.DefaultValue.DisplayString), true, nil
	}
	return raw, "", false, fmt.Errorf("compu method %q: unsupported conversion type %q", cm.Name, cm.ConversionType)
}

func lookupVTab(vt *CompuVTab, raw float64) (string, bool) {
	for i, in := range vt.InVal {
		if in == raw && i < len(vt.OutVal) {
			return unquote(vt.OutVal[i]), true
		}
	}
	return "", false
}

func lookupVTabRange(vr *CompuVTabRange, raw float64) (string, bool) {
	isInt := raw == math.Trunc(raw)
	for i := range vr.OutVal {
		if i >= len(vr.InValMin) || i >= len(vr.InValMax) {
			break
		}
		lo, hi := vr.InValMin[i], vr.InValMax[i]
		// integer values: [min, max]; float values: [min, max)
		if raw >= lo && (raw < hi || isInt && raw == hi) {
			return unquote(vr.OutVal[i]), true
		}
	}
	return "", false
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

// unquote strips the double quotes the tokenizer keeps around A2L strings
// and resolves the escape sequences of the data type string: a backslash
// before a quotation mark, an inverted comma, a backslash, n, r or t, and
// two quotation marks in a row for one (the form of old description
// files). Any other backslash stays as it is.
func unquote(s string) string {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return s
	}
	s = s[1 : len(s)-1]
	if !strings.ContainsAny(s, "\"\\") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c != '"' && c != '\\') || i+1 == len(s) {
			b.WriteByte(c)
			continue
		}
		next := s[i+1]
		switch {
		case next == '"', c == '\\' && (next == '\'' || next == '\\'):
			c = next
		case c == '\\' && next == 'n':
			c = '\n'
		case c == '\\' && next == 'r':
			c = '\r'
		case c == '\\' && next == 't':
			c = '\t'
		default:
			b.WriteByte(c)
			continue
		}
		b.WriteByte(c)
		i++
	}
	return b.String()
}

// unquoteAll returns the strings of a text that holds several A2L strings
// one after the other, as the parser keeps the lines of an
// ANNOTATION_TEXT.
func unquoteAll(s string) []string {
	var out []string
	for i := 0; i < len(s); i++ {
		if s[i] != '"' {
			continue
		}
		end := i + 1
		for end < len(s) {
			if s[end] == '\\' || (s[end] == '"' && end+1 < len(s) && s[end+1] == '"') {
				end += 2
				continue
			}
			if s[end] == '"' {
				break
			}
			end++
		}
		if end >= len(s) {
			break // no closing quotation mark
		}
		out = append(out, unquote(s[i:end+1]))
		i = end
	}
	return out
}
