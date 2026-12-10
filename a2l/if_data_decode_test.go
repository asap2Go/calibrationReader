package a2l

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// allIfData returns every IF_DATA block of the module that the package gives
// access to.
func allIfData(m *Module) []IfData {
	out := m.IfData()
	for i := range m.ModPar.memorySegment {
		out = append(out, m.ModPar.memorySegment[i].ifData...)
	}
	for _, o := range m.Characteristics {
		out = append(out, o.ifData...)
	}
	for _, o := range m.Measurements {
		out = append(out, o.ifData...)
	}
	for _, o := range m.AxisPts {
		out = append(out, o.ifData...)
	}
	for _, o := range m.Functions {
		out = append(out, o.ifData...)
	}
	for _, o := range m.Groups {
		out = append(out, o.ifData...)
	}
	for _, o := range m.instances {
		out = append(out, o.ifData...)
	}
	return out
}

var ifDataErrorDetail = regexp.MustCompile(`"[^"]*"|\d+`)

// TestIfDataExternal decodes every IF_DATA block of the A2L files below
// REAL_A2L_DIR (one folder per data set) along the A2ML block of its file:
//
//	REAL_A2L_DIR=<folder> go test ./a2l -run TestIfDataExternal -v
//
// REAL_A2L_MAX limits the number of files.
func TestIfDataExternal(t *testing.T) {
	dir := os.Getenv("REAL_A2L_DIR")
	if dir == "" {
		t.Skip("REAL_A2L_DIR is not set")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*", "*.[aA]2[lL]"))
	if max, err := strconv.Atoi(os.Getenv("REAL_A2L_MAX")); err == nil && max < len(files) {
		files = files[:max]
	}
	if len(files) == 0 {
		t.Fatalf("no A2L files below %s", dir)
	}
	blocks, failed, noA2ML := 0, 0, 0
	byName := map[string][2]int{}
	kinds := map[string]int{}
	example := map[string]string{}
	for _, f := range files {
		a, err := ParseFromFile(f)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		for i := range a.Project.Modules {
			m := &a.Project.Modules[i]
			g, err := m.A2ML()
			if err != nil {
				if !m.a2ml.formatSpecificationSet {
					noA2ML++
					continue
				}
				kinds["A2ML: "+ifDataErrorDetail.ReplaceAllString(err.Error(), "#")]++
				example["A2ML: "+ifDataErrorDetail.ReplaceAllString(err.Error(), "#")] = f + ": " + err.Error()
				failed++
				continue
			}
			for _, id := range allIfData(m) {
				blocks++
				c := byName[id.name]
				c[0]++
				if _, err := g.DecodeIfData(id); err != nil {
					failed++
					c[1]++
					k := ifDataErrorDetail.ReplaceAllString(err.Error(), "#")
					kinds[k]++
					example[k] = f + ": " + err.Error() + " <- " + strings.Join(id.data, " ")
				}
				byName[id.name] = c
			}
		}
	}
	t.Logf("%d files, %d modules without A2ML, %d IF_DATA blocks, %d failed", len(files), noA2ML, blocks, failed)
	names := make([]string, 0, len(byName))
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t.Logf("  %-28s %9d blocks, %d failed", n, byName[n][0], byName[n][1])
	}
	ks := make([]string, 0, len(kinds))
	for k := range kinds {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool { return kinds[ks[i]] > kinds[ks[j]] })
	for _, k := range ks {
		ex := example[k]
		if len(ex) > 600 {
			ex = ex[:600] + " ..."
		}
		t.Logf("  %7d x %s\n            e.g. %s", kinds[k], k, ex)
	}
	for k, n := range kinds {
		if _, known := knownIfDataDeviations[k]; !known {
			t.Errorf("%d blocks: %s", n, k)
		}
	}
}

// knownIfDataDeviations lists, for the owner's data sets, the ways in which
// IF_DATA blocks contradict the A2ML block of their own file, with the
// numbers and quoted words of the message replaced by #.
var knownIfDataDeviations = map[string]string{
	// KP_BLOB 0x0 EXTERN 1: the A2ML block declares the address location
	// as uint (0 = intern, 1 = extern), the block writes the word
	"IF_DATA ETK: uint expected: # at word # is not described by the A#ML block": "",
	// the A2ML block declares the enumerator "WuP", the block writes WUP;
	// keywords are case sensitive
	"IF_DATA ASAP#B_KWP#: keyword of enum  expected: # at word # is not described by the A#ML block": "",
}

func demoModule(t *testing.T, file string) *Module {
	t.Helper()
	a, err := ParseFromFile("../testing/" + file)
	if err != nil {
		t.Fatal(err)
	}
	return &a.Project.Modules[0]
}

