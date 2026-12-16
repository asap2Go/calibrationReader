package cdfx

import (
	"bytes"
	"log/slog"
	"reflect"
	"strings"
	"testing"
)

func numbers(vals []Value) []float64 {
	out := make([]float64, len(vals))
	for i, v := range vals {
		out[i] = v.Number
	}
	return out
}

func find(t *testing.T, f *File, name string) Instance {
	t.Helper()
	for _, in := range f.Instances {
		if in.Name == name {
			return in
		}
	}
	t.Fatalf("no instance %s", name)
	return Instance{}
}

func TestReadDemoFile(t *testing.T) {
	f, err := ReadFile("../testing/ASAP2_Demo_V171.cdfx")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "ASAP2_Demo_V171" || f.A2L != "ASAP2_Demo_V171.a2l" || f.DataFile != "ASAP2_Demo_V171.hex" {
		t.Errorf("header: %q %q %q", f.Name, f.A2L, f.DataFile)
	}
	if len(f.Instances) != 86 {
		t.Fatalf("%d instances", len(f.Instances))
	}

	cuboid := find(t, f, "ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS")
	if cuboid.Category != "CUBOID" || cuboid.Unit != "hours" || cuboid.Feature != "FunctionCuboid" {
		t.Errorf("cuboid: %q %q %q", cuboid.Category, cuboid.Unit, cuboid.Feature)
	}
	if !reflect.DeepEqual(cuboid.Dims, []int{8, 3, 4}) || len(cuboid.Values) != 96 {
		t.Errorf("cuboid: dims %v, %d values", cuboid.Dims, len(cuboid.Values))
	}
	if got := numbers(cuboid.Values[22:27]); !reflect.DeepEqual(got, []float64{23, 24, 25, 26, 27}) {
		t.Errorf("cuboid values: %v", got)
	}
	if len(cuboid.Axes) != 3 || cuboid.Axes[0].Category != "COM_AXIS" || cuboid.Axes[0].Ref != "ASAM.C.AXIS_PTS.UBYTE_8" || cuboid.Axes[0].Values != nil {
		t.Errorf("cuboid x axis: %+v", cuboid.Axes)
	}
	if got := numbers(cuboid.Axes[2].Values); cuboid.Axes[2].Category != "STD_AXIS" || !reflect.DeepEqual(got, []float64{2, 4, 15, 31}) {
		t.Errorf("cuboid z axis: %+v", cuboid.Axes[2])
	}

	m := find(t, f, "ASAM.C.MAP.COM_AXIS.FIX_AXIS")
	if !reflect.DeepEqual(m.Dims, []int{8, 3}) || m.Values[8].Number != 9 {
		t.Errorf("map: dims %v", m.Dims)
	}
	if text := find(t, f, "ASAM.C.ASCII.UBYTE.NUMBER_42"); len(text.Values) != 1 || !text.Values[0].IsText || text.Values[0].Text != "ASAM Test" {
		t.Errorf("ASCII: %+v", text.Values)
	}
	blob := find(t, f, "ASAM.C.BLOB.TRANSFORMER_TEST")
	if len(blob.Values) != 0 || len(blob.Coded) != 1 || blob.Coded[0].Text != "00000001000000020000000300000232" {
		t.Errorf("BLOB: %+v", blob)
	}
	if scalar := find(t, f, "ASAM.C.SCALAR.UBYTE.IDENTICAL"); !reflect.DeepEqual(scalar.Dims, []int{1}) || len(scalar.Values) != 1 || scalar.Values[0].IsText {
		t.Errorf("scalar: %+v", scalar)
	}
}

