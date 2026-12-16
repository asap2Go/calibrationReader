package a2l

import (
	"math"
	"strings"
	"testing"
)

// conversions are conversion methods of every kind.
const conversions = `
/begin COMPU_METHOD Same "" IDENTICAL "%5.1" "u" /end COMPU_METHOD
/begin COMPU_METHOD Line "" LINEAR "%5.1" "u" COEFFS_LINEAR 2 10 /end COMPU_METHOD
/begin COMPU_METHOD Flat "" LINEAR "%5.1" "u" COEFFS_LINEAR 0 10 /end COMPU_METHOD
/begin COMPU_METHOD Half "" RAT_FUNC "%5.1" "u" COEFFS 0 2 0 0 0 1 /end COMPU_METHOD
/begin COMPU_METHOD Square "" RAT_FUNC "%5.1" "u" COEFFS 1 0 0 0 0 1 /end COMPU_METHOD
/begin COMPU_METHOD Shifted "" RAT_FUNC "%5.1" "u" COEFFS 1 -5 4 0 0 1 /end COMPU_METHOD
/begin COMPU_METHOD Constant "" RAT_FUNC "%5.1" "u" COEFFS 0 0 5 0 0 1 /end COMPU_METHOD
/begin COMPU_METHOD Ratio "" RAT_FUNC "%5.1" "u" COEFFS 0 1 0 0 1 -2 /end COMPU_METHOD
/begin COMPU_METHOD Formula "" FORM "%5.1" "u" /begin FORMULA "X1 * 2 + 1" FORMULA_INV "(X1 - 1) / 2" /end FORMULA /end COMPU_METHOD
/begin COMPU_METHOD OneWay "" FORM "%5.1" "u" /begin FORMULA "X1 * 2 + 1" /end FORMULA /end COMPU_METHOD
/begin COMPU_METHOD BadWay "" FORM "%5.1" "u" /begin FORMULA "X1 * 2 + 1" FORMULA_INV "(X1 - 1" /end FORMULA /end COMPU_METHOD
/begin COMPU_METHOD NoFormula "" FORM "%5.1" "u" /end COMPU_METHOD
/begin COMPU_METHOD BadFormula "" FORM "%5.1" "u" /begin FORMULA "X1 *" /end FORMULA /end COMPU_METHOD
/begin COMPU_TAB T_Between "" TAB_INTP 3 10 100 20 300 40 400 /end COMPU_TAB
/begin COMPU_TAB T_Steps "" TAB_NOINTP 3 10 100 20 300 40 400 /end COMPU_TAB
/begin COMPU_TAB T_Number "" TAB_INTP 2 10 100 20 300 DEFAULT_VALUE_NUMERIC -1 /end COMPU_TAB
/begin COMPU_TAB T_Text "" TAB_NOINTP 2 10 100 20 300 DEFAULT_VALUE "none" /end COMPU_TAB
/begin COMPU_METHOD Between "" TAB_INTP "%5.1" "u" COMPU_TAB_REF T_Between /end COMPU_METHOD
/begin COMPU_METHOD Steps "" TAB_NOINTP "%5.1" "u" COMPU_TAB_REF T_Steps /end COMPU_METHOD
/begin COMPU_METHOD Number "" TAB_INTP "%5.1" "u" COMPU_TAB_REF T_Number /end COMPU_METHOD
/begin COMPU_METHOD Text "" TAB_NOINTP "%5.1" "u" COMPU_TAB_REF T_Text /end COMPU_METHOD
/begin COMPU_METHOD NoTable "" TAB_INTP "%5.1" "u" COMPU_TAB_REF T_Gone /end COMPU_METHOD
/begin COMPU_VTAB V_Names "" TAB_VERB 2 1 "one" 2 " two " DEFAULT_VALUE "other" /end COMPU_VTAB
/begin COMPU_VTAB_RANGE V_Ranges "" 2 0 5 "low" 5 9.5 "high" DEFAULT_VALUE "out" /end COMPU_VTAB_RANGE
/begin COMPU_METHOD Names "" TAB_VERB "%5.1" "" COMPU_TAB_REF V_Names /end COMPU_METHOD
/begin COMPU_METHOD Ranges "" TAB_VERB "%5.1" "" COMPU_TAB_REF V_Ranges /end COMPU_METHOD
/begin COMPU_METHOD Status "" LINEAR "%5.1" "u" COEFFS_LINEAR 2 0 STATUS_STRING_REF V_Ranges /end COMPU_METHOD
`

