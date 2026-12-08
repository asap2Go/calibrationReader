package calibrationReader

import (
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Minimal CDF 2.x model: enough to extract the physical values the MC tool
// exported for every calibration object.
type cdfVG struct {
	VG []cdfVG  `xml:"VG"`
	V  []string `xml:"V"`
	VT []string `xml:"VT"`
	VH []string `xml:"VH"`
}

type cdfInstance struct {
	ShortName string `xml:"SHORT-NAME"`
	Category  string `xml:"CATEGORY"`
	Phys      cdfVG  `xml:"SW-VALUE-CONT>SW-VALUES-PHYS"`
	Coded     cdfVG  `xml:"SW-VALUE-CONT>SW-VALUES-CODED"`
	Axes      []struct {
		Category string `xml:"CATEGORY"`
		Phys     *cdfVG `xml:"SW-VALUES-PHYS"`
	} `xml:"SW-AXIS-CONTS>SW-AXIS-CONT"`
}

type cdfFile struct {
	Instances []cdfInstance `xml:"SW-SYSTEMS>SW-SYSTEM>SW-INSTANCE-SPEC>SW-INSTANCE-TREE>SW-INSTANCE"`
}

// flatten returns numbers and texts in document order (X varies fastest).
func (g cdfVG) flatten() (nums []float64, texts []string) {
	for _, s := range g.V {
		f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
		nums = append(nums, f)
	}
	texts = append(texts, g.VT...)
	texts = append(texts, g.VH...)
	for _, sub := range g.VG {
		n, t := sub.flatten()
		nums = append(nums, n...)
		texts = append(texts, t...)
	}
	return
}

func roundTo(v float64, dec int) float64 {
	p := math.Pow(10, float64(dec))
	return math.Round(v*p) / p
}

func equalNums(got, want []float64, dec int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		g := got[i]
		if math.Abs(g-want[i]) <= 1e-4*math.Max(1, math.Abs(want[i])) {
			continue
		}
		if dec >= 0 && math.Abs(roundTo(g, dec)-want[i]) <= 1e-9 {
			continue
		}
		return false
	}
	return true
}

func equalTexts(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if strings.TrimSpace(got[i]) != strings.TrimSpace(want[i]) {
			return false
		}
	}
	return true
}

// knownDeviations documents objects where the reference MC tool applies a
// convention the standard does not define (see README).
var knownDeviations = map[string]string{
	"ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS": "reference tool does not mirror FNC values along a COM_AXIS with INDEX_DECR for this CUBOID, but does for CURVE/MAP",
}

func checkAgainstCDFX(t *testing.T, dataFile string) {
	raw, err := os.ReadFile("testing/ASAP2_Demo_V171.cdfx")
	if err != nil {
		t.Fatal(err)
	}
	var ref cdfFile
	if err := xml.Unmarshal(raw, &ref); err != nil {
		t.Fatal(err)
	}
	if len(ref.Instances) != 86 {
		t.Fatalf("expected 86 CDFX instances, got %d", len(ref.Instances))
	}
	cd, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", dataFile)
	if err != nil {
		t.Fatal(err)
	}
	ok := 0
	for _, inst := range ref.Instances {
		inst := inst
		t.Run(inst.ShortName, func(t *testing.T) {
			if why, skip := knownDeviations[inst.ShortName]; skip {
				t.Skip(why)
			}
			v, err := cd.ReadValues(inst.ShortName)
			if err != nil {
				t.Fatal(err)
			}
			nums, texts := inst.Phys.flatten()
			switch inst.Category {
			case "ASCII":
				if v.String != texts[0] {
					t.Fatalf("got %q, want %q", v.String, texts[0])
				}
			case "BLOB":
				_, coded := inst.Coded.flatten()
				want := strings.TrimSpace(coded[0])
				if got := strings.ToUpper(hex.EncodeToString(v.Bytes)); got != strings.ToUpper(want) {
					t.Fatalf("got %s, want %s", got, want)
				}
			case "BOOLEAN":
				for i, s := range texts {
					if (s == "true") != (v.Phys[i] != 0) {
						t.Fatalf("got %v, want %v", v.Phys, texts)
					}
				}
			default:
				if len(texts) > 0 {
					if !equalTexts(v.Text, texts) {
						t.Fatalf("got %q, want %q", v.Text, texts)
					}
				} else if !equalNums(v.Phys, nums, v.Decimals()) {
					t.Fatalf("got %v, want %v", v.Phys, nums)
				}
			}
			for i, ax := range inst.Axes {
				if ax.Phys == nil {
					continue // COM_AXIS / CURVE_AXIS / RES_AXIS only reference the object
				}
				if i >= len(v.Axes) {
					t.Fatalf("axis %d missing", i)
				}
				an, at := ax.Phys.flatten()
				if len(at) > 0 {
					if !equalTexts(v.Axes[i].Text, at) {
						t.Fatalf("axis %d: got %q, want %q", i, v.Axes[i].Text, at)
					}
				} else if !equalNums(v.Axes[i].Phys, an, -1) {
					t.Fatalf("axis %d: got %v, want %v", i, v.Axes[i].Phys, an)
				}
			}
			ok++
		})
	}
	t.Logf("%d/%d CDFX instances match (%d documented deviation)", ok, len(ref.Instances), len(knownDeviations))
}

func TestValuesAgainstCDFXHex(t *testing.T) { checkAgainstCDFX(t, "testing/ASAP2_Demo_V171.hex") }
func TestValuesAgainstCDFXS19(t *testing.T) { checkAgainstCDFX(t, "testing/ASAP2_Demo_V171.s19") }

func TestReadAllValuesParallelMatchesSequential(t *testing.T) {
	cd, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	all, errs := cd.ReadAllValues()
	m, _ := cd.Module()
	for _, n := range m.CalibrationObjectNames() {
		v, err := cd.ReadValues(n)
		if (err != nil) != (errs[n] != nil) {
			t.Fatalf("%s: error mismatch %v vs %v", n, err, errs[n])
		}
		if err == nil && fmt.Sprint(v) != fmt.Sprint(all[n]) {
			t.Fatalf("%s: parallel result differs", n)
		}
	}
}
