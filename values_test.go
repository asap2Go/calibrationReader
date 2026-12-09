package calibrationReader

import (
	"bytes"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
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

type cdfAxis struct {
	Category string `xml:"CATEGORY"`
	Phys     *cdfVG `xml:"SW-VALUES-PHYS"`
}

type cdfValues struct {
	Phys  cdfVG     `xml:"SW-VALUE-CONT>SW-VALUES-PHYS"`
	Coded cdfVG     `xml:"SW-VALUE-CONT>SW-VALUES-CODED"`
	Axes  []cdfAxis `xml:"SW-AXIS-CONTS>SW-AXIS-CONT"`
}

type cdfInstance struct {
	ShortName string `xml:"SHORT-NAME"`
	Category  string `xml:"CATEGORY"`
	cdfValues
	// CDF 2.0 (CERP example) wraps the values in property variants.
	Variants []cdfValues `xml:"SW-INSTANCE-PROPS-VARIANTS>SW-INSTANCE-PROPS-VARIANT"`
	// Components of a STRUCTURE instance (CDF 2.1).
	Children []cdfInstance `xml:"SW-INSTANCE"`
}

// leaves returns the value instances; STRUCTURE components are named
// <structure>.<component>, as INSTANCE expansion names them.
func (in cdfInstance) leaves(prefix string) []cdfInstance {
	name := prefix + in.ShortName
	if in.Category != "STRUCTURE" {
		in.ShortName = name
		if len(in.Variants) == 1 {
			in.cdfValues = in.Variants[0]
		}
		return []cdfInstance{in}
	}
	var out []cdfInstance
	for _, c := range in.Children {
		out = append(out, c.leaves(name+".")...)
	}
	return out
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

// externalDeviations covers the example data sets of the ASAM CDF 2.1 and
// CERP standards, where the reference CDFX does not match the HEX file.
var externalDeviations = map[string]string{
	"ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS": knownDeviations["ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"],
	"CDF20.ARRAY.ELEMENT[4]":                   "CDFX holds 32, the HEX file 0x0013 = 19 at 0x810068 (CM_IDENT)",
	"CDF20.ASCII.UTF32":                        "NUMBER 48 read as bytes (NUMBER description in MCD-2 MC 1.7.1) gives 12 UTF-32 characters; the HEX stores 13 and the CDFX shows all 13, i.e. its tool reads NUMBER as characters or up to the terminator",
	// CERP example: the CDFX is a hand-edited data set, not an export of the HEX file.
	"CDF20.ASCII.N42_wU8":                  "CERP: HEX has three leading blanks, the CDFX none",
	"CDF20.axis.X_AXIS_xU16":               "CERP: CDFX holds raw-50 with unit degC (as with CM_T), the A2L assigns CM_N (1:1); HEX raw values are 52,55,56,64,66",
	"CDF20.map.KF_xCURu16u8_yCURu16u8_wU8": "CERP: CDFX holds 7x6 values, the A2L and the CDFX' own curve axis instances define 5x4",
	"CDF20.curve.KL_xRESs8_wS16":           "CERP: CDFX holds 9 values (SW-ARRAYSIZE 9), the A2L defines 17 axis points (as exported in the CDF 2.1 demo)",
}

func init() {
	// TYPEDEF_STRUCTURE MyStructure: component B is at offset 34 (decimal) with
	// UWORD elements, the HEX file has it at 0x34 with a stride of 4 bytes.
	for i := 0; i < 10; i++ {
		externalDeviations[fmt.Sprintf("CDF21_STRUCTURE_1.B[%d]", i)] = "A2L: offset 34 (decimal) and UWORD elements; HEX and CDFX only fit offset 0x34 with a 4-byte stride"
	}
}

// latin1Reader converts ISO-8859-1 input to UTF-8 for encoding/xml.
func latin1Reader(charset string, in io.Reader) (io.Reader, error) {
	switch strings.ToUpper(charset) {
	case "ISO-8859-1", "ISO8859-1", "LATIN1", "WINDOWS-1252":
	default:
		return nil, fmt.Errorf("unsupported charset %s", charset)
	}
	b, err := io.ReadAll(in)
	if err != nil {
		return nil, err
	}
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return strings.NewReader(string(r)), nil
}

func checkAgainstCDFX(t *testing.T, dataFile string) {
	n := checkCDFX(t, "testing/ASAP2_Demo_V171.a2l", dataFile, "testing/ASAP2_Demo_V171.cdfx", knownDeviations)
	if n != 86 {
		t.Fatalf("expected 86 CDFX instances, got %d", n)
	}
}

// Further reference sets (e.g. the examples of the CDF and CERP standards),
// which are not part of the repository:
// CDFX_SETS="a.a2l,a.hex,a.cdfx;b.a2l,b.hex,b.cdfx" go test -run TestValuesAgainstExternalCDFX -v
func TestValuesAgainstExternalCDFX(t *testing.T) {
	sets := os.Getenv("CDFX_SETS")
	if sets == "" {
		t.Skip("CDFX_SETS not set")
	}
	for _, set := range strings.Split(sets, ";") {
		f := strings.Split(set, ",")
		if len(f) != 3 {
			t.Fatalf("bad set %q", set)
		}
		t.Run(f[2][strings.LastIndexAny(f[2], `/\`)+1:], func(t *testing.T) {
			checkCDFX(t, f[0], f[1], f[2], externalDeviations)
		})
	}
}

// checkCDFX compares every instance of the CDFX file with the values read
// from a2l + data file and returns the number of instances.
func checkCDFX(t *testing.T, a2lFile, dataFile, cdfxFile string, deviations map[string]string) int {
	raw, err := os.ReadFile(cdfxFile)
	if err != nil {
		t.Fatal(err)
	}
	var ref cdfFile
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.CharsetReader = latin1Reader
	if err := dec.Decode(&ref); err != nil {
		t.Fatal(err)
	}
	var instances []cdfInstance
	for _, in := range ref.Instances {
		instances = append(instances, in.leaves("")...)
	}
	cd, err := ReadCalibration(a2lFile, dataFile)
	if err != nil {
		t.Fatal(err)
	}
	ok := 0
	for _, inst := range instances {
		inst := inst
		t.Run(inst.ShortName, func(t *testing.T) {
			if why, skip := deviations[inst.ShortName]; skip {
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
				want := strings.Join(strings.Fields(strings.Join(coded, "")), "")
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
	t.Logf("%d/%d CDFX instances match (%d documented deviation)", ok, len(instances), len(deviations))
	return len(instances)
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
