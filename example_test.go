package calibrationReader_test

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	calibrationReader "github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/cdfx"
)

const (
	demoA2L = "testing/ASAP2_Demo_V171.a2l"
	demoHex = "testing/ASAP2_Demo_V171.hex"
)

// What the readers put right or left out without stopping: here an
// instance that the description file defines twice.
func ExampleCalibrationData_Warnings() {
	cd, err := calibrationReader.ReadCalibration("testing/ASAP2_Demo_V171_allKeywords.a2l", demoHex)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, w := range cd.Warnings() {
		fmt.Println(w)
	}
	// Output:
	// INSTANCE MyInstance: defined more than once, the last definition is used
	// CHARACTERISTIC KI2: READ_WRITE is a keyword of MEASUREMENT and INSTANCE, it is ignored here
}

// Read a single value: internal value, physical value and unit.
func ExampleReadCalibration() {
	cd, err := calibrationReader.ReadCalibration(demoA2L, demoHex)
	if err != nil {
		fmt.Println(err)
		return
	}
	v, err := cd.ReadValues("ASAM.C.SCALAR.SWORD.RAT_FUNC_DIV_10")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%s %s: raw %v, phys %v %s\n", v.Kind, v.Name, v.Raw[0], v.Phys[0], v.Unit)
	// Output:
	// VALUE ASAM.C.SCALAR.SWORD.RAT_FUNC_DIV_10: raw 2, phys 0.2 km/h
}

// A map with its axes. Values are flattened with X varying fastest.
func ExampleCalibrationData_ReadValues_map() {
	cd, _ := calibrationReader.ReadCalibration(demoA2L, demoHex)
	v, err := cd.ReadValues("ASAM.C.MAP.STD_AXIS.STD_AXIS")
	if err != nil {
		fmt.Println(err)
		return
	}
	nx, ny := v.Dims[0], v.Dims[1]
	fmt.Println("size:", nx, "x", ny)
	fmt.Println("X axis:", v.Axes[0].Attribute, v.Axes[0].Phys)
	fmt.Println("Y axis:", v.Axes[1].Attribute, v.Axes[1].Phys)
	for y := 0; y < ny; y++ {
		fmt.Println(v.Phys[y*nx : (y+1)*nx])
	}
	// Output:
	// size: 4 x 5
	// X axis: STD_AXIS [1 2 3 4]
	// Y axis: STD_AXIS [2 3 4 5 6]
	// [0 1 2 3]
	// [4 5 6 7]
	// [8 9 10 11]
	// [12 13 14 15]
	// [16 17 18 19]
}

// Values with a verbal conversion (TAB_VERB) carry their text.
func ExampleCalibrationData_ReadValues_text() {
	cd, _ := calibrationReader.ReadCalibration(demoA2L, demoHex)
	v, _ := cd.ReadValues("ASAM.C.SCALAR.SWORD.TAB_VERB_DEFAULT_VALUE")
	fmt.Println(v.Raw, v.Text)
	s, _ := cd.ReadValues("ASAM.C.ASCII.UBYTE.NUMBER_42")
	fmt.Printf("%s %q\n", s.Kind, s.String)
	// Output:
	// [2] [Square]
	// ASCII "ASAM Test"
}

// Decode every calibration object; failures do not stop the others.
func ExampleCalibrationData_ReadAllValues() {
	cd, _ := calibrationReader.ReadCalibration(demoA2L, demoHex)
	values, errs := cd.ReadAllValues()
	kinds := map[string]int{}
	for _, v := range values {
		kinds[v.Kind]++
	}
	fmt.Println(len(values), "objects decoded,", len(errs), "failed")
	fmt.Println("maps:", kinds["MAP"], "curves:", kinds["CURVE"], "scalars:", kinds["VALUE"])
	// Output:
	// 111 objects decoded, 0 failed
	// maps: 9 curves: 16 scalars: 67
}

// Scaling, unit and format of a MEASUREMENT, e.g. to decode values that were
// read from a running ECU.
func ExampleCalibrationData_Module_measurement() {
	cd, _ := calibrationReader.ReadCalibration(demoA2L, demoHex)
	m, _ := cd.Module()
	mi, err := m.MeasurementInfo("ASAM.M.SCALAR.UBYTE.RAT_FUNC.DIV_10")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%s at 0x%X: phys = %v * raw + %v [%s], format %s\n", mi.DataType, mi.Address, mi.Factor, mi.Offset, mi.Unit, mi.Format)
	// Output:
	// UBYTE at 0x13A00: phys = 0.1 * raw + 0 [km/h], format %5.0
}

