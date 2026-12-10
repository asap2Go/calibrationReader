package calibrationReader

import (
	"fmt"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func BenchmarkReadCalibration(b *testing.B) {
	zerolog.SetGlobalLevel(zerolog.WarnLevel)
	a2lPath := "testing/ASAP2_Demo_V171_allKeywords.a2l"
	hexPath := "testing/ASAP2_Demo_V171.hex"
	//b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		startTime := time.Now()
		cd, err := ReadCalibration(a2lPath, hexPath)
		endTime := time.Now()
		elapsed := endTime.Sub(startTime)
		if err != nil {
			log.Err(err).Msg("failed reading calibration")
		} else {
			log.Info().Str("project name", cd.A2l.Project.Name).Msg("finished parsing")
			log.Info().Int("length of data in hex file", cd.Memory.Size()).Msg("finished parsing")
			log.Warn().Msg("time for parsing bench files: " + fmt.Sprint(elapsed.Milliseconds()))
		}
		cd, err = CalibrationData{}, nil
	}
}

func TestReadCalibration(t *testing.T) {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	a2lPath := "testing/ASAP2_Demo_V171_allKeywords.a2l"
	hexPath := "testing/ASAP2_Demo_V171.hex"
	startTime := time.Now()
	//read + parse a2l and hex
	cd, err := ReadCalibration(a2lPath, hexPath)
	endTime := time.Now()
	elapsed := endTime.Sub(startTime)
	if err != nil {
		log.Err(err).Msg("failed reading calibration")
		t.Fatalf("failed parsing with error: %s.", err)
	} else {
		log.Info().Str("project name", cd.A2l.Project.Name).Msg("finished parsing")
		log.Info().Int("length of data in hex file", cd.Memory.Size()).Msg("finished parsing")
		log.Warn().Msg("time for parsing test files: " + fmt.Sprint(elapsed.Milliseconds()))
		startTime := time.Now()
		//find object in a2l struct
		obj := cd.GetObjectByIdent("ASAM.M.MATRIX_DIM_8_4_2.UBYTE.IDENTICAL")
		if len(obj) == 0 {
			t.Fatalf("unable to find known identifier")
		}
		endTime := time.Now()
		elapsed := endTime.Sub(startTime)
		log.Warn().Msg("time for finding identifier: " + fmt.Sprint(elapsed.Milliseconds()))
	}
}

// A description and a data file can be read on their own and put together
// afterwards.
func TestReadDescriptionAndDataFile(t *testing.T) {
	cd, err := ReadDescription("testing/ASAP2_Demo_V171.a2l")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cd.ReadValues("ASAM.C.MAP.COM_AXIS.FIX_AXIS"); err == nil || err.Error() != "no data file loaded" {
		t.Errorf("reading values without data file: %v", err)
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
	if _, err := ReadDataFile("testing/ASAP2_Demo_V171.cdfx"); err == nil {
		t.Error("a file that is neither HEX nor S19 was accepted")
	}
	if _, err := ReadDescription("testing/missing.a2l"); err == nil {
		t.Error("a missing description was accepted")
	}
}
