package a2l

import (
	"strings"
	"testing"
)

func TestA2MLGrammar(t *testing.T) {
	g, err := parseA2MLGrammar(`
		/* a comment with "quotation marks" and a ; */
		struct Header {         // line comment
			uint;               /* version */
			char[32];
			long[2][3];
		};
		enum Mode { "OFF", "SLOW" = 5, "FAST", "NEG" = -1 };
		taggedstruct Options {
			"FLAG";
			"SIZE" ulong;
			"LIST" (uint)*;
			("ENTRY" struct Header)*;
			block "SUB" struct { enum Mode; };
			(block "MANY" uchar)*;
			block "REPEATED" (int64)*;
		};
		block "IF_DATA" taggedunion if_data {
			"FIRST" struct { struct Header; taggedstruct Options; };
			"SECOND";
			block "THIRD" double;
		};`)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Types) != 3 || len(g.Blocks) != 1 {
		t.Fatalf("%d types and %d blocks at the top level", len(g.Types), len(g.Blocks))
	}
	header, mode, options := g.Types[0], g.Types[1], g.Types[2]

	if header.Kind != A2MLStruct || header.Name != "Header" || len(header.Members) != 3 {
		t.Fatalf("Header: %+v", header)
	}
	if m := header.Members[0]; m.Type.Kind != A2MLPredefined || m.Type.Name != "uint" || m.Dims != nil || m.IsString() {
		t.Errorf("first member of Header: %+v", m)
	}
	if m := header.Members[1]; !m.IsString() || len(m.Dims) != 1 || m.Dims[0] != 32 {
		t.Errorf("char[32] must be a string: %+v", m)
	}
	if m := header.Members[2]; m.IsString() || len(m.Dims) != 2 || m.Dims[0] != 2 || m.Dims[1] != 3 || m.Type.Name != "long" {
		t.Errorf("long[2][3]: %+v", m)
	}

	wantEnum := []A2MLEnumerator{{"OFF", 0}, {"SLOW", 5}, {"FAST", 6}, {"NEG", -1}}
	if mode.Kind != A2MLEnum || len(mode.Enumerators) != len(wantEnum) {
		t.Fatalf("Mode: %+v", mode)
	}
	for i, e := range wantEnum {
		if mode.Enumerators[i] != e {
			t.Errorf("enumerator %d: %+v, want %+v", i, mode.Enumerators[i], e)
		}
	}

	type entry struct {
		tag                                   string
		block, member, memberRepeats, repeats bool
	}
	want := []entry{
		{"FLAG", false, false, false, false},
		{"SIZE", false, true, false, false},
		{"LIST", false, true, true, false},
		{"ENTRY", false, true, false, true},
		{"SUB", true, true, false, false},
		{"MANY", true, true, false, true},
		{"REPEATED", true, true, true, false},
	}
	if options.Kind != A2MLTaggedStruct || len(options.Tagged) != len(want) {
		t.Fatalf("Options: %+v", options)
	}
	for i, w := range want {
		e := options.Tagged[i]
		if got := (entry{e.Tag, e.Block, e.Member != nil, e.MemberRepeats, e.Repeats}); got != w {
			t.Errorf("entry %d: %+v, want %+v", i, got, w)
		}
	}
	// a reference is the type that was defined before, not a copy
	if options.Tagged[3].Member.Type != header {
		t.Error("struct Header in ENTRY is not the type defined at the top")
	}
	if options.Tagged[4].Member.Type.Members[0].Type != mode {
		t.Error("enum Mode in SUB is not the type defined at the top")
	}

	ifData := g.ifDataBlock("SECOND")
	if ifData == nil || !ifData.Block || ifData.Member.Type.Kind != A2MLTaggedUnion || ifData.Member.Type.Name != "if_data" {
		t.Fatalf("IF_DATA: %+v", ifData)
	}
	u := ifData.Member.Type
	if len(u.Tagged) != 3 || u.tagged("SECOND").Member != nil || !u.tagged("THIRD").Block || u.tagged("FOURTH") != nil {
		t.Errorf("entries of if_data: %+v", u.Tagged)
	}
	if first := u.tagged("FIRST").Member.Type; first.Members[0].Type != header || first.Members[1].Type != options {
		t.Error("members of FIRST are not the types defined at the top")
	}
}

