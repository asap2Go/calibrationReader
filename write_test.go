package calibrationReader

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/memory"
)

// checkMem refuses every write that would change a byte and records it:
// writing back what was read must not alter the image.
type checkMem struct {
	*memory.Image
	diffs []string
	who   string
}

func (c *checkMem) WriteBytes(addr uint32, b []byte) error {
	old, err := c.Image.ReadBytes(addr, uint32(len(b)))
	if err != nil {
		return err
	}
	if !bytes.Equal(old, b) && len(c.diffs) < 20 {
		c.diffs = append(c.diffs, fmt.Sprintf("%s @0x%X: % X -> % X", c.who, addr, old, b))
	}
	return nil
}

type roundTripStats struct {
	objects, rawOK, physOK, axesOK, stringsOK int
	notWritable                               map[string]int
	physDiff                                  []string
}

func errClass(err error) string {
	s := err.Error()
	if i := strings.Index(s, ": "); i >= 0 {
		s = s[i+2:]
	}
	for _, cut := range []string{" for value", " for ", " 0x", " \""} {
		if i := strings.Index(s, cut); i > 0 {
			s = s[:i]
		}
	}
	if len(s) > 70 {
		s = s[:70]
	}
	return s
}

// roundTrip writes every readable object back with the values just read:
// as internal values, as physical values, its STD_AXIS points and strings.
// Internal values must reproduce the image byte for byte.
func roundTrip(t *testing.T, a2lFile, dataFile string) roundTripStats {
	t.Helper()
	st := roundTripStats{notWritable: map[string]int{}}
	cd, err := ReadCalibration(a2lFile, dataFile)
	if err != nil {
		t.Fatalf("%s: %v", a2lFile, err)
	}
	m, _ := cd.Module()
	opt := a2l.WriteOptions{IgnoreLimits: true, IgnoreReadOnly: true, IgnoreMonotony: true}
	raw := &checkMem{Image: cd.Memory}
	phys := &checkMem{Image: cd.Memory}
	for _, name := range m.CalibrationObjectNames() {
		v, err := m.ReadValues(name, cd.Memory)
		if err != nil || v.Kind == "BLOB" {
			continue
		}
		st.objects++
		raw.who, phys.who = name, name
		if v.Kind == "ASCII" {
			if err := m.WriteString(name, raw, v.String, opt); err != nil {
				st.notWritable[errClass(err)]++
			} else {
				st.stringsOK++
			}
			continue
		}
		if v.RescalePairs != nil {
			st.notWritable["rescale axis"]++
			continue
		}
		if err := m.WriteRaw(name, raw, v.Raw, opt); err != nil {
			st.notWritable[errClass(err)]++
			continue
		}
		st.rawOK++
		before := len(phys.diffs)
		if err := m.WritePhys(name, phys, v.Phys, opt); err != nil {
			st.notWritable["phys: "+errClass(err)]++
		} else if len(phys.diffs) == before {
			st.physOK++
		}
		for d, ax := range v.Axes {
			if ax.Attribute != "STD_AXIS" {
				continue
			}
			if err := m.WriteAxisRaw(name, d, raw, ax.Raw, opt); err != nil {
				t.Errorf("%s axis %d: %v", name, d, err)
				continue
			}
			if err := m.WriteAxisPhys(name, d, phys, ax.Phys, opt); err != nil {
				st.notWritable["phys axis: "+errClass(err)]++
				continue
			}
			st.axesOK++
		}
	}
	for _, d := range raw.diffs {
		t.Errorf("internal values changed the image: %s", d)
	}
	// an unchanged image reproduces the data file byte for byte
	src, err := os.ReadFile(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	if out, changed, err := patchDataFile(src, cd.Memory); err != nil || changed != 0 || !bytes.Equal(out, src) {
		t.Errorf("%s: unchanged image rewrote %d records (%v)", dataFile, changed, err)
	}
	st.physDiff = phys.diffs
	return st
}

func (st roundTripStats) String() string {
	keys := make([]string, 0, len(st.notWritable))
	for k := range st.notWritable {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "%d objects: raw %d, phys %d, axes %d, strings %d identical", st.objects, st.rawOK, st.physOK, st.axesOK, st.stringsOK)
	for _, k := range keys {
		fmt.Fprintf(&b, "\n  not writable %5d  %s", st.notWritable[k], k)
	}
	for _, d := range st.physDiff {
		fmt.Fprintf(&b, "\n  phys differs: %s", d)
	}
	return b.String()
}

func TestWriteRoundTripDemo(t *testing.T) {
	for _, data := range []string{"testing/ASAP2_Demo_V171.hex", "testing/ASAP2_Demo_V171.s19"} {
		st := roundTrip(t, "testing/ASAP2_Demo_V171.a2l", data)
		t.Logf("%s\n%s", data, st)
		if st.rawOK < 80 {
			t.Errorf("only %d objects written", st.rawOK)
		}
	}
}

// Round trip over further data sets, which are not part of the repository:
// ROUNDTRIP_PAIRS=<file with alternating A2L and data file lines>
func TestWriteRoundTripExternal(t *testing.T) {
	list := os.Getenv("ROUNDTRIP_PAIRS")
	if list == "" {
		t.Skip("ROUNDTRIP_PAIRS not set")
	}
	f, err := os.Open(list)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" {
			lines = append(lines, s)
		}
	}
	total := roundTripStats{notWritable: map[string]int{}}
	for i := 0; i+1 < len(lines); i += 2 {
		st := roundTrip(t, lines[i], lines[i+1])
		total.objects += st.objects
		total.rawOK += st.rawOK
		total.physOK += st.physOK
		total.axesOK += st.axesOK
		total.stringsOK += st.stringsOK
		for k, v := range st.notWritable {
			total.notWritable[k] += v
		}
		if len(total.physDiff) < 20 {
			total.physDiff = append(total.physDiff, st.physDiff...)
		}
	}
	t.Logf("%d data sets\n%s", len(lines)/2, total)
}

