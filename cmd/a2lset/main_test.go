package main

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"reflect"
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
// printed and its error.
func command(t *testing.T, args ...string) (string, error) {
	t.Helper()
	oldArgs, oldFlags, oldOut, oldErr := os.Args, flag.CommandLine, os.Stdout, os.Stderr
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		os.Args, flag.CommandLine, os.Stdout, os.Stderr = oldArgs, oldFlags, oldOut, oldErr
		out.Close()
		null.Close()
	}()
	os.Args = append([]string{"a2lset"}, args...)
	flag.CommandLine = flag.NewFlagSet("a2lset", flag.ContinueOnError)
	flag.CommandLine.SetOutput(io.Discard)
	os.Stdout, os.Stderr = out, null
	failed := run()
	printed, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(printed), failed
}

// valuesOf reads objects from a data file with the description of the
// demo.
func valuesOf(t *testing.T, description, data string, names ...string) map[string]a2l.CalibrationValues {
	t.Helper()
	cd, err := cr.ReadCalibration(description, data)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]a2l.CalibrationValues{}
	for _, name := range names {
		v, err := cd.ReadValues(name)
		if err != nil {
			t.Fatal(err)
		}
		out[name] = v
	}
	return out
}

// lines checks that what was printed has the lines, in their order.
func lines(t *testing.T, printed string, want ...string) {
	t.Helper()
	rest := printed
	for _, line := range want {
		i := strings.Index(rest, line+"\n")
		if i < 0 {
			t.Errorf("the line %q is not printed, or not in its place:\n%s", line, printed)
			return
		}
		rest = rest[i+len(line):]
	}
}

// One value is changed: the new file holds it and what is calculated
// from it, the file that was read stays as it was.
func TestSetOneValue(t *testing.T) {
	before, err := os.ReadFile(demoData)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "new.hex")
	printed, err := command(t, "-a2l", demoA2L, "-data", demoData, "-out", out, "-verbose", "-set", "ASAM.C.SCALAR.UBYTE.IDENTICAL=21")
	if err != nil {
		t.Fatal(err)
	}
	// REF_2 is the value + 25, REF_3 is REF_1 (11) + REF_2
	lines(t, printed, "ASAM.C.SCALAR.UBYTE.IDENTICAL: [20] -> [21]", "ASAM.C.DEPENDENT.REF_2.UWORD (dependent): -> [46]", "ASAM.C.DEPENDENT.REF_3.SWORD (dependent): -> [57]",
		out+" written: 6 records differ from "+demoData, "note: checksums the ECU software keeps over its data are not updated")
	got := valuesOf(t, demoA2L, out, "ASAM.C.SCALAR.UBYTE.IDENTICAL", "ASAM.C.DEPENDENT.REF_2.UWORD", "ASAM.C.DEPENDENT.REF_3.SWORD", "ASAM.C.DEPENDENT.REF_1.SWORD")
	for name, want := range map[string]float64{"ASAM.C.SCALAR.UBYTE.IDENTICAL": 21, "ASAM.C.DEPENDENT.REF_2.UWORD": 46, "ASAM.C.DEPENDENT.REF_3.SWORD": 57, "ASAM.C.DEPENDENT.REF_1.SWORD": 11} {
		if !reflect.DeepEqual(got[name].Phys, []float64{want}) {
			t.Errorf("%s in the new file: %v, want %v", name, got[name].Phys, want)
		}
	}
	if after, err := os.ReadFile(demoData); err != nil || !bytes.Equal(before, after) {
		t.Errorf("the file that was read has changed (%v)", err)
	}

	// without what is calculated from it, and as the number of the ECU
	printed, err = command(t, "-a2l", demoA2L, "-data", demoData, "-out", out, "-raw", "-no-dependents", "-set", "ASAM.C.SCALAR.UBYTE.IDENTICAL = 22")
	if err != nil || strings.Contains(printed, "dependent") {
		t.Fatalf("%v\n%s", err, printed)
	}
	lines(t, printed, "ASAM.C.SCALAR.UBYTE.IDENTICAL: [20] -> [22]", out+" written: 1 records differ from "+demoData)
	got = valuesOf(t, demoA2L, out, "ASAM.C.SCALAR.UBYTE.IDENTICAL", "ASAM.C.DEPENDENT.REF_2.UWORD")
	if got["ASAM.C.SCALAR.UBYTE.IDENTICAL"].Raw[0] != 22 || got["ASAM.C.DEPENDENT.REF_2.UWORD"].Phys[0] != 45 {
		t.Errorf("without dependents: %v and %v", got["ASAM.C.SCALAR.UBYTE.IDENTICAL"].Raw, got["ASAM.C.DEPENDENT.REF_2.UWORD"].Phys)
	}
}