func texts(nodes []*IfDataNode) string {
	var out []string
	for _, n := range nodes {
		out = append(out, n.Text)
	}
	return strings.Join(out, " ")
}

// Every IF_DATA block of the demo files follows the A2ML block of its file.
// The files with all keywords also hold three blocks for the interfaces
// ASAP1B_KWP2000 and "DIM", which their A2ML block does not describe.
func TestDecodeIfDataDemoFiles(t *testing.T) {
	for f, undescribed := range map[string]int{"ASAP2_Demo_V171.a2l": 0, "ASAP2_Demo_V171_allKeywords.a2l": 3, "ASAP2_Demo_V171_allKeywords_noBOM.a2l": 3} {
		m := demoModule(t, f)
		ids := allIfData(m)
		if len(ids) < 30 {
			t.Errorf("%s: only %d IF_DATA blocks found", f, len(ids))
		}
		for _, id := range ids {
			_, err := m.DecodeIfData(id)
			switch {
			case err == nil:
			case strings.Contains(err.Error(), "at word 0 is not described") && (id.name == "ASAP1B_KWP2000" || id.name == `"DIM"`):
				undescribed--
			default:
				t.Errorf("%s: %v", f, err)
			}
		}
		if undescribed != 0 {
			t.Errorf("%s: number of blocks for interfaces without description is off by %d", f, -undescribed)
		}
	}
}

func TestDecodeIfDataDemoXCP(t *testing.T) {
	m := demoModule(t, "ASAP2_Demo_V171.a2l")
	var xcp, etk IfData
	for _, id := range m.IfData() {
		switch id.Name() {
		case "XCP":
			xcp = id
		case "ETK":
			etk = id
		}
	}
	root, err := m.DecodeIfData(xcp)
	if err != nil {
		t.Fatal(err)
	}
	if root.Kind != IfDataBlock || root.Tag != "IF_DATA" || len(root.Children) != 1 || root.Children[0].Tag != "XCP" {
		t.Fatalf("unexpected root: %+v", root)
	}
	pl := root.Find("PROTOCOL_LAYER")
	if pl == nil || pl.Kind != IfDataBlock {
		t.Fatal("PROTOCOL_LAYER not found as a block")
	}
	if got := texts(pl.Values()); got != "0x100 0x20 0x20 0x20 0x20 0x20 0x20 0x20 0x8 0x8 BYTE_ORDER_MSB_LAST ADDRESS_GRANULARITY_BYTE" {
		t.Errorf("PROTOCOL_LAYER values: %s", got)
	}
	if v, err := pl.Values()[0].Uint(); err != nil || v != 0x100 {
		t.Errorf("protocol layer version: %v, %v", v, err)
	}
	want := 0
	for _, tok := range xcp.Tokens() {
		if tok == "OPTIONAL_CMD" {
			want++
		}
	}
	cmds := pl.FindAll("OPTIONAL_CMD")
	if len(cmds) != want || want < 40 {
		t.Errorf("%d OPTIONAL_CMD entries decoded, %d written", len(cmds), want)
	}
	if c := cmds[0]; c.Kind != IfDataTag || texts(c.Values()) != "SET_REQUEST" || c.Values()[0].Kind != IfDataEnum {
		t.Errorf("first OPTIONAL_CMD: %+v", c)
	}
	events := root.Find("DAQ").FindAll("EVENT")
	if len(events) != 2 || events[1].Values()[0].Kind != IfDataString || events[1].Values()[0].Text != "extEvent" {
		t.Errorf("EVENT blocks: %d", len(events))
	}
	if v, err := root.Find("XCP_ON_CAN").Find("BAUDRATE").Values()[0].Uint(); err != nil || v != 500000 {
		t.Errorf("baud rate: %v, %v", v, err)
	}
	if root.Find("NO_SUCH_TAG").Find("BAUDRATE").Values() != nil {
		t.Error("a lookup below a missing group must be empty")
	}

	root, err = m.DecodeIfData(etk)
	if err != nil {
		t.Fatal(err)
	}
	src := root.FindAll("SOURCE")
	if len(src) != 5 || texts(src[4].Values()) != "100ms_sync 5 1" {
		t.Errorf("ETK SOURCE blocks: %d", len(src))
	}
	if qp := src[0].Find("QP_BLOB"); qp == nil || len(qp.Values()) != 15 {
		t.Errorf("QP_BLOB of the first SOURCE: %+v", qp)
	}
}

