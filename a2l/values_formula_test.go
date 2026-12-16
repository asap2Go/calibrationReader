package a2l

import (
	"math"
	"strings"
	"testing"
)

// The operators and functions of a formula, with the meaning the
// standard gives them from version 1.6 on (that of C): the caret is the
// exclusive or, log the natural logarithm. X1 is 6, X2 is 4 and A is
// the list 3, 1, 2, of which the element 2 is the one that is asked
// for.
func TestFormulaValues(t *testing.T) {
	env := &FormulaEnv{
		Vars:  map[string][]float64{"X1": {6}, "X2": {4}, "A": {3, 1, 2}, "Empty": {}},
		Index: 2,
		SystemConstants: map[string]SystemConstant{
			"Gain": {Value: "2.5"}, `"Quoted"`: {Value: `"4"`}, "Twice": {Value: "sysc(Gain) * 2"}, "Loop": {Value: "sysc(Loop) + 1"},
		},
	}
	for formula, want := range map[string]float64{
		// arithmetic, with the usual precedence, from the left
		"X1 + X2 * 2": 14, "(X1 + X2) * 2": 20, "X1 - X2 - 1": 1, "X1 / X2": 1.5, "X1 / X2 / 2": 0.75, "X1 % X2": 2, "-X1 + +X2": -2, "- -X1": 6, "2 * 3 % 4": 2,
		// bits
		"X1 & X2": 4, "X1 | X2": 6, "X1 ^ X2": 2, "~X1": -7, "X1 << 2": 24, "X1 >> 1": 3, "1 | 2 & 3": 3, "1 ^ 3 & 2": 3, "1 | 1 ^ 1": 1, "1 + 2 << 1": 6,
		// comparisons and logic give 1 or 0
		"X1 < X2": 0, "X1 > X2": 1, "X1 <= 6": 1, "X1 >= 7": 0, "X1 == 6": 1, "X1 != 6": 0, "1 < 2 == 1": 1, "1 << 2 < 5": 1,
		"X1 > 5 && X2 > 5": 0, "X1 > 5 || X2 > 5": 1, "1 || 0 && 0": 1, "!X1": 0, "!0": 1, "2 & 2 == 2": 0,
		// numbers
		"0x1F": 31, "0X10": 16, "1e3": 1000, "1.5E-1": 0.15, "2e+2": 200, ".5": 0.5, "007": 7,
		// functions, in upper or lower case
		"sqrt(16)": 4, "abs(-3)": 3, "pow(2, 10)": 1024, "exp(0)": 1, "log(1)": 0, "log10(1000)": 3, "sin(0)": 0, "cos(0)": 1, "tan(0)": 0, "asin(1)": math.Pi / 2,
		"acos(1)": 0, "atan(1)": math.Pi / 4, "sinh(0)": 0, "cosh(0)": 1, "tanh(0)": 0, "hex(X1)": 6, "phy(X1)": 6, "SQRT(X2)": 2, "exp(log(X1))": 6,
		// lists: one element of them, or the least and the largest
		"A": 2, "A * X1": 12, "min(A)": 1, "max(A)": 3, "max(X1)": 6, "X1 + max(A) - min(A)": 8,
		// constants of the system: a number, a number in quotes, a formula with another constant
		"sysc(Gain) * X1": 15, "sysc(Quoted)": 4, "sysc( Twice ) + 1": 6,
		// the formula as the file has it, in quotes
		`"X1 + 1"`: 7, "  X1  ": 6,
	} {
		got, err := EvalFormula(formula, env)
		if err != nil || math.Abs(got-want) > 1e-12 {
			t.Errorf("%s = %v, %v; want %v", formula, got, err, want)
		}
	}
	// X and X1 name the same value
	for formula, vars := range map[string]map[string][]float64{"X1 * 2": {"X": {5}}, "X * 2": {"X1": {5}}} {
		if got, err := EvalFormula(formula, &FormulaEnv{Vars: vars}); err != nil || got != 10 {
			t.Errorf("%s with %v: %v, %v", formula, vars, got, err)
		}
	}
	// an element beyond the list is the first one; a list without values is no number
	if got, err := EvalFormula("A", &FormulaEnv{Vars: env.Vars, Index: 7}); err != nil || got != 3 {
		t.Errorf("the element 7 of three: %v, %v", got, err)
	}
	if got, err := EvalFormula("Empty", env); err != nil || !math.IsNaN(got) {
		t.Errorf("an element of an empty list: %v, %v", got, err)
	}
	// a formula that is compiled once
	f, err := CompileFormula(`"X1 * 2 + X"`, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := f.EvalX(3); err != nil || got != 9 || f.String() != "X1 * 2 + X" {
		t.Errorf("%s for 3: %v, %v", f, got, err)
	}
	if got, err := f.Eval(nil); err == nil {
		t.Errorf("%s without a value: %v", f, got)
	}
	if got, err := EvalFormula("1 + 1", nil); err != nil || got != 2 {
		t.Errorf("1 + 1 without values: %v, %v", got, err)
	}
}

// Formulas that are not understood are refused when they are compiled,
// names that have no value when they are evaluated; the error says
// what and where.
func TestFormulaErrors(t *testing.T) {
	env := &FormulaEnv{Vars: map[string][]float64{"X1": {6}, "A": {3, 1, 2}}, SystemConstants: map[string]SystemConstant{"Loop": {Value: "sysc(Loop) + 1"}, "Bad": {Value: "1 +"}}}
	for formula, want := range map[string]string{
		"":                            `unexpected "" at position 0`,
		"X1 +":                        `unexpected "" at position 4`,
		"X1 X1":                       `unexpected "X1" at position 3`,
		"(X1":                         `expected ")" at position 3`,
		"X1 )":                        `unexpected ")" at position 3`,
		"2e":                          `unexpected "e" at position 1`,
		"1 * * 2":                     `unexpected "*" at position 4`,
		"1 < < 2":                     `unexpected "<" at position 4`,
		"1 << << 2":                   `unexpected "<<" at position 5`,
		"1 + * 2":                     `unexpected "*" at position 4`,
		"- * 2":                       `unexpected "*" at position 2`,
		"foo(1)":                      "unsupported function foo()",
		"pow(1)":                      "pow() expects 2 arguments",
		"sqrt(1, 2)":                  "sqrt() expects 1 argument",
		"sqrt(1":                      `expected ")"`,
		"sqrt(1 +)":                   `unexpected ")"`,
		"min(1)":                      "min() expects a reference",
		"max(A":                       `expected ")"`,
		"interp(1, 2)":                "interp() expects a reference",
		"interp(A)":                   "interp() expects 1 to 5 axis positions",
		"interp(A, 1, 2, 3, 4, 5, 6)": "interp() expects 1 to 5 axis positions",
		"interp(A, 1 +)":              `unexpected ")"`,
		"interp(A, 1":                 `expected ")"`,
		"sysc(Unknown)":               `unknown system constant "Unknown"`,
		"sysc(Loop":                   "unterminated sysc()",
		"sysc(Loop)":                  "system constant recursion too deep",
		"sysc(Bad)":                   `formula "1 +": unexpected ""`,
		"Y + 1":                       `unknown reference "Y"`,
		"min(Y)":                      `unknown reference "Y"`,
		"sqrt(Y)":                     `unknown reference "Y"`,
		"-Y":                          `unknown reference "Y"`,
		"1 + Y":                       `unknown reference "Y"`,
		"interp(A, 1, 2)":             "interp() is not evaluated",
	} {
		got, err := EvalFormula(formula, env)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, %v; want an error with %q", formula, got, err, want)
		}
	}
	// with the one value of a conversion there is no other name
	f, err := CompileFormula("X1 + X2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := f.EvalX(1); err == nil || !strings.Contains(err.Error(), `unknown reference "X2"`) {
		t.Errorf("X1 + X2 for one value: %v, %v", got, err)
	}
}
