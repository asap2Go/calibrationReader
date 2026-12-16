package a2l_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/ihex32"
)

// The errors name the object they are about in an ObjectError and are the
// sentinel errors of their cause, with the same texts as before there
// were types for them.
func TestErrorTypes(t *testing.T) {
	desc, err := a2l.ReadFile("../testing/ASAP2_Demo_V171.a2l")
	if err != nil {
		t.Fatal(err)
	}
	image, err := ihex32.ReadFile("../testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	m := &desc.Project.Modules[0]
	check := func(what string, err error, is error, kind, name, text, inner string) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: no error", what)
			return
		}
		if err.Error() != text {
			t.Errorf("%s: %q, want %q", what, err.Error(), text)
		}
		if is != nil && !errors.Is(err, is) {
			t.Errorf("%s: %v is not %v", what, err, is)
		}
		var oe *a2l.ObjectError
		switch {
		case kind == "" && errors.As(err, &oe):
			t.Errorf("%s: an error about %s %s", what, oe.Kind, oe.Name)
		case kind != "" && !errors.As(err, &oe):
			t.Errorf("%s: no ObjectError", what)
		case kind != "" && (oe.Kind != kind || oe.Name != name || oe.Err.Error() != inner):
			t.Errorf("%s: about %s %s: %q, want %s %s: %q", what, oe.Kind, oe.Name, oe.Err, kind, name, inner)
		}
	}
	const scalar = "ASAM.C.SCALAR.UBYTE.IDENTICAL"
	err = m.WritePhys(scalar, copyOf(image), []float64{300}, a2l.WriteOptions{})
	check("limits", err, a2l.ErrOutOfLimits, "CHARACTERISTIC", scalar,
		"CHARACTERISTIC "+scalar+": element 0: 300 is outside the limits [0, 256]", "element 0: 300 is outside the limits [0, 256]")
	if errors.Is(err, a2l.ErrReadOnly) || errors.Is(err, a2l.ErrNotFound) {
		t.Errorf("the limits are also another error: %v", err)
	}
	const curve = "ASAM.C.CURVE.STD_AXIS.MONOTONY_STRICT_INCREASE"
	v, err := m.ReadValues(curve, image)
	if err != nil {
		t.Fatal(err)
	}
	reversed := append([]float64(nil), v.Axes[0].Phys...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	err = m.WriteAxisPhys(curve, 0, copyOf(image), reversed, a2l.WriteOptions{})
	text := "axis X: axis points are not strictly increasing (MONOTONY STRICT_INCREASE) at point 1 (7 after 8)"
	check("monotony", err, a2l.ErrNotMonotonic, "CHARACTERISTIC", curve, "CHARACTERISTIC "+curve+" "+text, text)

	_, err = m.ReadValues("NO.SUCH", image)
	check("an object of no kind", err, a2l.ErrNotFound, "", "", `no CHARACTERISTIC, AXIS_PTS or BLOB named "NO.SUCH"`, "")
	_, err = m.ReadCharacteristic("NO.SUCH", image)
	check("a characteristic", err, a2l.ErrNotFound, "CHARACTERISTIC", "NO.SUCH", `CHARACTERISTIC "NO.SUCH" not found`, "not found")
	_, err = m.ReadBlob("NO.SUCH", image)
	check("a blob", err, a2l.ErrNotFound, "BLOB", "NO.SUCH", `BLOB "NO.SUCH" not found`, "not found")
	_, err = m.MeasurementInfo("NO.SUCH")
	check("a measurement", err, a2l.ErrNotFound, "MEASUREMENT", "NO.SUCH", `MEASUREMENT "NO.SUCH" not found`, "not found")
	_, err = m.TransformerInfo("NO.SUCH")
	check("a transformer", err, a2l.ErrNotFound, "TRANSFORMER", "NO.SUCH", `TRANSFORMER "NO.SUCH" not found`, "not found")
	_, _, _, err = m.ConvertToPhys("NO.SUCH", 1)
	check("a conversion", err, a2l.ErrNotFound, "", "", `compu method "NO.SUCH" not found`, "")

	// an object that is marked READ_ONLY, and what it refers to but the
	// description file lacks
	keywords, err := a2l.ReadFile("../testing/ASAP2_Demo_V171_allKeywords.a2l")
	if err != nil {
		t.Fatal(err)
	}
	k := &keywords.Project.Modules[0]
	err = k.WritePhys("KI", copyOf(image), []float64{1}, a2l.WriteOptions{})
	check("read only", err, a2l.ErrReadOnly, "CHARACTERISTIC", "KI", "CHARACTERISTIC KI: object is READ_ONLY", "object is READ_ONLY")
	if err := k.WritePhys("KI", copyOf(image), []float64{1}, a2l.WriteOptions{IgnoreReadOnly: true}); errors.Is(err, a2l.ErrReadOnly) {
		t.Errorf("READ_ONLY is not ignored: %v", err)
	}
	found := 0
	for _, err := range k.UnresolvedReferences() {
		var oe *a2l.ObjectError
		if !errors.As(err, &oe) || !strings.HasPrefix(err.Error(), oe.Kind+" "+oe.Name) {
			t.Errorf("a finding that does not name its object: %v", err)
		}
		if strings.Contains(err.Error(), " not found") {
			found++
			if !errors.Is(err, a2l.ErrNotFound) {
				t.Errorf("a missing object that is not ErrNotFound: %v", err)
			}
		}
	}
	if found == 0 {
		t.Error("the demo file with all keywords refers to nothing that it lacks")
	}
}

// The text of an ObjectError without a cause is the object alone.
func TestObjectErrorWithoutCause(t *testing.T) {
	e := &a2l.ObjectError{Kind: "UNIT", Name: "km"}
	if e.Error() != "UNIT km" || e.Unwrap() != nil {
		t.Errorf("%q, %v", e.Error(), e.Unwrap())
	}
}