func TestStructuresAndVariants(t *testing.T) {
	var logged bytes.Buffer
	f, err := Parse([]byte(`<?xml version="1.0" encoding="ISO-8859-1"?>
<MSRSW><SHORT-NAME>T</SHORT-NAME><SW-SYSTEMS><SW-SYSTEM><SW-INSTANCE-SPEC><SW-INSTANCE-TREE>
<SW-INSTANCE><SHORT-NAME>S</SHORT-NAME><CATEGORY>STRUCTURE</CATEGORY>
  <SW-INSTANCE><SHORT-NAME>A</SHORT-NAME><CATEGORY>VALUE</CATEGORY>
    <SW-VALUE-CONT><UNIT-DISPLAY-NAME>`+"\xb0"+`C</UNIT-DISPLAY-NAME><SW-VALUES-PHYS><V>1.5</V></SW-VALUES-PHYS></SW-VALUE-CONT></SW-INSTANCE>
  <SW-INSTANCE><SHORT-NAME>B[0]</SHORT-NAME><CATEGORY>VALUE</CATEGORY>
    <SW-VALUE-CONT><SW-VALUES-PHYS><VT>on</VT></SW-VALUES-PHYS></SW-VALUE-CONT></SW-INSTANCE>
</SW-INSTANCE>
<SW-INSTANCE><SHORT-NAME>V</SHORT-NAME><CATEGORY>CURVE</CATEGORY>
  <SW-INSTANCE-PROPS-VARIANTS>
    <SW-INSTANCE-PROPS-VARIANT><SW-VALUE-CONT><SW-VALUES-PHYS><V>1</V><V>2</V></SW-VALUES-PHYS></SW-VALUE-CONT>
      <SW-AXIS-CONTS><SW-AXIS-CONT><CATEGORY>STD_AXIS</CATEGORY><SW-VALUES-PHYS><V>10</V><V>20</V></SW-VALUES-PHYS></SW-AXIS-CONT></SW-AXIS-CONTS>
    </SW-INSTANCE-PROPS-VARIANT>
    <SW-INSTANCE-PROPS-VARIANT><SW-VALUE-CONT><SW-VALUES-PHYS><V>3</V><V>4</V></SW-VALUES-PHYS></SW-VALUE-CONT></SW-INSTANCE-PROPS-VARIANT>
  </SW-INSTANCE-PROPS-VARIANTS>
</SW-INSTANCE>
</SW-INSTANCE-TREE></SW-INSTANCE-SPEC></SW-SYSTEM></SW-SYSTEMS></MSRSW>`), WithLogger(slog.New(slog.NewTextHandler(&logged, nil))))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logged.String(), "only the values of the first variant are read") || !strings.Contains(logged.String(), "instance=V variants=2") {
		t.Errorf("the variants that are left out were not logged: %q", logged.String())
	}
	var names []string
	for _, in := range f.Instances {
		names = append(names, in.Name)
	}
	if !reflect.DeepEqual(names, []string{"S.A", "S.B[0]", "V"}) {
		t.Fatalf("instances: %v", names)
	}
	if a := f.Instances[0]; a.Unit != "°C" || a.Values[0].Number != 1.5 || a.Values[0].String() != "1.5" {
		t.Errorf("S.A: %+v", a)
	}
	if b := f.Instances[1]; !b.Values[0].IsText || b.Values[0].String() != "on" {
		t.Errorf("S.B[0]: %+v", b)
	}
	v := f.Instances[2]
	if v.Variants != 2 || !reflect.DeepEqual(numbers(v.Values), []float64{1, 2}) || !reflect.DeepEqual(numbers(v.Axes[0].Values), []float64{10, 20}) {
		t.Errorf("V: %+v", v)
	}
}

func TestNotACDFFile(t *testing.T) {
	var logged bytes.Buffer
	SetLogger(slog.New(slog.NewTextHandler(&logged, nil)))
	defer SetLogger(nil)
	if _, err := Parse([]byte(`<A2L/>`)); err == nil {
		t.Error("another XML document was accepted")
	}
	if _, err := Parse([]byte(`not xml`), Option{}); err == nil {
		t.Error("text was accepted")
	}
	if _, err := ReadFile("../testing/missing.cdfx"); err == nil {
		t.Error("a missing file was accepted")
	}
	if n := strings.Count(logged.String(), "level=ERROR"); n != 3 {
		t.Errorf("%d errors logged to the default logger, want 3: %s", n, logged.String())
	}
	logged.Reset()
	if _, err := ReadFile("../testing/missing.cdfx", WithLogger(nil)); err == nil || logged.Len() != 0 {
		t.Errorf("WithLogger(nil): %v, logged %q", err, logged.String())
	}
}