func TestDecodeIfDataDemoObjects(t *testing.T) {
	m := demoModule(t, "ASAP2_Demo_V171.a2l")
	seg := m.SegmentIfData("ECU_Code")
	if len(seg) != 1 || seg[0].Name() != "XCP" {
		t.Fatalf("IF_DATA of segment ECU_Code: %+v", seg)
	}
	root, err := m.DecodeIfData(seg[0])
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(root.Find("SEGMENT").Values()); got != "0x0 0x2 0x0 0x0 0x0" {
		t.Errorf("SEGMENT values: %s", got)
	}
	pages := root.FindAll("PAGE")
	if len(pages) != 2 || texts(pages[1].Values()) != "0x1 ECU_ACCESS_DONT_CARE XCP_READ_ACCESS_WITH_ECU_ONLY XCP_WRITE_ACCESS_WITH_ECU_ONLY" {
		t.Errorf("PAGE blocks: %d", len(pages))
	}
	if got := strings.Join(m.MemorySegmentNames(), " "); got != "ECU_Code ECU_Data ECU_Data_Instances TRANSFORMER_CALIBRATION" {
		t.Errorf("memory segments: %s", got)
	}
	if m.SegmentIfData("ECU_Data") != nil || m.SegmentIfData("no such segment") != nil {
		t.Error("segments without IF_DATA must return nothing")
	}

	ids := m.Measurements["ASAM.M.SCALAR.UBYTE.IDENTICAL"].IfData()
	if len(ids) != 1 {
		t.Fatalf("IF_DATA of the measurement: %d", len(ids))
	}
	root, err = m.DecodeIfData(ids[0])
	if err != nil {
		t.Fatal(err)
	}
	kp := root.Find("ETK").Find("KP_BLOB")
	if got := texts(kp.Values()); got != "0x13A00 INTERN 1" {
		t.Errorf("KP_BLOB values: %s", got)
	}
	if v, err := kp.Find("RASTER").Values()[0].Int(); err != nil || v != 2 {
		t.Errorf("RASTER: %v, %v", v, err)
	}
}

// decodeWith decodes the words of an IF_DATA block along an A2ML text.
func decodeWith(t *testing.T, aml string, words ...string) (*IfDataNode, error) {
	t.Helper()
	g, err := parseA2MLGrammar(aml)
	if err != nil {
		t.Fatal(err)
	}
	return g.DecodeIfData(IfData{name: words[0], data: words[1:]})
}

// shape renders a tree as text: groups as Tag(...), blocks as Tag[...].
func shape(n *IfDataNode) string {
	switch n.Kind {
	case IfDataString:
		return strconv.Quote(n.Text)
	case IfDataNumber, IfDataEnum:
		return n.Text
	}
	parts := make([]string, len(n.Children))
	for i, c := range n.Children {
		parts[i] = shape(c)
	}
	if n.Kind == IfDataBlock {
		return n.Tag + "[" + strings.Join(parts, " ") + "]"
	}
	return n.Tag + "(" + strings.Join(parts, " ") + ")"
}

const testAML = `
	block "IF_DATA" taggedunion {
		"A" struct {
			uint;
			char[20];
			float[2];
			enum { "ON", "OFF" };
			taggedstruct {
				"LIST" (uint)*;
				"FLAG";
				("PAIR" struct { int; int; })*;
				block "SUB" struct { uchar; taggedstruct { "DEEP" long; }; };
				block "MANY" (struct { uint; char[8]; })*;
				"CHOICE" taggedunion { "X" uint; "Y"; };
			};
		};
		"B" taggedstruct { "KP" struct { ulong; uint; }; };
	};`

func TestDecodeIfDataConstructs(t *testing.T) {
	cases := []struct {
		name  string
		words []string
		want  string
	}{
		{"struct with text, array and enum",
			[]string{"A", "1", `"two words"`, "1.5", "-2", "OFF"},
			`IF_DATA[A(1 "two words" 1.5 -2 OFF)]`},
		{"repeated member ends at the next entry",
			[]string{"A", "1", `""`, "0", "0", "ON", "LIST", "1", "0x2", "3", "FLAG", "LIST"},
			`IF_DATA[A(1 "" 0 0 ON LIST(1 0x2 3) FLAG() LIST())]`},
		{"repeated entry",
			[]string{"A", "1", `""`, "0", "0", "ON", "PAIR", "1", "2", "PAIR", "-3", "4"},
			`IF_DATA[A(1 "" 0 0 ON PAIR(1 2) PAIR(-3 4))]`},
		{"nested block",
			[]string{"A", "1", `""`, "0", "0", "ON", "/begin SUB", "7", "DEEP", "-9", "/end SUB", "FLAG"},
			`IF_DATA[A(1 "" 0 0 ON SUB[7 DEEP(-9)] FLAG())]`},
		{"block with a repeated struct",
			[]string{"A", "1", `""`, "0", "0", "ON", "/begin MANY", "1", `"a"`, "2", `"b"`, "/end MANY"},
			`IF_DATA[A(1 "" 0 0 ON MANY[1 "a" 2 "b"])]`},
		{"taggedunion",
			[]string{"A", "1", `""`, "0", "0", "ON", "CHOICE", "Y", "CHOICE", "X", "5"},
			`IF_DATA[A(1 "" 0 0 ON CHOICE(Y()) CHOICE(X(5)))]`},
		{"entry written as a block although it is declared without block",
			[]string{"B", "/begin KP", "0x10", "2", "/end KP"},
			`IF_DATA[B(KP[0x10 2])]`},
		{"empty taggedstruct",
			[]string{"B"},
			`IF_DATA[B()]`},
	}
	for _, c := range cases {
		root, err := decodeWith(t, testAML, c.words...)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got := shape(root); got != c.want {
			t.Errorf("%s:\n got  %s\n want %s", c.name, got, c.want)
		}
	}
}

