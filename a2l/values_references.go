package a2l

import (
	"fmt"
	"sort"
	"strconv"
)

// UnresolvedReferences checks the dependencies of every calibration object
// once, without reading values: record layout (and its elements),
// conversion methods with their tables and formulas, common and curve axes,
// the inputs of dependent and virtual characteristics, plus the problems of
// the instance and variant expansion. An empty result means ReadValues
// finds everything it needs for every object.
func (m *Module) UnresolvedReferences() []error {
	var errs []error
	// subject returns the error of an object, or of one of its axes
	type subject func(error) error
	add := func(of subject, err error) {
		errs = append(errs, of(err))
	}
	conv := func(of subject, cm string) {
		if cm == "" || cm == noCompuMethod {
			return
		}
		cv, ok := m.converter(cm)
		if !ok {
			add(of, because(ErrNotFound, "COMPU_METHOD %q not found", cm))
		} else if cv.err != nil {
			add(of, cv.err)
		}
	}
	layout := func(of subject, rl string) {
		li, ok := m.layout(rl)
		if !ok {
			add(of, because(ErrNotFound, "RECORD_LAYOUT %q not found", rl))
		} else if li.err != nil {
			add(of, fmt.Errorf("RECORD_LAYOUT %s: %w", rl, li.err))
		}
	}
	names := make([]string, 0, len(m.Characteristics))
	for n := range m.Characteristics {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := m.Characteristics[n]
		obj := func(err error) error { return objectError("CHARACTERISTIC", n, err) }
		if len(c.virtualCharacteristic) > 0 && c.virtualCharacteristic[0].formulaSet {
			vc := c.virtualCharacteristic[0]
			if _, err := m.formula(vc.formula); err != nil {
				add(obj, fmt.Errorf("VIRTUAL_CHARACTERISTIC: %w", err))
			}
			for _, r := range vc.characteristic {
				if _, ok := m.Characteristics[r]; !ok {
					add(obj, because(ErrNotFound, "VIRTUAL_CHARACTERISTIC input %q not found", r))
				}
			}
			conv(obj, c.conversion)
			continue
		}
		layout(obj, c.Deposit)
		conv(obj, c.conversion)
		for _, dc := range c.dependentCharacteristic {
			if _, err := CompileFormula(dc.formula, m.ModPar.SystemConstants); err != nil {
				add(obj, fmt.Errorf("DEPENDENT_CHARACTERISTIC: %w", err))
			}
			for _, r := range dc.characteristic {
				if _, ok := m.Characteristics[r]; !ok {
					add(obj, because(ErrNotFound, "DEPENDENT_CHARACTERISTIC input %q not found", r))
				}
			}
		}
		for d := 0; d < dimsOf(c.Type) && d < len(c.axisDescr); d++ {
			ad := &c.axisDescr[d]
			number := strconv.Itoa(d + 1)
			axis := func(err error) error { return axisError(n, number, err) }
			conv(axis, ad.conversion)
			switch ad.attribute {
			case comAxis:
				if _, ok := m.AxisPts[ad.axisPtsRef.axisPoints]; !ok {
					add(axis, because(ErrNotFound, "AXIS_PTS %q not found", ad.axisPtsRef.axisPoints))
				}
			case curveAxis:
				if _, ok := m.Characteristics[ad.curveAxisRef.curveAxis]; !ok {
					add(axis, because(ErrNotFound, "CURVE_AXIS %q not found", ad.curveAxisRef.curveAxis))
				}
			case resAxis:
				if _, ok := m.AxisPts[ad.axisPtsRef.axisPoints]; !ok {
					add(axis, because(ErrNotFound, "RES_AXIS %q not found", ad.axisPtsRef.axisPoints))
				}
			}
		}
		if dimsOf(c.Type) > len(c.axisDescr) {
			add(obj, fmt.Errorf("%d AXIS_DESCR for type %s", len(c.axisDescr), c.Type))
		}
	}
	names = names[:0]
	for n := range m.AxisPts {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		ap := m.AxisPts[n]
		obj := func(err error) error { return objectError("AXIS_PTS", n, err) }
		layout(obj, ap.depositIdent)
		conv(obj, ap.conversion)
	}
	errs = append(errs, m.instanceErrors...)
	return append(errs, m.variantErrors...)
}