// Change a value, recalculate the objects that depend on it and save the
// result as a new data file. The original file is never modified.
func ExampleCalibrationData_SaveData() {
	cd, _ := calibrationReader.ReadCalibration(demoA2L, demoHex)
	m, _ := cd.Module()

	const name = "ASAM.C.SCALAR.UBYTE.IDENTICAL"
	if err := m.WritePhys(name, cd.Memory, []float64{42}, a2l.WriteOptions{}); err != nil {
		fmt.Println(err)
		return
	}
	dependents, err := m.UpdateDependents(cd.Memory, []string{name}, a2l.WriteOptions{})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("recalculated:", len(dependents), "dependent objects")

	dir, _ := os.MkdirTemp("", "calibrationReader")
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "changed.hex")
	records, err := cd.SaveData(demoHex, out)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("records rewritten:", records)

	// the new file holds the new value
	cd2, _ := calibrationReader.ReadCalibration(demoA2L, out)
	v, _ := cd2.ReadValues(name)
	fmt.Println(name, "=", v.Phys[0])

	// values outside the limits of the object are refused
	err = m.WritePhys(name, cd.Memory, []float64{300}, a2l.WriteOptions{})
	fmt.Println(err)
	// Output:
	// recalculated: 5 dependent objects
	// records rewritten: 6
	// ASAM.C.SCALAR.UBYTE.IDENTICAL = 42
	// CHARACTERISTIC ASAM.C.SCALAR.UBYTE.IDENTICAL: element 0: 300 is outside the limits [0, 256]
}

// The errors say which object they are about and why, without the text
// having to be read.
func Example_errors() {
	cd, _ := calibrationReader.ReadCalibration(demoA2L, demoHex)
	m, _ := cd.Module()

	err := m.WritePhys("ASAM.C.SCALAR.UBYTE.IDENTICAL", cd.Memory, []float64{300}, a2l.WriteOptions{})
	var oe *a2l.ObjectError
	if errors.As(err, &oe) {
		fmt.Println(oe.Kind, oe.Name, "-", oe.Err)
	}
	fmt.Println(errors.Is(err, a2l.ErrOutOfLimits), errors.Is(err, a2l.ErrReadOnly))

	_, err = cd.ReadValues("NO.SUCH.OBJECT")
	fmt.Println(errors.Is(err, a2l.ErrNotFound))

	_, err = calibrationReader.ReadDataFile("testing/ASAP2_Demo_V171.cdfx")
	fmt.Println(errors.Is(err, calibrationReader.ErrUnsupportedFile))
	// Output:
	// CHARACTERISTIC ASAM.C.SCALAR.UBYTE.IDENTICAL - element 0: 300 is outside the limits [0, 256]
	// true false
	// true
	// true
}

// Check that the data file belongs to the A2L before trusting the values.
func ExampleCalibrationData_CheckEPK() {
	cd, _ := calibrationReader.ReadCalibration(demoA2L, demoHex)
	epk, _ := cd.CheckEPK()
	fmt.Println("EPK declared:", epk.Declared, "match:", epk.Match)
	segments, _ := cd.SegmentCoverage()
	for _, s := range segments {
		fmt.Printf("%s %s 0x%X: %d of %d bytes in the data file\n", s.Name, s.PrgType, s.Address, s.Covered, s.Size)
	}
	// Output:
	// EPK declared: false match: false
	// ECU_Code DATA 0x16000: 2156 of 2156 bytes in the data file
	// ECU_Data DATA 0x810000: 65536 of 65536 bytes in the data file
	// ECU_Data_Instances DATA 0x820000: 65536 of 65536 bytes in the data file
	// TRANSFORMER_CALIBRATION DATA 0x7FFF0000: 4096 of 4096 bytes in the data file
}

// The A2L can be used on its own, without a data file.
func ExampleCalibrationData_Module_a2lOnly() {
	desc, err := a2l.ReadFile(demoA2L)
	if err != nil {
		fmt.Println(err)
		return
	}
	m := &desc.Project.Modules[0]
	fmt.Println("characteristics:", len(m.Characteristics))
	fmt.Println("measurements:", len(m.Measurements))
	fmt.Println("compu methods:", len(m.CompuMethods))
	c := m.Characteristics["ASAM.C.SCALAR.UBYTE.IDENTICAL"]
	fmt.Println(c.Name, c.Type, c.Address)
	// Output:
	// characteristics: 107
	// measurements: 31
	// compu methods: 19
	// ASAM.C.SCALAR.UBYTE.IDENTICAL VALUE 0x810000
}