// From the number of the ECU to the physical value: every kind of
// conversion, at the values that tell them apart.
func TestConvertToPhys(t *testing.T) {
	m := parseSnippet(t, conversions)
	for _, c := range []struct {
		method string
		raw    float64
		phys   float64
		text   string // "-" for a number
	}{
		{"NO_COMPU_METHOD", 7, 7, "-"}, {"", 7, 7, "-"}, {"Same", 7, 7, "-"}, {"Line", 7, 24, "-"}, {"Flat", 7, 10, "-"},
		// the coefficients say how the number of the ECU comes from the physical value: here it is twice that
		{"Half", 10, 5, "-"},
		// of the two values whose square is 9 the one nearer to 0, of the two roots of x*x - 5x + 4 = 0 the smaller
		{"Square", 9, 3, "-"}, {"Shifted", 0, 1, "-"},
		{"Formula", 3, 7, "-"}, {"OneWay", 3, 7, "-"},
		// a table with values in between: at an entry, between two, and beyond the ends the nearest end
		{"Between", 10, 100, "-"}, {"Between", 15, 200, "-"}, {"Between", 30, 350, "-"}, {"Between", 5, 100, "-"}, {"Between", 50, 400, "-"},
		// a table without values in between: the entry at or below
		{"Steps", 20, 300, "-"}, {"Steps", 15, 100, "-"}, {"Steps", 39, 300, "-"}, {"Steps", 5, 100, "-"}, {"Steps", 50, 400, "-"},
		// beyond the ends of a table that names a value or a text for it
		{"Number", 15, 200, "-"}, {"Number", 5, -1, "-"}, {"Number", 25, -1, "-"}, {"Text", 15, 100, "-"}, {"Text", 5, 5, "none"}, {"Text", 25, 25, "none"},
		// texts for numbers and for ranges: a whole number at the upper end of a range belongs to it, another number does not
		{"Names", 1, 1, "one"}, {"Names", 2, 2, " two "}, {"Names", 3, 3, "other"},
		{"Ranges", 0, 0, "low"}, {"Ranges", 5, 5, "low"}, {"Ranges", 5.5, 5.5, "high"}, {"Ranges", 9, 9, "high"}, {"Ranges", 9.5, 9.5, "out"}, {"Ranges", -1, -1, "out"},
		// texts for the numbers that are no values, beside a conversion for those that are
		{"Status", 3, 3, "low"}, {"Status", 20, 40, "-"},
	} {
		phys, text, isText, err := m.ConvertToPhys(c.method, c.raw)
		if !isText {
			text = "-"
		}
		if err != nil || math.Abs(phys-c.phys) > 1e-12 || text != c.text {
			t.Errorf("%s of %v: %v %q, %v; want %v %q", c.method, c.raw, phys, text, err, c.phys, c.text)
		}
	}
	for _, c := range []struct {
		method string
		raw    float64
		want   string
	}{
		{"Gone", 1, `compu method "Gone" not found`},
		{"Square", -1, "RAT_FUNC has no real inverse for value -1"},
		{"Constant", 4, "RAT_FUNC not invertible for value 4"},
		{"NoFormula", 1, `compu method "NoFormula": FORMULA missing`},
		{"BadFormula", 1, `unexpected ""`},
		{"NoTable", 1, "T_Gone"},
	} {
		if phys, _, _, err := m.ConvertToPhys(c.method, c.raw); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s of %v: %v, %v; want an error with %q", c.method, c.raw, phys, err, c.want)
		}
	}
}

// From the physical value back to the number of the ECU.
func TestConvertToRaw(t *testing.T) {
	m := parseSnippet(t, conversions)
	for _, c := range []struct {
		method    string
		phys, raw float64
	}{
		{"NO_COMPU_METHOD", 7, 7}, {"", 7, 7}, {"Same", 7, 7}, {"Line", 24, 7}, {"Half", 5, 10}, {"Square", -3, 9}, {"Shifted", 1, 0}, {"Ratio", 3, 3}, {"Formula", 7, 3},
		// a table: an entry, between two entries of a table with values in between, the first of two that fit
		{"Between", 300, 20}, {"Between", 200, 15}, {"Between", 350, 30}, {"Steps", 400, 40},
		// a value with texts is taken as the number
		{"Names", 2, 2},
	} {
		if raw, err := m.ConvertToRaw(c.method, c.phys); err != nil || math.Abs(raw-c.raw) > 1e-12 {
			t.Errorf("%s back from %v: %v, %v; want %v", c.method, c.phys, raw, err, c.raw)
		}
	}
	for _, c := range []struct {
		method string
		phys   float64
		want   string
	}{
		{"Gone", 1, `compu method "Gone" not found`},
		{"Flat", 10, `compu method "Flat": LINEAR with factor 0 cannot be inverted`},
		{"Ratio", 2, `compu method "Ratio": RAT_FUNC undefined for 2`},
		{"OneWay", 7, `compu method "OneWay": FORMULA_INV missing, values cannot be written`},
		{"BadWay", 7, `compu method "BadWay": FORMULA_INV: `},
		{"NoFormula", 7, "FORMULA missing"},
		{"Steps", 200, `compu tab "T_Steps" has no entry for 200`},
		{"Between", 500, `compu tab "T_Between" has no entry for 500`},
		{"NoTable", 1, "T_Gone"},
	} {
		if raw, err := m.ConvertToRaw(c.method, c.phys); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s back from %v: %v, %v; want an error with %q", c.method, c.phys, raw, err, c.want)
		}
	}
	// a text back to its number: of a table of names, of ranges (their lower end), and of the texts beside a conversion
	for _, c := range []struct {
		method, text string
		raw          float64
	}{{"Names", "one", 1}, {"Names", "two", 2}, {"Names", " two ", 2}, {"Ranges", "high", 5}, {"Status", "low", 0}} {
		if raw, err := m.TextToRaw(c.method, c.text); err != nil || raw != c.raw {
			t.Errorf("%s back from %q: %v, %v; want %v", c.method, c.text, raw, err, c.raw)
		}
	}
	for method, text := range map[string]string{"Names": "three", "Ranges": "middle", "Line": "one", "Gone": "one"} {
		if raw, err := m.TextToRaw(method, text); err == nil {
			t.Errorf("%s back from %q: %v", method, text, raw)
		}
	}
}
