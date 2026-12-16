package a2l

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Variant coding (ASAM MCD-2 MC: VARIANT_CODING, VAR_CHARACTERISTIC,
// VAR_ADDRESS, VAR_CRITERION, VAR_FORBIDDEN_COMB, VAR_NAMING, VAR_SEPARATOR):
// a variant coded CHARACTERISTIC or AXIS_PTS exists several times in the ECU
// software, once per valid combination of its criteria. The variants are
// added as objects named <name><separator><index> (VAR_NAMING NUMERIC,
// index from 0 in the order of VAR_ADDRESS); the object without extension
// keeps its own address. Curves and maps whose common axis is variant coded
// with the same criteria use the axis variant with the same index.

// Variant describes one variant of a variant coded object.
type Variant struct {
	Name     string            // object name with variant extension
	Index    int               // position in VAR_ADDRESS
	Address  uint32            // start address of this variant
	Criteria map[string]string // criterion name -> criterion value
}

type variantSet struct {
	criteria []string
	variants []Variant
}

// Variants returns the variants of a variant coded object (nil if it is not
// variant coded).
func (m *Module) Variants(name string) []Variant {
	if vs, ok := m.variants[name]; ok {
		return vs.variants
	}
	return nil
}

// VariantName returns the name of the variant of a variant coded object for
// the given criterion values, e.g. {"Car": "Kombi", "Gear": "Manual"}.
func (m *Module) VariantName(name string, selection map[string]string) (string, error) {
	vs, ok := m.variants[name]
	if !ok {
		return "", fmt.Errorf("%s is not variant coded", name)
	}
next:
	for _, v := range vs.variants {
		for _, c := range vs.criteria {
			if selection[c] != v.Criteria[c] {
				continue next
			}
		}
		return v.Name, nil
	}
	return "", fmt.Errorf("%s: no variant for %v (criteria %v)", name, selection, vs.criteria)
}

// VariantErrors returns the problems found in the variant coding.
func (m *Module) VariantErrors() []error {
	return m.variantErrors
}

func (m *Module) expandVariants() {
	m.variants = nil
	m.variantErrors = nil
	vc := &m.variantCoding
	if len(vc.varCharacteristic) == 0 {
		return
	}
	sep := "."
	if vc.varSeparator.separatorSet {
		sep = unquote(vc.varSeparator.separator)
	}
	values := map[string][]string{}
	for _, c := range vc.varCriterion {
		values[c.name] = c.value
	}
	m.variants = map[string]*variantSet{}
	// the findings are about the VAR_CHARACTERISTIC entries of the
	// variant coding
	fail := func(name string, err error) {
		m.variantErrors = append(m.variantErrors, objectError("VAR_CHARACTERISTIC", name, err))
	}
	for i := range vc.varCharacteristic {
		v := &vc.varCharacteristic[i]
		combos, err := m.validCombinations(v.identCriterionName, values)
		if err != nil {
			fail(v.name, err)
			continue
		}
		var addrs []string
		for _, va := range v.varAddress {
			addrs = append(addrs, va.address...)
		}
		if len(addrs) != len(combos) {
			fail(v.name, fmt.Errorf("%d addresses for %d valid criterion combinations", len(addrs), len(combos)))
			if len(combos) > len(addrs) {
				combos = combos[:len(addrs)]
			}
		}
		vs := &variantSet{criteria: v.identCriterionName}
		for k, combo := range combos {
			a, err := parseAddress(addrs[k])
			if err != nil {
				fail(v.name, fmt.Errorf("address %q: %w", addrs[k], err))
				continue
			}
			crit := map[string]string{}
			for j, c := range v.identCriterionName {
				crit[c] = combo[j]
			}
			vs.variants = append(vs.variants, Variant{Name: v.name + sep + strconv.Itoa(k), Index: k, Address: a, Criteria: crit})
		}
		m.variants[v.name] = vs
	}
	// create the variant objects, by name: the order decides the order of
	// the errors and which of two objects gets a name both want
	names := make([]string, 0, len(m.variants))
	for name := range m.variants {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		vs := m.variants[name]
		for _, v := range vs.variants {
			addr := "0x" + strconv.FormatUint(uint64(v.Address), 16)
			if c, ok := m.Characteristics[name]; ok {
				if _, taken := m.Characteristics[v.Name]; taken {
					fail(name, fmt.Errorf("variant name %s already used", v.Name))
					continue
				}
				c.Name, c.Address, c.AddressUint32 = v.Name, addr, v.Address
				c.axisDescr = append([]axisDescr(nil), c.axisDescr...)
				for d := range c.axisDescr {
					ref := c.axisDescr[d].axisPtsRef.axisPoints
					if ax, ok := m.variants[ref]; ok && sameStrings(ax.criteria, vs.criteria) && v.Index < len(ax.variants) {
						c.axisDescr[d].axisPtsRef.axisPoints = ax.variants[v.Index].Name
					}
				}
				m.Characteristics[v.Name] = c
			} else if ap, ok := m.AxisPts[name]; ok {
				if _, taken := m.AxisPts[v.Name]; taken {
					fail(name, fmt.Errorf("variant name %s already used", v.Name))
					continue
				}
				ap.name, ap.address = v.Name, addr
				m.AxisPts[v.Name] = ap
			} else {
				fail(name, because(ErrNotFound, "no CHARACTERISTIC or AXIS_PTS of this name"))
				break
			}
		}
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// validCombinations lists the criterion value combinations in VAR_ADDRESS
// order (last criterion changes fastest) without the forbidden ones. A
// VAR_FORBIDDEN_COMB applies if all of its criteria belong to the object.
func (m *Module) validCombinations(criteria []string, values map[string][]string) ([][]string, error) {
	for _, c := range criteria {
		if len(values[c]) == 0 {
			return nil, fmt.Errorf("criterion %q not defined", c)
		}
	}
	idx := make([]int, len(criteria))
	var out [][]string
	for {
		combo := make([]string, len(criteria))
		for i, c := range criteria {
			combo[i] = values[c][idx[i]]
		}
		if !m.forbidden(criteria, combo) {
			out = append(out, combo)
		}
		i := len(idx) - 1
		for ; i >= 0; i-- {
			if idx[i]++; idx[i] < len(values[criteria[i]]) {
				break
			}
			idx[i] = 0
		}
		if i < 0 {
			return out, nil
		}
	}
}

func (m *Module) forbidden(criteria, combo []string) bool {
	pos := map[string]int{}
	for i, c := range criteria {
		pos[c] = i
	}
	for _, f := range m.variantCoding.varForbiddenComb {
		if len(f.criterionName) == 0 {
			continue
		}
		match := true
		for j, c := range f.criterionName {
			i, ok := pos[c]
			if !ok || j >= len(f.criterionValue) || combo[i] != f.criterionValue[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// resolveThis replaces a "THIS." reference inside a structure by the
// structure instance's name.
func resolveThis(ref, parent string) string {
	if parent != "" && strings.HasPrefix(ref, "THIS.") {
		return parent + ref[len("THIS"):]
	}
	return ref
}
