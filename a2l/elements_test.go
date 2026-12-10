package a2l

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func findProperty(props []Property, name string) *Property {
	for i := range props {
		if props[i].Name == name {
			return &props[i]
		}
	}
	return nil
}

func TestElementsOfDemo(t *testing.T) {
	m := demoModule(t, "ASAP2_Demo_V171_allKeywords.a2l")
	counts := map[string]int{}
	list := m.Elements()
	for i, e := range list {
		counts[e.Kind]++
		if i > 0 && (list[i-1].Kind > e.Kind || list[i-1].Kind == e.Kind && list[i-1].Name > e.Name) {
			t.Fatalf("not sorted at %v", e)
		}
		if _, ok := m.Element(e.Kind, e.Name); !ok {
			t.Errorf("listed but not found: %v", e.ElementRef)
		}
	}
	want := map[string]int{
		"AXIS_PTS": 4, "BLOB": 2, "CHARACTERISTIC": 112, "COMPU_METHOD": 20, "COMPU_TAB": 4, "COMPU_VTAB": 3,
		"COMPU_VTAB_RANGE": 2, "FRAME": 1, "FUNCTION": 11, "GROUP": 16, "IF_DATA": 2, "INSTANCE": 9, "MEASUREMENT": 33,
		"MEMORY_SEGMENT": 1, "MOD_COMMON": 1, "MOD_PAR": 1, "RECORD_LAYOUT": 30, "SYSTEM_CONSTANT": 2, "TRANSFORMER": 4,
		"TYPEDEF_AXIS": 2, "TYPEDEF_BLOB": 1, "TYPEDEF_CHARACTERISTIC": 7, "TYPEDEF_MEASUREMENT": 1,
		"TYPEDEF_STRUCTURE": 3, "UNIT": 2, "USER_RIGHTS": 2, "VARIANT_CODING": 1,
	}
	if !reflect.DeepEqual(counts, want) {
		t.Errorf("kinds: %v", counts)
	}
	if _, ok := m.Element("CHARACTERISTIC", "missing"); ok {
		t.Error("found an object that does not exist")
	}
	if _, ok := m.Element("NO_SUCH_KIND", "x"); ok {
		t.Error("found an object of a kind that does not exist")
	}
}

