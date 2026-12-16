package a2l

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/internal/options"
)

// demoFile is the description file the fuzz targets take their first
// inputs from: it holds every keyword.
const demoFile = "../testing/ASAP2_Demo_V171_allKeywords_noBOM.a2l"

var beginOrEnd = regexp.MustCompile(`/(begin|end)\s+\w+`)

// moduleBlocks returns the blocks a description file holds directly inside
// its module: the characteristics, measurements, conversions and so on.
func moduleBlocks(text string) ([]string, error) {
	var blocks []string
	depth, start := 0, 0
	for _, m := range beginOrEnd.FindAllStringIndex(text, -1) {
		if strings.HasPrefix(text[m[0]:], "/begin") {
			if depth == 2 { // inside PROJECT and MODULE
				start = m[0]
			}
			depth++
			continue
		}
		depth--
		if depth < 0 {
			return nil, fmt.Errorf("an /end without /begin at byte %d", m[0])
		}
		if depth == 2 {
			blocks = append(blocks, text[start:m[1]])
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("%d blocks are not closed", depth)
	}
	return blocks, nil
}

// inModule writes a description file that holds nothing but the blocks.
func inModule(blocks ...string) string {
	return "ASAP2_VERSION 1 71\n/begin PROJECT p \"\"\n/begin MODULE m \"\"\n" + strings.Join(blocks, "\n") + "\n/end MODULE\n/end PROJECT\n"
}

// parseText parses the text of a description file with one goroutine or
// with several, with the logger and the number of goroutines that
// SetLogger and SetParallelism set.
func parseText(text string, parallel bool) (A2L, error) {
	beginParse(options.Settings{})
	tg, err := buildTokenGeneratorFromString(text)
	if err != nil {
		return A2L{}, err
	}
	if !parallel {
		useMultithreading = false
	}
	defer releaseTokens()
	return parseA2l(&tg)
}

// unlike returns the place where two parsed values differ, "" if they are
// alike. Functions are not compared: a compiled formula is one, and two
// functions are never equal.
func unlike(a, b reflect.Value, place string) string {
	if a.IsValid() != b.IsValid() || a.IsValid() && a.Type() != b.Type() {
		return place
	}
	if !a.IsValid() {
		return ""
	}
	switch a.Kind() {
	case reflect.Func:
		return ""
	case reflect.Ptr, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			if a.IsNil() != b.IsNil() {
				return place
			}
			return ""
		}
		return unlike(a.Elem(), b.Elem(), place)
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if where := unlike(a.Field(i), b.Field(i), place+"."+a.Type().Field(i).Name); where != "" {
				return where
			}
		}
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return fmt.Sprintf("%s (%d and %d values)", place, a.Len(), b.Len())
		}
		for i := 0; i < a.Len(); i++ {
			if where := unlike(a.Index(i), b.Index(i), fmt.Sprintf("%s[%d]", place, i)); where != "" {
				return where
			}
		}
	case reflect.Map:
		if a.Len() != b.Len() {
			return fmt.Sprintf("%s (%d and %d entries)", place, a.Len(), b.Len())
		}
		for _, k := range a.MapKeys() {
			if where := unlike(a.MapIndex(k), b.MapIndex(k), fmt.Sprintf("%s[%v]", place, k)); where != "" {
				return where
			}
		}
	case reflect.Bool:
		if a.Bool() != b.Bool() {
			return place
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if a.Int() != b.Int() {
			return place
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if a.Uint() != b.Uint() {
			return place
		}
	case reflect.Float32, reflect.Float64:
		if math.Float64bits(a.Float()) != math.Float64bits(b.Float()) {
			return place
		}
	case reflect.String:
		if a.String() != b.String() {
			return place
		}
	default:
		return place + " (" + a.Kind().String() + " is not compared)"
	}
	return ""
}