// The library logs nothing by default. Pass a logger of log/slog to see the
// warnings and errors of the parsers; nil switches logging off again.
func ExampleSetLogger() {
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})
	calibrationReader.SetLogger(slog.New(handler))
	defer calibrationReader.SetLogger(nil)

	if _, err := calibrationReader.ReadCalibration(demoA2L, demoHex); err != nil {
		fmt.Println(err)
	}
}

// Options apply to one call only: here a logger for this call and two
// goroutines for the file, for example to keep the memory use low.
func ExampleWithLogger() {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelWarn,
		// no time, so that the output can be compared
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})
	// this description file defines an instance twice
	_, err := calibrationReader.ReadDescription("testing/ASAP2_Demo_V171_allKeywords.a2l",
		calibrationReader.WithLogger(slog.New(handler)), calibrationReader.WithParallelism(2))
	fmt.Println(err)
	// Output:
	// level=WARN msg="duplicate object names in module, parsing it sequentially" duplicates=1
	// <nil>
}

// The interface description: IF_DATA blocks structured along the A2ML block.
func ExampleCalibrationData_Module_ifData() {
	desc, err := a2l.ReadFile(demoA2L)
	if err != nil {
		fmt.Println(err)
		return
	}
	m := &desc.Project.Modules[0]
	for _, id := range m.IfData() {
		if id.Name() != "XCP" {
			continue
		}
		xcp, err := m.DecodeIfData(id)
		if err != nil {
			fmt.Println(err)
			return
		}
		can := xcp.Find("XCP_ON_CAN")
		baud, _ := can.Find("BAUDRATE").Values()[0].Uint()
		master, _ := can.Find("CAN_ID_MASTER").Values()[0].Uint()
		fmt.Printf("XCP on CAN: %d bit/s, master 0x%X\n", baud, master)
		for _, event := range xcp.Find("DAQ").FindAll("EVENT") {
			fmt.Println("event:", event.Values()[0].Text)
		}
	}
	// Output:
	// XCP on CAN: 500000 bit/s, master 0x51
	// event: 5ms
	// event: extEvent
}

// Every object of a module can be read as a tree of properties. A property
// that names another object carries a reference to it, and References tells
// which objects name a given one.
func ExampleCalibrationData_Module_elements() {
	cd, err := calibrationReader.ReadDescription(demoA2L)
	if err != nil {
		fmt.Println(err)
		return
	}
	m, _ := cd.Module()
	fmt.Println(len(m.Elements()), "objects")

	e, _ := m.Element("CHARACTERISTIC", "ASAM.C.MAP.COM_AXIS.FIX_AXIS")
	fmt.Println(e.Description)
	for _, p := range e.Properties {
		if p.Ref != nil {
			fmt.Printf("%s: %s %s\n", p.Name, p.Ref.Kind, p.Ref.Name)
		}
	}

	users := m.References()[a2l.ElementRef{Kind: "AXIS_PTS", Name: "ASAM.C.AXIS_PTS.UBYTE_8"}]
	fmt.Println("the common axis is used by", len(users), "objects, for example", users[0].Name)
	// Output:
	// 250 objects
	// Map with 1x standard axis and 1x fix axis
	// Deposit: RECORD_LAYOUT RL.FNC.SWORD.ROW_DIR
	// Conversion: COMPU_METHOD CM.IDENTICAL
	// the common axis is used by 9 objects, for example ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS
}

// A CDF file holds the physical values an MC tool exported.
func Example_cdfx() {
	f, err := cdfx.ReadFile("testing/ASAP2_Demo_V171.cdfx")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(len(f.Instances), "objects exported from", f.A2L)
	for _, in := range f.Instances {
		if in.Name == "ASAM.C.MAP.COM_AXIS.FIX_AXIS" {
			fmt.Println(in.Category, in.Dims, in.Unit, in.Values[0], in.Values[1], in.Values[23])
			fmt.Println(in.Axes[0].Category, in.Axes[0].Ref)
			fmt.Println(in.Axes[1].Category, in.Axes[1].Values)
		}
	}
	// Output:
	// 86 objects exported from ASAP2_Demo_V171.a2l
	// MAP [8 3] hours 1 2 24
	// COM_AXIS ASAM.C.AXIS_PTS.UBYTE_8
	// FIX_AXIS [1 2 3]
}
