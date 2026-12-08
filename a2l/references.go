package a2l

import (
	"fmt"
	"sort"
)

// UnresolvedReferences checks the dependencies of every calibration object
// once, without reading values: record layout (and its elements),
// conversion methods with their tables and formulas, common and curve axes,
// the inputs of dependent and virtual characteristics, plus the problems of
// the instance and variant expansion. An empty result means ReadValues
// finds everything it needs for every object.
func (m *Module) UnresolvedReferences() []error {
	var errs []error
	add := func(format string, a ...interface{}) {
		errs = append(errs, fmt.Errorf(format, a...))
	}
	conv := func(obj, cm string) {
		if cm == "" || cm == noCompuMethod {
			return
		}
		cv, ok := m.converter(cm)
		if !ok {
			add("%s: COMPU_METHOD %q not found", obj, cm)
		} else if cv.err != nil {
			add("%s: %v", obj, cv.err)
		}
	}
	layout := func(obj, rl string) {
		li, ok := m.layout(rl)
		if !ok {
			add("%s: RECORD_LAYOUT %q not found", obj, rl)
		} else if li.err != nil {
			add("%s: RECORD_LAYOUT %s: %v", obj, rl, li.err)
		}
	}
	names := make([]string, 0, len(m.Characteristics))
	for n := range m.Characteristics {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := m.Characteristics[n]
		obj := "CHARACTERISTIC " + n
		if len(c.virtualCharacteristic) > 0 && c.virtualCharacteristic[0].formulaSet {
			vc := c.virtualCharacteristic[0]
			if _, err := m.formula(vc.formula); err != nil {
				add("%s: VIRTUAL_CHARACTERISTIC: %v", obj, err)
			}
			for _, r := range vc.characteristic {
				if _, ok := m.Characteristics[r]; !ok {
					add("%s: VIRTUAL_CHARACTERISTIC input %q not found", obj, r)
				}
			}
			conv(obj, c.conversion)
			continue
		}
		layout(obj, c.Deposit)
		conv(obj, c.conversion)
		for _, dc := range c.dependentCharacteristic {
			if _, err := CompileFormula(dc.formula, m.ModPar.SystemConstants); err != nil {
				add("%s: DEPENDENT_CHARACTERISTIC: %v", obj, err)
			}
			for _, r := range dc.characteristic {
				if _, ok := m.Characteristics[r]; !ok {
					add("%s: DEPENDENT_CHARACTERISTIC input %q not found", obj, r)
				}
			}
		}
		for d := 0; d < dimsOf(c.Type) && d < len(c.axisDescr); d++ {
			ad := &c.axisDescr[d]
			axis := fmt.Sprintf("%s axis %d", obj, d+1)
			conv(axis, ad.conversion)
			switch ad.attribute {
			case comAxis:
				if _, ok := m.AxisPts[ad.axisPtsRef.axisPoints]; !ok {
					add("%s: AXIS_PTS %q not found", axis, ad.axisPtsRef.axisPoints)
				}
			case curveAxis:
				if _, ok := m.Characteristics[ad.curveAxisRef.curveAxis]; !ok {
					add("%s: CURVE_AXIS %q not found", axis, ad.curveAxisRef.curveAxis)
				}
			case resAxis:
				if _, ok := m.AxisPts[ad.axisPtsRef.axisPoints]; !ok {
					add("%s: RES_AXIS %q not found", axis, ad.axisPtsRef.axisPoints)
				}
			}
		}
		if dimsOf(c.Type) > len(c.axisDescr) {
			add("%s: %d AXIS_DESCR for type %s", obj, len(c.axisDescr), c.Type)
		}
	}
	names = names[:0]
	for n := range m.AxisPts {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		ap := m.AxisPts[n]
		obj := "AXIS_PTS " + n
		layout(obj, ap.depositIdent)
		conv(obj, ap.conversion)
	}
	errs = append(errs, m.instanceErrors...)
	return append(errs, m.variantErrors...)
}