func TestSaveData(t *testing.T) {
	for _, data := range []string{"testing/ASAP2_Demo_V171.hex", "testing/ASAP2_Demo_V171.s19"} {
		cd, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", data)
		if err != nil {
			t.Fatal(err)
		}
		m, _ := cd.Module()
		before, _ := cd.ReadAllValues()
		if _, err := cd.SaveData(data, data); err == nil {
			t.Fatal("original file overwritten")
		}
		const name = "ASAM.C.MAP.STD_AXIS.STD_AXIS"
		v := before[name]
		want := append([]float64(nil), v.Phys...)
		for i := range want {
			want[i] = float64(i + 1)
		}
		if err := m.WritePhys(name, cd.Memory, want, a2l.WriteOptions{}); err != nil {
			t.Fatal(err)
		}
		deps, err := m.UpdateDependents(cd.Memory, []string{name}, a2l.WriteOptions{})
		if err != nil || len(deps) == 0 {
			t.Fatalf("dependents: %v %v", deps, err)
		}
		out := t.TempDir() + "/changed" + data[len(data)-4:]
		changed, err := cd.SaveData(data, out)
		if err != nil || changed == 0 {
			t.Fatalf("SaveData: %d %v", changed, err)
		}
		// exactly the rewritten records differ from the original file
		a, _ := os.ReadFile(data)
		b, _ := os.ReadFile(out)
		la, lb := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
		diff := 0
		for i := range la {
			if i >= len(lb) || la[i] != lb[i] {
				diff++
			}
		}
		if len(la) != len(lb) || diff != changed {
			t.Errorf("%s: %d lines differ, %d records rewritten", data, diff, changed)
		}
		// the new file holds the new values; everything else is as before
		cd2, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", out)
		if err != nil {
			t.Fatal(err)
		}
		after, _ := cd2.ReadAllValues()
		// the DISCRETE variant of the map is declared at the same address
		touched := map[string]bool{name: true, name + ".DISCRETE": true}
		for _, d := range deps {
			touched[d] = true
		}
		for n, old := range before {
			if touched[n] {
				continue
			}
			if fmt.Sprint(old) != fmt.Sprint(after[n]) {
				t.Errorf("%s changed although it was not written", n)
			}
		}
		if got := after[name].Phys; fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
		t.Logf("%s: %d records rewritten, dependents %v", data, changed, deps)
	}
}