// Every block of the demo file is a description file of its own when it
// stands alone in a module, and so are several of them: these are the
// inputs FuzzParseA2L starts from.
func TestBlocksParseAlone(t *testing.T) {
	text, err := readFileToString(demoFile)
	if err != nil {
		t.Skip(err)
	}
	blocks, err := moduleBlocks(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) < 200 {
		t.Fatalf("%d blocks, the demo file has more than 200", len(blocks))
	}
	SetParallelism(4)
	defer SetParallelism(0)
	check := func(name, file string) {
		one, err := parseText(file, false)
		if err != nil {
			t.Fatalf("%s, one goroutine: %v", name, err)
		}
		many, err := parseText(file, true)
		if err != nil {
			t.Fatalf("%s, several goroutines: %v", name, err)
		}
		if where := unlike(reflect.ValueOf(one), reflect.ValueOf(many), "A2L"); where != "" {
			t.Fatalf("%s: one goroutine and several read %s differently", name, where)
		}
	}
	for _, b := range blocks {
		check(strings.Join(strings.Fields(b)[:3], " "), inModule(b))
	}
	check("the whole file", text)
	check("all blocks", inModule(blocks...))
}

// A description file is read alike by one goroutine and by several,
// whatever it holds: both refuse it, or both read the same.
//
// The inputs to start from are small: the blocks of the demo file one at
// a time and a few together. With a whole file as input (250 kB) a run
// did a hundred inputs in ten minutes: several goroutines do not run the
// same way twice, so the fuzzer took many inputs for new ones and spent
// its time making each of them smaller.
func FuzzParseA2L(f *testing.F) {
	f.Add(inModule())
	f.Add("ASAP2_VERSION 1 71\nA2ML_VERSION 1 31\n/begin PROJECT p \"a project\"\n/begin HEADER \"h\" VERSION \"1\" PROJECT_NO p1 /end HEADER\n/begin MODULE m \"\"\n/end MODULE\n/begin MODULE n \"\"\n/end MODULE\n/end PROJECT\n")
	if text, err := readFileToString(demoFile); err == nil {
		blocks, err := moduleBlocks(text)
		if err != nil {
			f.Fatal(err)
		}
		var small []string
		for _, b := range blocks {
			if len(b) <= 4096 { // the rest is the A2ML block and long lists
				small = append(small, b)
				f.Add(inModule(b))
			}
		}
		for i := 0; i+5 <= len(small); i += 20 {
			f.Add(inModule(small[i : i+5]...))
		}
	}
	SetParallelism(4)
	defer SetParallelism(0)
	f.Fuzz(func(t *testing.T, text string) {
		one, errOne := parseText(text, false)
		many, errMany := parseText(text, true)
		if (errOne == nil) != (errMany == nil) {
			t.Fatalf("one goroutine: %v, several: %v", errOne, errMany)
		}
		if errOne != nil {
			return
		}
		if where := unlike(reflect.ValueOf(one), reflect.ValueOf(many), "A2L"); where != "" {
			t.Fatalf("one goroutine and several read %s differently", where)
		}
	})
}

// quote writes a text as an A2L string, with the escape sequences of the
// data type string.
func quote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(s) + `"`
}

// Whatever a text holds, written as an A2L string it is read back as it
// was, alone and as one of several strings in a row.
func FuzzUnquote(f *testing.F) {
	for _, s := range []string{"", "plain", `say "hi"`, "tab\tand\nline\r", `back\slash`, `it's`, `"`, `\`, `\\"`, `""`, `a\nb`, "two\x00strings", "\x00", "ünïcödé"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if got := unquote(quote(s)); got != s {
			t.Errorf("unquote(%s) = %q, want %q", quote(s), got, s)
		}
		// the form of old description files: a quotation mark is doubled
		if !strings.Contains(s, `\`) {
			old := `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
			if got := unquote(old); got != s {
				t.Errorf("unquote(%s) = %q, want %q", old, got, s)
			}
		}
		// a text that is no string stays as it is, and no text gets longer
		got := unquote(s)
		if isString := len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"'; !isString && got != s {
			t.Errorf("unquote changed %q, which is no string, to %q", s, got)
		}
		if len(got) > len(s) {
			t.Errorf("unquote(%q) = %q is longer", s, got)
		}
		// several strings one after the other
		parts := strings.Split(s, "\x00")
		text := ""
		for _, p := range parts {
			text += " " + quote(p)
		}
		if all := unquoteAll(text); !reflect.DeepEqual(all, parts) {
			t.Errorf("unquoteAll(%s) = %q, want %q", text, all, parts)
		}
		unquoteAll(s) // any text: must not panic
	})
}