// Spellings that the metalanguage does not allow but files in the field use.
func TestA2MLGrammarTolerated(t *testing.T) {
	g, err := parseA2MLGrammar(`
		block "IF_DATA" taggedunion {
			"X" struct {
				ulong;
				block "CFG" struct { uint; };
				"OLD" uint;
				taggedstruct {
					("RASTER" uchar; )*;
					"LIST" (uint; )*;
					"LAST" struct { uint; }
				};;
			}
		};`)
	if err != nil {
		t.Fatal(err)
	}
	x := g.Blocks[0].Member.Type.tagged("X").Member.Type
	if len(x.Members) != 4 {
		t.Fatalf("members of X: %d", len(x.Members))
	}
	for i, tag := range map[int]string{1: "CFG", 2: "OLD"} {
		m := x.Members[i].Type
		if m.Kind != A2MLTaggedStruct || len(m.Tagged) != 1 || m.Tagged[0].Tag != tag || m.Tagged[0].Block != (tag == "CFG") {
			t.Errorf("member %d of X: %+v", i, m)
		}
	}
	ts := x.Members[3].Type
	if len(ts.Tagged) != 3 || !ts.Tagged[0].Repeats || !ts.Tagged[1].MemberRepeats || ts.Tagged[2].Tag != "LAST" {
		t.Errorf("taggedstruct of X: %+v", ts.Tagged)
	}
	// such an entry in a struct is read from IF_DATA like any other entry
	root, err := g.DecodeIfData(IfData{name: "X", data: []string{"1", "/begin CFG", "2", "/end CFG", "OLD", "3", "RASTER", "4", "RASTER", "5"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := shape(root); got != "IF_DATA[X(1 CFG[2] OLD(3) RASTER(4) RASTER(5))]" {
		t.Errorf("decoded: %s", got)
	}
}

func TestA2MLGrammarScopes(t *testing.T) {
	// a type defined inside braces is known there ...
	if _, err := parseA2MLGrammar(`struct a { struct inner { uint; }; struct inner; };`); err != nil {
		t.Error(err)
	}
	// ... and a type can contain itself through a taggedstruct
	if _, err := parseA2MLGrammar(`taggedstruct tree { block "NODE" struct { uint; taggedstruct tree; }; };`); err != nil {
		t.Error(err)
	}
	// struct x and enum x are different types
	if _, err := parseA2MLGrammar(`struct x { uint; }; enum x { "A" }; struct y { struct x; enum x; };`); err != nil {
		t.Error(err)
	}
}

func TestA2MLGrammarErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"type used outside its braces", "struct a { struct inner { uint; }; };\nstruct inner;", "line 2: struct inner is used before it is defined"},
		{"type used before its definition", "struct a { struct b; };\nstruct b { uint; };", "line 1: struct b is used before it is defined"},
		{"wrong kind of type", `enum x { "A" }; struct y { struct x; };`, "struct x is used before it is defined"},
		{"unknown type", "struct a {\n uint;\n word;\n};", `line 3: expected a type, found "word"`},
		{"type without name and body", "struct;", "struct needs a name or a body"},
		{"missing brace", "struct a { uint;", `expected a type, found the end of the block`},
		{"missing semicolon before a closing brace", "struct a { uint; ulong };", ""},
		{"missing semicolon at the end", "struct a { uint; }", `expected ";", found the end of the block`},
		{"comment that is not closed", "struct a { uint; }; /* open", "line 1: comment is not closed"},
		{"text that is not closed", "block \"IF_DATA struct { uint; };", "text is not closed"},
		{"tag without quotation marks", "taggedstruct { FLAG; };", `expected a tag in quotation marks, found "FLAG"`},
		{"array size that is not a number", "struct a { char[n]; };", `expected a number, found "n"`},
		{"array size that is not whole", "struct a { char[1.5]; };", `"1.5" is not a whole number`},
		{"negative array size", "struct a { char[-1]; };", "array size -1 is out of range"},
		{"repetition without star", `taggedstruct { ("A" uint); };`, `expected "*", found ";"`},
		{"unexpected character", "struct a { uint; } #", `unexpected character '#'`},
	}
	for _, c := range cases {
		_, err := parseA2MLGrammar(c.src)
		if c.want == "" {
			// tolerated, see TestA2MLGrammarTolerated
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

func TestModuleA2ML(t *testing.T) {
	m := demoModule(t, "ASAP2_Demo_V171.a2l")
	g, err := m.A2ML()
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := m.A2ML(); again != g {
		t.Error("the A2ML block must be interpreted only once")
	}
	if len(g.Blocks) != 1 || g.Blocks[0].Tag != "IF_DATA" {
		t.Fatalf("blocks of the demo A2ML: %+v", g.Blocks)
	}
	u := g.Blocks[0].Member.Type
	for _, name := range []string{"XCP", "ETK", "CANAPE_EXT"} {
		if u.tagged(name) == nil {
			t.Errorf("interface %s is not described", name)
		}
	}
	// the XCP checksum types are part of the description of a segment
	var found bool
	var walk func(t *A2MLType, depth int)
	walk = func(t *A2MLType, depth int) {
		if depth > 30 {
			return
		}
		for i := range t.Enumerators {
			found = found || t.Enumerators[i] == A2MLEnumerator{"XCP_CRC_16_CITT", 8}
		}
		for i := range t.Members {
			walk(t.Members[i].Type, depth+1)
		}
		for i := range t.Tagged {
			if t.Tagged[i].Member != nil {
				walk(t.Tagged[i].Member.Type, depth+1)
			}
		}
	}
	walk(u.tagged("XCP").Member.Type, 0)
	if !found {
		t.Error(`enumerator "XCP_CRC_16_CITT" = 8 not found below XCP`)
	}

	var empty Module
	if _, err := empty.A2ML(); err == nil {
		t.Error("a module without A2ML block must be reported")
	}
	if _, err := empty.DecodeIfData(IfData{name: "XCP"}); err == nil {
		t.Error("IF_DATA cannot be decoded without A2ML block")
	}
}