// The forms of a change: one element, a whole object, an axis and one
// of its points, a text, the text of a conversion.
func TestSetForms(t *testing.T) {
	out := filepath.Join(t.TempDir(), "new.hex")
	printed, err := command(t, "-a2l", demoA2L, "-data", demoData, "-out", out,
		"-set", "ASAM.C.ARRAY.SWORD.MATRIX_DIM_3_4.ROW_DIR[1,2]=50",
		"-set", "ASAM.C.ARRAY.SWORD.MATRIX_DIM_6.ROW_DIR=6,5,4,3,2,1",
		"-set", "ASAM.C.CURVE.STD_AXIS@X[0]=-6",
		"-set", "ASAM.C.CURVE.STD_AXIS.MONOTONY_STRICT_INCREASE@x=11,12,13,14,15,16,17,18",
		"-set", `ASAM.C.ASCII.UBYTE.NUMBER_42="new text"`,
		"-set", `ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE="green"`,
		"-set", `ASAM.C.SCALAR.SWORD.TAB_VERB_DEFAULT_VALUE[0]="Sinus"`)
	if err != nil {
		t.Fatal(err)
	}
	lines(t, printed,
		"ASAM.C.ARRAY.SWORD.MATRIX_DIM_3_4.ROW_DIR: [1 2 3 4 5 6 7 8 9 10 11 12] -> [1 2 3 4 5 6 7 50 9 10 11 12]",
		"ASAM.C.ARRAY.SWORD.MATRIX_DIM_6.ROW_DIR: [100 200 300 400 300 250] -> [6 5 4 3 2 1]",
		"ASAM.C.CURVE.STD_AXIS: [-5 -1 2 4 5 8 14 22] -> [-6 -1 2 4 5 8 14 22]",
		"ASAM.C.CURVE.STD_AXIS.MONOTONY_STRICT_INCREASE: [1 2 3 4 5 6 7 8] -> [11 12 13 14 15 16 17 18]",
		`ASAM.C.ASCII.UBYTE.NUMBER_42: "ASAM Test" -> "new text"`,
		`ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE: ["red"] -> ["green"]`,
		// the two objects with texts are at one address in the demo: green (5) is no text of the second
		`ASAM.C.SCALAR.SWORD.TAB_VERB_DEFAULT_VALUE: ["unknown signal type"] -> ["Sinus"]`,
		"ASAM.C.DEPENDENT.ARRAY_1 (dependent): -> [1 2 3 4 5 6 7 50 9 10 11 12]",
		"ASAM.C.DEPENDENT.ARRAY_2 (dependent): -> [2 4 6 8 10 12 14 100 18 20 22 24]")
	got := valuesOf(t, demoA2L, out, "ASAM.C.DEPENDENT.ARRAY_1", "ASAM.C.DEPENDENT.ARRAY_2", "ASAM.C.CURVE.STD_AXIS", "ASAM.C.ASCII.UBYTE.NUMBER_42", "ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE",
		"ASAM.C.SCALAR.SWORD.TAB_VERB_DEFAULT_VALUE")
	// [1,2] of three columns is the element 1 + 2*3; ARRAY_1 is the array that was changed, ARRAY_2 twice that
	if a, b := got["ASAM.C.DEPENDENT.ARRAY_1"].Phys, got["ASAM.C.DEPENDENT.ARRAY_2"].Phys; a[7] != 50 || a[6] != 7 || b[7] != 100 || b[6] != 14 {
		t.Errorf("the arrays in the new file: %v and %v", a, b)
	}
	if v := got["ASAM.C.CURVE.STD_AXIS"]; v.Axes[0].Phys[0] != -6 || v.Axes[0].Phys[1] != -1 || v.Phys[0] != -3 {
		t.Errorf("the curve in the new file: axis %v, values %v", v.Axes[0].Phys, v.Phys)
	}
	if v := got["ASAM.C.ASCII.UBYTE.NUMBER_42"]; v.String != "new text" {
		t.Errorf("the text in the new file: %q", v.String)
	}
	// Sinus is 3 in its table, which the other object at that address shows as orange
	if v, w := got["ASAM.C.SCALAR.SWORD.TAB_VERB_DEFAULT_VALUE"], got["ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE"]; v.Raw[0] != 3 || v.Text[0] != "Sinus" || w.Text[0] != "orange" {
		t.Errorf("the texts of the conversions in the new file: %v %q and %q", v.Raw, v.Text, w.Text)
	}
}

