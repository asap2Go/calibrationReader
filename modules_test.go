package calibrationReader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ModuleIndex chooses the module that values are read from: an object of
// the second module is found there and not in the first.
func TestModuleIndex(t *testing.T) {
	text, err := os.ReadFile("testing/ASAP2_Demo_V171.a2l")
	if err != nil {
		t.Fatal(err)
	}
	s := string(text)
	begin, end := strings.Index(s, "/begin MODULE"), strings.LastIndex(s, "/end MODULE")+len("/end MODULE")
	const name, renamed = "ASAM.C.SCALAR.UBYTE.IDENTICAL", "ONLY.IN.THE.SECOND"
	second := strings.Replace(s[begin:end], name, renamed, -1)
	path := filepath.Join(t.TempDir(), "two_modules.a2l")
	if err := os.WriteFile(path, []byte(s[:end]+"\r\n"+second+s[end:]), 0o600); err != nil {
		t.Fatal(err)
	}
	cd, err := ReadCalibration(path, "testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(cd.A2l.Project.Modules); n != 2 {
		t.Fatalf("%d modules, want 2", n)
	}
	if w := cd.Warnings(); w != nil {
		t.Errorf("warnings: %q (the same names in two modules are no duplicates)", w)
	}
	if ms := cd.Modules(); len(ms) != 2 || ms[1] != &cd.A2l.Project.Modules[1] {
		t.Fatalf("Modules: %v", ms)
	}
	for index, c := range []struct{ here, notHere string }{{name, renamed}, {renamed, name}} {
		if err := cd.SelectModule(index); err != nil || int(cd.ModuleIndex) != index {
			t.Fatalf("SelectModule(%d): %v, ModuleIndex %d", index, err, cd.ModuleIndex)
		}
		v, err := cd.ReadValues(c.here)
		if err != nil || len(v.Phys) != 1 || v.Phys[0] != 20 {
			t.Errorf("module %d: %s reads %v, %v", index, c.here, v.Phys, err)
		}
		if _, err := cd.ReadValues(c.notHere); err == nil {
			t.Errorf("module %d: %s is read, it belongs to the other module", index, c.notHere)
		}
		values, errs := cd.ReadAllValues()
		if len(values) != 111 || len(errs) != 0 {
			t.Errorf("module %d: %d values, %d errors, want 111 and none", index, len(values), len(errs))
		}
	}
	for _, index := range []int{-1, 2, 256} {
		if err := cd.SelectModule(index); err == nil || cd.ModuleIndex != 1 {
			t.Errorf("SelectModule(%d) is accepted: %v, ModuleIndex %d", index, err, cd.ModuleIndex)
		}
	}
	cd.ModuleIndex = 2
	if _, err := cd.Module(); err == nil {
		t.Error("a module index behind the last module is accepted")
	}
	var none CalibrationData
	if none.Modules() != nil || none.SelectModule(0) == nil {
		t.Error("data without description file has modules")
	}
}
