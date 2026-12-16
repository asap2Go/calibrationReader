package calibrationReader

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func BenchmarkReadCalibration(b *testing.B) {
	a2lPath := "testing/ASAP2_Demo_V171_allKeywords.a2l"
	hexPath := "testing/ASAP2_Demo_V171.hex"
	//b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		startTime := time.Now()
		cd, err := ReadCalibration(a2lPath, hexPath)
		endTime := time.Now()
		elapsed := endTime.Sub(startTime)
		if err != nil {
			defaultLog.Get().Error("failed reading calibration", "err", err)
		} else {
			defaultLog.Get().Debug("finished parsing", "project name", cd.A2l.Project.Name)
			defaultLog.Get().Debug("finished parsing", "length of data in hex file", cd.Memory.Size())
			defaultLog.Get().Warn("time for parsing bench files: " + fmt.Sprint(elapsed.Milliseconds()))
		}
		cd, err = CalibrationData{}, nil
	}
}

func TestReadCalibration(t *testing.T) {
	a2lPath := "testing/ASAP2_Demo_V171_allKeywords.a2l"
	hexPath := "testing/ASAP2_Demo_V171.hex"
	startTime := time.Now()
	//read + parse a2l and hex
	cd, err := ReadCalibration(a2lPath, hexPath)
	endTime := time.Now()
	elapsed := endTime.Sub(startTime)
	if err != nil {
		defaultLog.Get().Error("failed reading calibration", "err", err)
		t.Fatalf("failed parsing with error: %s.", err)
	} else {
		defaultLog.Get().Debug("finished parsing", "project name", cd.A2l.Project.Name)
		defaultLog.Get().Debug("finished parsing", "length of data in hex file", cd.Memory.Size())
		defaultLog.Get().Warn("time for parsing test files: " + fmt.Sprint(elapsed.Milliseconds()))
		startTime := time.Now()
		//find object in a2l struct
		obj := cd.GetObjectByIdent("ASAM.M.MATRIX_DIM_8_4_2.UBYTE.IDENTICAL")
		if len(obj) == 0 {
			t.Fatalf("unable to find known identifier")
		}
		endTime := time.Now()
		elapsed := endTime.Sub(startTime)
		defaultLog.Get().Warn("time for finding identifier: " + fmt.Sprint(elapsed.Milliseconds()))
	}
}

// A description and a data file can be read on their own and put together
// afterwards.
func TestReadDescriptionAndDataFile(t *testing.T) {
	cd, err := ReadDescription("testing/ASAP2_Demo_V171.a2l")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cd.ReadValues("ASAM.C.MAP.COM_AXIS.FIX_AXIS"); !errors.Is(err, ErrNoDataFile) || err.Error() != "no data file loaded" {
		t.Errorf("reading values without data file: %v", err)
	}
	if _, err := cd.SaveData("testing/ASAP2_Demo_V171.hex", filepath.Join(t.TempDir(), "x.hex")); !errors.Is(err, ErrNoDataFile) {
		t.Errorf("saving without data file: %v", err)
	}
	for _, file := range []string{"testing/ASAP2_Demo_V171.hex", "testing/ASAP2_Demo_V171.s19"} {
		if cd.Memory, err = ReadDataFile(file); err != nil {
			t.Fatal(err)
		}
		v, err := cd.ReadValues("ASAM.C.MAP.COM_AXIS.FIX_AXIS")
		if err != nil {
			t.Fatal(err)
		}
		// the values are SWORD, the common axis is stored as SBYTE and the
		// fixed axis is not stored at all
		if v.Phys[0] != 1 || v.DataType != "SWORD" || v.Axes[0].DataType != "SBYTE" || v.Axes[1].DataType != "" {
			t.Errorf("%s: %v, data types %q %q %q", file, v.Phys[0], v.DataType, v.Axes[0].DataType, v.Axes[1].DataType)
		}
		if c, err := cd.ReadValues("ASAM.C.CURVE.STD_AXIS"); err != nil || c.Axes[0].DataType != "SBYTE" {
			t.Errorf("%s: curve with its own axis: %q, %v", file, c.Axes[0].DataType, err)
		}
		if a, err := cd.ReadValues("ASAM.C.AXIS_PTS.UBYTE_8"); err != nil || a.DataType != "SBYTE" {
			t.Errorf("%s: axis points: %q, %v", file, a.DataType, err)
		}
	}
	if _, err := ReadDataFile("testing/ASAP2_Demo_V171.cdfx"); !errors.Is(err, ErrUnsupportedFile) {
		t.Errorf("a file that is neither HEX nor S19: %v", err)
	}
	if _, err := ReadDataFile("testing/missing.hex"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a data file that is not there: %v", err)
	}
	// the extension alone decides, in any letter case
	dir := t.TempDir()
	hex, err := os.ReadFile("testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	for name, ok := range map[string]bool{"UPPER.HEX": true, "data.hex.bak": false, "data.s19.hex": true, "data.hexdump": false} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, hex, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadDataFile(path); (err == nil) != ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "folder.hex"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDataFile(filepath.Join(dir, "folder.hex", "data.bin")); err == nil || err.Error() != "unsupported hex file type" {
		t.Errorf("a file in a folder named like a HEX file: %v", err)
	}
	if _, err := ReadDescription("testing/missing.a2l"); err == nil {
		t.Error("a missing description was accepted")
	}
}