// locked is a description with an object that may not be written, one
// that may, and one with brackets in its name; with two bytes of data.
const locked = `ASAP2_VERSION 1 71
/begin PROJECT p ""
/begin MODULE m ""
/begin RECORD_LAYOUT RL FNC_VALUES 1 UBYTE ROW_DIR DIRECT /end RECORD_LAYOUT
/begin CHARACTERISTIC Locked "" VALUE 0x1000 RL 0 NO_COMPU_METHOD 0 100 READ_ONLY /end CHARACTERISTIC
/begin CHARACTERISTIC Open "" VALUE 0x1001 RL 0 NO_COMPU_METHOD 0 100 /end CHARACTERISTIC
/begin CHARACTERISTIC Open[1] "" VALUE 0x1002 RL 0 NO_COMPU_METHOD 0 100 /end CHARACTERISTIC
/end MODULE
/end PROJECT
`

// Limits, write protection and the order of an axis are kept unless
// the call says otherwise.
func TestSetChecks(t *testing.T) {
	dir := t.TempDir()
	description, data, out := filepath.Join(dir, "locked.a2l"), filepath.Join(dir, "locked.hex"), filepath.Join(dir, "new.hex")
	if err := os.WriteFile(description, []byte(locked), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(data, []byte(":031000000A0B0CCC\n:00000001FF\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		args    []string
		refused string // part of the error, "" if the change is written
		printed string
	}{
		{"an object that may not be written", []string{"-set", "Locked=1"}, "READ_ONLY", ""},
		{"an object that may not be written, and is", []string{"-ignore-read-only", "-set", "Locked=1"}, "", "Locked: [10] -> [1]"},
		{"a value above the limit", []string{"-set", "Open=101"}, "outside the limits [0, 100]", ""},
		{"a value above the limit, and written", []string{"-ignore-limits", "-set", "Open=101"}, "", "Open: [11] -> [101]"},
		{"a name with brackets", []string{"-set", "Open[1]=7"}, "", "Open[1]: [12] -> [7]"},
		{"an element of a name with brackets", []string{"-set", "Open[1][0]=8"}, "", "Open[1]: [12] -> [8]"},
	} {
		printed, err := command(t, append([]string{"-a2l", description, "-data", data, "-out", out}, c.args...)...)
		switch {
		case c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)):
			t.Errorf("%s: %v, want an error with %q", c.name, err, c.refused)
		case c.refused == "" && (err != nil || !strings.Contains(printed, c.printed+"\n")):
			t.Errorf("%s: %v\n%s", c.name, err, printed)
		}
	}
	// an axis that goes up and then down
	args := []string{"-a2l", demoA2L, "-data", demoData, "-out", out, "-set", "ASAM.C.CURVE.STD_AXIS@X=1,2,3,2,5,6,7,8"}
	if _, err := command(t, args...); err == nil || !strings.Contains(err.Error(), "not monotonic at point 3 (2 after 3)") {
		t.Errorf("an axis that turns: %v", err)
	}
	if printed, err := command(t, append(args, "-ignore-monotony")...); err != nil || !strings.Contains(printed, "-> [1 2 3 2 5 6 7 8]\n") {
		t.Errorf("an axis that turns, and is written: %v\n%s", err, printed)
	}
	// the two axes of the demo that declare a monotony take points of that kind only
	for object, points := range map[string]struct{ refused, accepted, rule string }{
		"ASAM.C.CURVE.STD_AXIS.MONOTONY_STRICT_INCREASE": {"1,2,2,4,5,6,7,8", "2,3,4,5,6,7,8,9", "not strictly increasing (MONOTONY STRICT_INCREASE) at point 2 (2 after 2)"},
		"ASAM.C.CURVE.STD_AXIS.MONOTONY_STRICT_DECREASE": {"1,2,3,4,5,6,7,8", "9,8,7,6,5,4,3,2", "not strictly decreasing (MONOTONY STRICT_DECREASE) at point 1 (2 after 1)"},
	} {
		args := []string{"-a2l", demoA2L, "-data", demoData, "-out", out, "-set", object + "@X="}
		if _, err := command(t, append(args[:7:7], args[7]+points.refused)...); err == nil || !strings.Contains(err.Error(), points.rule) {
			t.Errorf("%s with the points %s: %v", object, points.refused, err)
		}
		if _, err := command(t, append(args[:7:7], args[7]+points.accepted)...); err != nil {
			t.Errorf("%s with the points %s: %v", object, points.accepted, err)
		}
	}
}

