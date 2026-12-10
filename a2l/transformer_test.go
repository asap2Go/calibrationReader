package a2l

import (
	"strings"
	"testing"
)

func TestTransformerInfo(t *testing.T) {
	m := demoModule(t, "ASAP2_Demo_V171.a2l")
	if got := strings.Join(m.TransformerNames(), " "); got != "TestTransformer TestTransformerBlob TestTransformerBlobReverse TestTransformerReverse" {
		t.Fatalf("transformers: %s", got)
	}
	ti, err := m.TransformerInfo("TestTransformer")
	if err != nil {
		t.Fatal(err)
	}
	if ti.Name != "TestTransformer" || ti.Version != "1.1.0.0" || ti.Executable32 != "TransformerTestV171.dll" || ti.Executable64 != "" ||
		ti.TimeoutMs != 2000 || ti.Trigger != "ON_USER_REQUEST" || ti.Inverse != "TestTransformerReverse" {
		t.Errorf("TestTransformer: %+v", ti)
	}
	if len(ti.InObjects) != 5 || ti.InObjects[0] != "ASAM.C.SCALAR.UINT16.IDENTICAL.TRANSFORMER_IN_WAITTIME" ||
		len(ti.OutObjects) != 5 || ti.OutObjects[4] != "ASAM.C.SCALAR.FLOAT32.IDENTICAL.TRANSFORMER_OUT_3" {
		t.Errorf("objects of TestTransformer: %v -> %v", ti.InObjects, ti.OutObjects)
	}

	// the inverse transformer swaps input and output
	inv, err := m.TransformerInfo(ti.Inverse)
	if err != nil {
		t.Fatal(err)
	}
	if inv.TimeoutMs != 1500 || inv.Trigger != "ON_CHANGE" || inv.Inverse != "TestTransformer" ||
		strings.Join(inv.InObjects, " ") != strings.Join(ti.OutObjects, " ") || strings.Join(inv.OutObjects, " ") != strings.Join(ti.InObjects, " ") {
		t.Errorf("TestTransformerReverse: %+v", inv)
	}

	// every object a transformer names is an adjustable object of the module
	known := map[string]bool{}
	for _, n := range m.CalibrationObjectNames() {
		known[n] = true
	}
	for _, name := range m.TransformerNames() {
		ti, _ := m.TransformerInfo(name)
		for _, o := range append(ti.InObjects, ti.OutObjects...) {
			if !known[o] {
				t.Errorf("%s: object %s is not an adjustable object", name, o)
			}
		}
	}

	if _, err := m.TransformerInfo("NoSuchTransformer"); err == nil {
		t.Error("an unknown TRANSFORMER must be reported")
	}
}