// A formula is text of a description file: whatever it holds, compiling
// and evaluating it must end with a value or an error, and the same input
// must give the same value again.
func FuzzCompileFormula(f *testing.F) {
	for _, s := range []string{
		"X1", "2 * X1", "X1 * X2 - X3", "X1 + 5", "X1 + sysc(System_Constant_1)", `"3*X1/100 + 22.7"`, "sin(X1) + pow(X2, 2)",
		"(X1 > 3) && !(X2 == 0) || X3", "X1 << 2 | X2 & 0xFF ^ ~X3", "sqrt(abs(X1)) / exp(log(X2))", "((((X1))))", "1e308 * 1e308", "X1 / 0", "",
	} {
		f.Add(s, 1.5)
	}
	constants := map[string]SystemConstant{
		"System_Constant_1": {Name: "System_Constant_1", Value: `"-3.45"`},
		"Text":              {Name: "Text", Value: `"Well done"`},
		"Loop":              {Name: "Loop", Value: `"sysc(Loop) + 1"`},
	}
	same := func(a, b float64) bool { return a == b || (math.IsNaN(a) && math.IsNaN(b)) }
	f.Fuzz(func(t *testing.T, formula string, x float64) {
		c, err := CompileFormula(formula, constants)
		if err != nil {
			return
		}
		first, firstErr := c.EvalX(x)
		if again, err := c.EvalX(x); !same(first, again) || (err == nil) != (firstErr == nil) {
			t.Errorf("%q with X = %v: %v, then %v", formula, x, first, again)
		}
		env := &FormulaEnv{Vars: map[string][]float64{"X": {x}, "X1": {x}, "X2": {x, 2}, "X3": {-x}}, SystemConstants: constants}
		c.Eval(env)
		EvalFormula(formula, env)
	})
}

// The A2ML block is text in a language of its own: reading it must end
// with a grammar or an error.
func FuzzA2MLGrammar(f *testing.F) {
	if a, err := ParseFromFile("../testing/ASAP2_Demo_V171.a2l"); err == nil && len(a.Project.Modules) > 0 {
		f.Add(a.Project.Modules[0].a2ml.formatSpecification)
	}
	for _, s := range []string{
		"",
		`block "IF_DATA" taggedunion if_data { "XCP" struct { uint; char[20]; }; };`,
		`struct S { taggedstruct { "A" uint; ("B" enum { "x" = 0, "y" = 1 })*; block "C" struct { float; double; }; }; }; block "IF_DATA" taggedunion { "S" struct S; };`,
		`/* comment */ enum e { "a", "b" = 5 }; // line`,
		`taggedunion u { "a" ; "b" taggedunion u; };`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		parseA2MLGrammar(src)
	})
}

// A string in a description file is read as it was meant, whatever it
// holds: the text of the file is prepared for the tokenizer, which finds
// the end of a string by counting quotation marks, the tokenizer returns
// the string as one token, and unquote gives the text. The tokenizer joins
// the words of a string with single spaces, so that is what comes back for
// white space inside a string (a space, a vertical tab or a form feed; the
// others are written as escape sequences here).
func FuzzStringOfFile(f *testing.F) {
	for _, s := range []string{"", "plain", `reset for "repeat stop" now`, `ends with "`, `"`, `\`, `C:\temp\new "dir"`, "a  b   c", " ", "tab\tand\nline", "ünïcödé €", `\"`, `""`, "\v", "a\f\v b", "see http://x.y/z", "a /* b */ c // d", "/begin MODULE", `/end MODULE "`} {
		f.Add(s)
	}
	spaces := regexp.MustCompile(`[ \v\f]+`)
	f.Fuzz(func(t *testing.T, s string) {
		written := quote(s)
		cleaned := cleanBytesString([]byte("x " + written + " y"))
		if strings.Count(cleaned, `"`)%2 != 0 {
			t.Fatalf("%s is prepared as %s: an odd number of quotation marks", written, cleaned)
		}
		if got := unquote(cleaned[2 : len(cleaned)-2]); got != s {
			t.Fatalf("%s is prepared as %s and reads %q, want %q", written, cleaned, got, s)
		}
		if _, err := buildTokenGeneratorFromString("/begin MODULE m " + written + " x /end MODULE"); err != nil {
			t.Fatal(err)
		}
		got := tokens.strings()
		if len(got) != 6 || got[1] != "m" || got[3] != "x" {
			t.Fatalf("%s: tokens %q", written, got)
		}
		if text, want := unquote(got[2]), spaces.ReplaceAllString(s, " "); text != want {
			t.Fatalf("%s is the token %s and reads %q, want %q", written, got[2], text, want)
		}
	})
}