// Calls that cannot work say why, and write no file.
func TestSetRefused(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "new.hex")
	usual := []string{"-a2l", demoA2L, "-data", demoData, "-out", out}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"-a2l", demoA2L, "-data", demoData, "-out", out}, "-a2l, -data, -out and at least one -set are required"},
		{[]string{"-data", demoData, "-out", out, "-set", "A=1"}, "are required"},
		{[]string{"-a2l", demoA2L, "-out", out, "-set", "A=1"}, "are required"},
		{[]string{"-a2l", demoA2L, "-data", demoData, "-set", "A=1"}, "are required"},
		{[]string{"-a2l", filepath.Join(dir, "gone.a2l"), "-data", demoData, "-out", out, "-set", "A=1"}, "gone.a2l"},
		{append(usual[:len(usual):len(usual)], "-set", "NoValue"), `-set "NoValue": expected NAME=VALUE`},
		{append(usual[:len(usual):len(usual)], "-set", "=1"), `expected NAME=VALUE`},
		{append(usual[:len(usual):len(usual)], "-set", "NoSuch=1"), `no CHARACTERISTIC or AXIS_PTS named "NoSuch"`},
		{append(usual[:len(usual):len(usual)], "-set", "NoSuch[2]=1"), `no CHARACTERISTIC or AXIS_PTS named "NoSuch"`},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.DEPENDENT.ARRAY_1[x]=1"), "bad index"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.DEPENDENT.ARRAY_1[-1]=1"), "bad index"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.DEPENDENT.ARRAY_1[3,0]=1"), "index 3 out of range (dimension has 3)"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.DEPENDENT.ARRAY_1[0,0,0]=1"), "3 indices for 2 dimensions"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.DEPENDENT.ARRAY_1[0,0]=1,2"), "one value for one element expected"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.DEPENDENT.ARRAY_1=1,2,3"), "3 values given, object has 12"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.SCALAR.UBYTE.IDENTICAL=twenty"), `bad number "twenty"`},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.SCALAR.UBYTE.IDENTICAL=300"), "300 is outside the limits [0, 256]"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.SCALAR.UBYTE.IDENTICAL@Q=1"), `unknown axis "Q"`},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.SCALAR.UBYTE.IDENTICAL@X=1"), "has no axis 0"},
		{append(usual[:len(usual):len(usual)], "-set", "ASAM.C.CURVE.STD_AXIS@Y=1"), "has no axis 1"},
		{append(usual[:len(usual):len(usual)], "-set", `ASAM.C.SCALAR.UBYTE.IDENTICAL="text"`), "has no verbal conversion"},
		{append(usual[:len(usual):len(usual)], "-set", `ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE="no such colour"`), "no such colour"},
		{append(usual[:len(usual):len(usual)], "-set", `ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE[4]="red"`), "index 4 out of range (dimension has 1)"},
		{[]string{"-a2l", demoA2L, "-data", demoData, "-out", demoData, "-set", "ASAM.C.SCALAR.UBYTE.IDENTICAL=21"}, "refusing to overwrite the original data file"},
	} {
		printed, err := command(t, c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want an error with %q", c.args[len(c.args)-1], err, c.want)
		}
		if strings.Contains(printed, "written") {
			t.Errorf("%q: %s", c.args[len(c.args)-1], printed)
		}
		if _, err := os.Stat(out); err == nil {
			t.Fatalf("%q: a file was written", c.args[len(c.args)-1])
		}
	}
}