func TestDecodeIfDataDeviations(t *testing.T) {
	cases := []struct {
		name    string
		words   []string
		want    string // what could be read
		wantErr string
	}{
		{"word instead of a number",
			[]string{"B", "KP", "0x0", "EXTERN"},
			`IF_DATA[B(KP(0x0))]`, `uint expected: "EXTERN" at word 3`},
		{"floating point number for a whole number",
			[]string{"B", "KP", "0x0", "1.5"},
			`IF_DATA[B(KP(0x0))]`, `uint expected: "1.5"`},
		{"keyword in the wrong case",
			[]string{"A", "1", `""`, "0", "0", "on"},
			`IF_DATA[A(1 "" 0 0)]`, `keyword of enum  expected: "on"`},
		{"block ends too early",
			[]string{"B", "KP", "0x0"},
			`IF_DATA[B(KP(0x0))]`, "the block ends too early"},
		{"word that the A2ML block does not describe",
			[]string{"B", "KP", "1", "2", "EXTRA"},
			`IF_DATA[B(KP(1 2))]`, `IF_DATA B: "EXTRA" at word 4`},
		{"unknown interface",
			[]string{"C", "1"},
			`IF_DATA[]`, `IF_DATA C: "C" at word 0`},
		{"wrong content of a block: reading goes on behind it",
			[]string{"A", "1", `""`, "0", "0", "ON", "/begin SUB", "x", "/begin SUB", "/end SUB", "/end SUB", "FLAG"},
			`IF_DATA[A(1 "" 0 0 ON SUB[] FLAG())]`, `uchar expected: "x" at word 7`},
		{"block that is not closed",
			[]string{"A", "1", `""`, "0", "0", "ON", "/begin SUB", "7"},
			`IF_DATA[A(1 "" 0 0 ON SUB[7])]`, "(and 1 more)"},
	}
	for _, c := range cases {
		root, err := decodeWith(t, testAML, c.words...)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: error %v, want it to contain %q", c.name, err, c.wantErr)
		}
		if got := shape(root); got != c.want {
			t.Errorf("%s:\n got  %s\n want %s", c.name, got, c.want)
		}
	}

	// a type that contains itself without reading a word must not loop
	_, err := decodeWith(t, `struct s { struct s; }; block "IF_DATA" struct s;`, "X")
	if err == nil || !strings.Contains(err.Error(), "nested too deeply") {
		t.Errorf("self-containing type: %v", err)
	}
	// no IF_DATA declaration at all
	_, err = decodeWith(t, `struct s { uint; };`, "X")
	if err == nil {
		t.Error("an A2ML block without IF_DATA must be reported")
	}
}

func TestIfDataNodeNumbers(t *testing.T) {
	n := &IfDataNode{Kind: IfDataNumber, Text: "0xFFFFFFFFFFFFFFFF"}
	if v, err := n.Uint(); err != nil || v != 1<<64-1 {
		t.Errorf("Uint: %v, %v", v, err)
	}
	if _, err := n.Int(); err == nil {
		t.Error("Int must report a value that does not fit")
	}
	if v, err := n.Float(); err != nil || v != 18446744073709551615.0 {
		t.Errorf("Float of a hexadecimal number: %v, %v", v, err)
	}
	n = &IfDataNode{Kind: IfDataNumber, Text: "-1.5e3"}
	if v, err := n.Float(); err != nil || v != -1500 {
		t.Errorf("Float: %v, %v", v, err)
	}
	var missing *IfDataNode
	if _, err := missing.Uint(); err == nil {
		t.Error("a missing node is not a number")
	}
	if _, err := (&IfDataNode{Kind: IfDataEnum, Text: "1"}).Int(); err == nil {
		t.Error("a keyword is not a number")
	}
}