func TestElementProperties(t *testing.T) {
	m := demoModule(t, "ASAP2_Demo_V171_allKeywords.a2l")

	e, _ := m.Element("CHARACTERISTIC", "ASAM.C.MAP.COM_AXIS.FIX_AXIS")
	if e.Description != "Map with 1x standard axis and 1x fix axis" {
		t.Errorf("description %q", e.Description)
	}
	if p := findProperty(e.Properties, "Deposit"); p == nil || p.Ref == nil || *p.Ref != (ElementRef{"RECORD_LAYOUT", "RL.FNC.SWORD.ROW_DIR"}) {
		t.Errorf("Deposit: %+v", p)
	}
	if findProperty(e.Properties, "Name") != nil || findProperty(e.Properties, "LongIdentifier") != nil {
		t.Error("name and long identifier are part of the element, not properties")
	}
	var axes []string
	for _, p := range e.Properties {
		if p.Name != "AXIS_DESCR" {
			continue
		}
		axes = append(axes, findProperty(p.Children, "Attribute").Value)
		if q := findProperty(p.Children, "InputQuantity"); q.Ref == nil || q.Ref.Kind != "MEASUREMENT" {
			t.Errorf("input quantity: %+v", q)
		}
		if findProperty(p.Children, "Attribute").Value == "COM_AXIS" {
			if q := findProperty(p.Children, "AXIS_PTS_REF"); q == nil || q.Ref == nil || *q.Ref != (ElementRef{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"}) {
				t.Errorf("AXIS_PTS_REF: %+v", q)
			}
		}
	}
	if !reflect.DeepEqual(axes, []string{"COM_AXIS", "FIX_AXIS"}) {
		t.Errorf("axes %v", axes)
	}
	// a keyword with one parameter carries it as its value
	if p := findProperty(e.Properties, "DISPLAY_IDENTIFIER"); p == nil || p.Value != "DI.ASAM.C.MAP.COM_AXIS.FIX_AXIS" || len(p.Children) != 0 {
		t.Errorf("DISPLAY_IDENTIFIER: %+v", p)
	}

	// a list of names has one child per name
	e, _ = m.Element("GROUP", "Group_Function_All")
	if p := findProperty(e.Properties, "SUB_GROUP"); p == nil || p.Value != "4" || len(p.Children) != 4 ||
		*p.Children[0].Ref != (ElementRef{"GROUP", "Group_Function_Virtual"}) {
		t.Errorf("SUB_GROUP: %+v", p)
	}
	// a keyword without parameters
	if p := findProperty(e.Properties, "ROOT"); p == nil || p.Value != "" || p.Children != nil {
		t.Errorf("ROOT: %+v", p)
	}

	// conversion tables list their entries
	e, _ = m.Element("COMPU_VTAB", "CM.TAB_VERB.DEFAULT_VALUE.REF")
	if p := findProperty(e.Properties, "Values"); p == nil || len(p.Children) != 3 ||
		p.Children[1].Name != "2" || p.Children[1].Value != "Square" {
		t.Errorf("COMPU_VTAB values: %+v", p)
	}
	e, _ = m.Element("COMPU_VTAB_RANGE", "CM.VTAB_RANGE.DEFAULT_VALUE.REF")
	if p := findProperty(e.Properties, "Values"); p == nil || len(p.Children) != 11 ||
		p.Children[2].Name != "4 ... 7" || p.Children[2].Value != "four_to_seven" {
		t.Errorf("COMPU_VTAB_RANGE values: %+v", p)
	}

	// the parts of a record layout follow their position in memory
	e, _ = m.Element("RECORD_LAYOUT", "RL.CUBOID.SWORD.SBYTE.DECR")
	var parts []string
	for _, p := range e.Properties {
		parts = append(parts, p.Name)
	}
	if !reflect.DeepEqual(parts, []string{"NO_AXIS_PTS_Z", "AXIS_PTS_Z", "FNC_VALUES"}) {
		t.Errorf("record layout: %v", parts)
	}

	// named parts carry their name as value and lead to their own element
	e, _ = m.Element("MOD_PAR", "MOD_PAR")
	if p := findProperty(e.Properties, "MEMORY_SEGMENT"); p == nil || p.Value != "extRam" || p.Ref == nil || p.Ref.Kind != "MEMORY_SEGMENT" {
		t.Errorf("MEMORY_SEGMENT: %+v", p)
	}
	if p := findProperty(e.Properties, "EPK"); p == nil || p.Value != "EPROM identifier test" {
		t.Errorf("EPK: %+v", p)
	}
	if e, ok := m.Element("MEMORY_SEGMENT", "extRam"); !ok || findProperty(e.Properties, "Address").Value != "0x30000" {
		t.Errorf("memory segment: %+v", e)
	}

	// IF_DATA is structured along the A2ML block, or shown as its words
	e, _ = m.Element("MEASUREMENT", "ASAM.M.MATRIX_DIM_16.UBYTE.IDENTICAL")
	p := findProperty(e.Properties, "IF_DATA")
	if p == nil || p.Value != "ETK" || findProperty(findProperty(findProperty(p.Children, "ETK").Children, "KP_BLOB").Children, "RASTER").Value != "4" {
		t.Errorf("IF_DATA of a measurement: %+v", p)
	}
	e, _ = m.Element("MEMORY_SEGMENT", "extRam")
	p = findProperty(e.Properties, "IF_DATA")
	if p == nil || findProperty(p.Children, "Words") == nil || findProperty(p.Children, "Words").Value != "ADDRESS_MAPPING 0x4000 0x6000 0x0200" {
		t.Errorf("IF_DATA without description: %+v", p)
	}
	if e, ok := m.Element("IF_DATA", "ETK"); !ok || findProperty(e.Properties, "ETK") == nil {
		t.Errorf("IF_DATA of the module: %+v", e)
	}
}

// Every keyword shown as a property is a keyword of the file it was read
// from, so the names derived from the struct fields are the real ones.
func TestElementKeywordNames(t *testing.T) {
	text, err := os.ReadFile("../testing/ASAP2_Demo_V171_allKeywords.a2l")
	if err != nil {
		t.Fatal(err)
	}
	words := map[string]bool{}
	for _, w := range strings.Fields(string(text)) {
		words[w] = true
	}
	keyword := regexp.MustCompile(`^[A-Z][A-Z0-9_]+$`)
	m := demoModule(t, "ASAP2_Demo_V171_allKeywords.a2l")
	seen := map[string]bool{}
	var check func(props []Property, inIfData bool)
	check = func(props []Property, inIfData bool) {
		for _, p := range props {
			if !inIfData && keyword.MatchString(p.Name) {
				seen[p.Name] = true
				if !words[p.Name] {
					t.Errorf("%s is not a keyword of the file", p.Name)
				}
			}
			check(p.Children, inIfData || p.Name == "IF_DATA")
		}
	}
	for _, info := range m.Elements() {
		if info.Kind == "IF_DATA" {
			continue
		}
		e, _ := m.Element(info.Kind, info.Name)
		check(e.Properties, false)
	}
	if len(seen) < 120 {
		t.Errorf("only %d different keywords seen", len(seen))
	}
}

// The tables name fields that exist, and every reference leads to an object
// that exists.
func TestElementReferences(t *testing.T) {
	types := map[string]reflect.Type{}
	var collect func(rt reflect.Type)
	collect = func(rt reflect.Type) {
		for rt.Kind() == reflect.Slice || rt.Kind() == reflect.Array || rt.Kind() == reflect.Map || rt.Kind() == reflect.Ptr {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct || types[rt.Name()] != nil || !strings.HasSuffix(rt.PkgPath(), "/a2l") {
			return
		}
		types[rt.Name()] = rt
		for i := 0; i < rt.NumField(); i++ {
			collect(rt.Field(i).Type)
		}
	}
	collect(reflect.TypeOf(Module{}))
	fields := map[string]bool{}
	for key := range referenceTargets {
		fields[key] = true
	}
	for key := range hiddenFields {
		fields[key] = true
	}
	for key := range propertyNames {
		fields[key] = true
	}
	for key := range fields {
		parts := strings.SplitN(key, ".", 2)
		rt, ok := types[parts[0]]
		if !ok {
			t.Errorf("%s: no such type", key)
			continue
		}
		if _, ok := rt.FieldByName(parts[1]); !ok {
			t.Errorf("%s: no such field", key)
		}
	}

	m := demoModule(t, "ASAP2_Demo_V171_allKeywords.a2l")
	refs := m.References()
	for target, from := range refs {
		if !m.hasElement(target.Kind, target.Name) {
			t.Errorf("reference to %v, which does not exist", target)
		}
		for i := 1; i < len(from); i++ {
			if from[i] == from[i-1] {
				t.Errorf("%v is named twice by %v", target, from[i])
			}
		}
	}
	var names []string
	for _, u := range refs[ElementRef{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"}] {
		if u.Kind == "CHARACTERISTIC" {
			names = append(names, u.Name)
		}
	}
	want := []string{"ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS", "ASAM.C.CURVE.COM_AXIS", "ASAM.C.CURVE.COM_AXIS_2",
		"ASAM.C.DEPENDENT.CURVE_4", "ASAM.C.DEPENDENT.MAP_4", "ASAM.C.MAP.COM_AXIS.FIX_AXIS", "ASAM.C.MAP.COM_AXIS.FIX_AXIS_2"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("characteristics on the common axis: %v", names)
	}
	if n := len(refs[ElementRef{"COMPU_METHOD", "CM.IDENTICAL"}]); n < 50 {
		t.Errorf("CM.IDENTICAL is used by %d objects", n)
	}
}

// The elements of an instance are objects of their own and can be named.
func TestElementReferenceToInstance(t *testing.T) {
	m := parseSnippet(t, `
/begin TYPEDEF_STRUCTURE S "" 4 /begin STRUCTURE_COMPONENT A T 0 /end STRUCTURE_COMPONENT /end TYPEDEF_STRUCTURE
/begin TYPEDEF_MEASUREMENT T "" UBYTE NO_COMPU_METHOD 0 0 0 255 /end TYPEDEF_MEASUREMENT
/begin INSTANCE I "" S 0x100 /end INSTANCE
/begin FUNCTION F "" /begin IN_MEASUREMENT I.A UNKNOWN /end IN_MEASUREMENT /end FUNCTION`)
	e, ok := m.Element("FUNCTION", "F")
	if !ok {
		t.Fatal("no function")
	}
	in := findProperty(e.Properties, "IN_MEASUREMENT")
	if in == nil || len(in.Children) != 2 {
		t.Fatalf("IN_MEASUREMENT: %+v", in)
	}
	if r := in.Children[0].Ref; r == nil || *r != (ElementRef{"MEASUREMENT", "I.A"}) {
		t.Errorf("I.A: %+v", in.Children[0])
	}
	if in.Children[1].Ref != nil || in.Children[1].Value != "UNKNOWN" {
		t.Errorf("a name without object: %+v", in.Children[1])
	}
	if e, _ := m.Element("INSTANCE", "I"); findProperty(e.Properties, "TypeDefName").Ref.Kind != "TYPEDEF_STRUCTURE" {
		t.Errorf("instance: %+v", e)
	}
}

// Strings are shown as they are meant: without their quotation marks and
// with their escape sequences resolved.
func TestUnquote(t *testing.T) {
	for in, want := range map[string]string{
		`"plain"`:                     "plain",
		`""`:                          "",
		`"hello \"world\" how"`:       `hello "world" how`,
		`"hello ""world"" how"`:       `hello "world" how`,
		`"ends with """`:              `ends with "`,
		`"it\'s"`:                     "it's",
		`"a\\b"`:                      `a\b`,
		`"line 1\r\nline 2\tend"`:     "line 1\r\nline 2\tend",
		`"1\min and 50\% and C:\dir"`: `1\min and 50\% and C:\dir`,
		`"lone \`:                     `"lone \`,
		`not quoted ""x""`:            `not quoted ""x""`,
	} {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%s) = %q, want %q", in, got, want)
		}
	}
	got := unquoteAll(` "first line" "second ""line""\r\n" "" "last \"one\""`)
	if want := []string{"first line", "second \"line\"\r\n", "", `last "one"`}; !reflect.DeepEqual(got, want) {
		t.Errorf("unquoteAll: %q", got)
	}
	if got := unquoteAll(` "closed" "open`); !reflect.DeepEqual(got, []string{"closed"}) {
		t.Errorf("unquoteAll with an open string: %q", got)
	}
}

// The text of an annotation is its lines, and what a file says outside
// its modules is available as well.
func TestAnnotationTextAndFileProperties(t *testing.T) {
	m := demoModule(t, "ASAP2_Demo_V171_allKeywords.a2l")
	e, _ := m.Element("CHARACTERISTIC", "ASAM.C.SCALAR.UWORD.IDENTICAL")
	annotation := findProperty(e.Properties, "ANNOTATION")
	if annotation == nil {
		t.Fatal("no ANNOTATION")
	}
	if text := findProperty(annotation.Children, "ANNOTATION_TEXT"); text == nil || text.Value != "Test the A2L annotation" {
		t.Errorf("ANNOTATION_TEXT: %+v", text)
	}
	var d describer
	lines := annotationText{annotationText: ` "one\r\n" "two" "three"`, annotationTextSet: true}
	if got := d.appendKeyword(nil, fieldInfo{name: "ANNOTATION_TEXT"}, reflect.ValueOf(lines)); len(got) != 1 || got[0].Value != "one\r\ntwo\nthree" {
		t.Errorf("several lines: %+v", got)
	}

	a, err := ParseFromFile("../testing/ASAP2_Demo_V171_allKeywords.a2l")
	if err != nil {
		t.Fatal(err)
	}
	want := []Property{
		{Name: "ASAP2_VERSION", Value: "1.71"},
		{Name: "A2ML_VERSION", Value: "1.31"},
		{Name: "PROJECT", Value: "ASAP2_Example", Children: []Property{
			{Name: "HEADER", Children: []Property{
				{Name: "Comment", Value: "ASAP2 Example File"},
				{Name: "VERSION", Value: "V1.7.1"},
				{Name: "PROJECT_NO", Value: "P2016_09_AE_MCD_2MC_BS_V1_7_1_main"},
			}},
			{Name: "MODULE", Value: "Example"},
		}},
	}
	if got := a.Properties(); !reflect.DeepEqual(got, want) {
		t.Errorf("properties of the file: %+v", got)
	}
}