// How a change is taken apart, and how values are shown.
func TestEditsAndValues(t *testing.T) {
	known := func(name string) bool { return name == "A" || name == "B[1]" || name == "C@X" }
	for arg, want := range map[string]edit{
		"A=1":          {name: "A", axis: -1, value: "1"},
		" A = 1, 2 ":   {name: "A", axis: -1, value: "1, 2"},
		"A[2]=1":       {name: "A", axis: -1, index: []int{2}, value: "1"},
		"A[ 2 , 3 ]=1": {name: "A", axis: -1, index: []int{2, 3}, value: "1"},
		"A@y=1":        {name: "A", axis: 1, value: "1"},
		"A@5[4]=1":     {name: "A", axis: 4, index: []int{4}, value: "1"},
		"B[1]=1":       {name: "B[1]", axis: -1, value: "1"},
		"B[1][0]=1":    {name: "B[1]", axis: -1, index: []int{0}, value: "1"},
		"B[1]@Z[0]=1":  {name: "B[1]", axis: 2, index: []int{0}, value: "1"},
		"C@X=1":        {name: "C@X", axis: -1, value: "1"},
		"C@X@4=1":      {name: "C@X", axis: 3, value: "1"},
		`A="a=b"`:      {name: "A", axis: -1, value: `"a=b"`},
		"A=":           {name: "A", axis: -1, value: ""},
	} {
		if got, err := parseEdit(arg, known); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %+v, %v; want %+v", arg, got, err, want)
		}
	}
	if k, err := flatIndex([]int{2, 1, 3}, []int{4, 5, 6}); err != nil || k != 2+1*4+3*20 {
		t.Errorf("the place of [2,1,3] in 4 by 5 by 6: %d, %v", k, err)
	}
	if k, err := flatIndex(nil, []int{4}); err != nil || k != 0 {
		t.Errorf("the place of no index: %d, %v", k, err)
	}
	if got, err := parseNumbers(" 1, -2.5 ,3e2"); err != nil || !reflect.DeepEqual(got, []float64{1, -2.5, 300}) {
		t.Errorf("three numbers: %v, %v", got, err)
	}
	if got, err := parseNumbers("1,,2"); err == nil {
		t.Errorf("a number left out: %v", got)
	}
	many := make([]float64, 20)
	texts := make([]string, 20)
	for _, c := range []struct {
		value a2l.CalibrationValues
		axis  int
		want  string
	}{
		{a2l.CalibrationValues{Kind: "ASCII", String: `a "b"`}, -1, `"a \"b\""`},
		{a2l.CalibrationValues{Phys: []float64{1, 2.5}}, -1, "[1 2.5]"},
		{a2l.CalibrationValues{Phys: []float64{1}, Text: []string{"on"}}, -1, `["on"]`},
		{a2l.CalibrationValues{Phys: many}, -1, "[0 0 0 0 0 0 0 0 0 0 0 0]"},
		{a2l.CalibrationValues{Phys: []float64{1}, Text: texts}, -1, `["" "" "" "" "" "" "" "" "" "" "" ""]`},
		{a2l.CalibrationValues{Phys: []float64{1}, Axes: []a2l.AxisValues{{Phys: []float64{7, 8}}, {Phys: []float64{9}, Text: []string{"nine"}}}}, 0, "[7 8]"},
		{a2l.CalibrationValues{Phys: []float64{1}, Axes: []a2l.AxisValues{{Phys: []float64{7, 8}}, {Phys: []float64{9}, Text: []string{"nine"}}}}, 1, `["nine"]`},
		{a2l.CalibrationValues{Phys: []float64{1}, Axes: []a2l.AxisValues{{Phys: []float64{7, 8}}}}, 3, "[1]"},
	} {
		if got := show(c.value, c.axis); got != c.want {
			t.Errorf("%+v, axis %d, is shown as %s, want %s", c.value, c.axis, got, c.want)
		}
	}
	var sets setFlags
	sets.Set("A=1")
	sets.Set("B=2")
	if sets.String() != "A=1 B=2" {
		t.Errorf("the changes of a call: %q", sets.String())
	}
}
