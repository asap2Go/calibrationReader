package a2l

import (
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

// everyParameter is a description file with the optional parameters
// that the demo files of the standard leave out.
const everyParameter = "testdata/every_parameter.a2l"

// tokensOf returns the tokens of a text.
func tokensOf(t testing.TB, text string) []string {
	t.Helper()
	if _, err := buildTokenGeneratorFromString(text); err != nil {
		t.Fatal(err)
	}
	defer releaseTokens()
	return tokens.strings()
}

// given walks what was parsed and notes, by type and field, what a
// file gave: a bool that says that a parameter was given (its name ends
// in Set) and is true, a list or map with an entry, and a field that is
// a struct with any of these, a text or a number inside. It reports
// whether v holds anything.
func given(v reflect.Value, seen map[string]bool) bool {
	any := false
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if !v.IsNil() {
			any = given(v.Elem(), seen)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			any = given(v.Index(i), seen) || any
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			any = given(iter.Value(), seen) || any
		}
	case reflect.Struct:
		t := v.Type()
		if t.PkgPath() != reflect.TypeOf(A2L{}).PkgPath() {
			return false // a lock or a counter, nothing of a file
		}
		for i := 0; i < v.NumField(); i++ {
			f, name := v.Field(i), t.Name()+"."+t.Field(i).Name
			inside := given(f, seen)
			switch {
			case f.Kind() == reflect.Bool && strings.HasSuffix(strings.ToLower(t.Field(i).Name), "set"):
				seen[name] = seen[name] || f.Bool()
				inside = f.Bool()
			case f.Kind() == reflect.Slice || f.Kind() == reflect.Map:
				seen[name] = seen[name] || f.Len() > 0
				inside = inside || f.Len() > 0
			case f.Kind() == reflect.Struct && f.Type().PkgPath() == t.PkgPath():
				seen[name] = seen[name] || inside
			}
			any = any || inside
		}
	case reflect.String:
		any = v.Len() > 0
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		any = v.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		any = v.Uint() != 0
	case reflect.Float32, reflect.Float64:
		any = v.Float() != 0
	}
	return any
}

// notFromFile are the fields that hold what the library works out and
// not what a file gives.
var notFromFile = map[string]bool{
	"Module.curvesOnAxis": true, "Module.errors": true, "Module.instanceErrors": true, "Module.instancePaths": true,
	// filled by GetRecordLayoutRelativePositions
	"RecordLayout.RelativePositions": true,
	// the values of an axis are read from the data file, not from the description
	"AxisPtsX.ValuesSet": true, "AxisPtsY.ValuesSet": true, "AxisPtsZ.ValuesSet": true, "AxisPts4.ValuesSet": true, "AxisPts5.ValuesSet": true,
}

// Every field the parser can fill is filled by one of the test files:
// the demo file with all keywords, or the file with the optional
// parameters that one leaves out. A parameter that is added to the
// parser without a file that has it shows up here.
func TestEveryParameterIsRead(t *testing.T) {
	seen := map[string]bool{}
	for _, name := range []string{"../testing/ASAP2_Demo_V171_allKeywords.a2l", everyParameter} {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		a, err := parseText(string(text), false)
		if err != nil {
			t.Fatal(name, err)
		}
		given(reflect.ValueOf(a), seen)
	}
	var missing []string
	for name, ok := range seen {
		if !ok && !notFromFile[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d of %d fields are given by no test file:\n%s", len(missing), len(seen), strings.Join(missing, "\n"))
	}
	for name := range notFromFile {
		if seen[name] {
			t.Errorf("%s is given by a file after all", name)
		}
	}
}

// leaves collects the texts and the numbers of what was parsed.
func leaves(v reflect.Value, texts map[string]bool, numbers map[float64]bool) {
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if !v.IsNil() {
			leaves(v.Elem(), texts, numbers)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			leaves(v.Index(i), texts, numbers)
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			leaves(iter.Key(), texts, numbers)
			leaves(iter.Value(), texts, numbers)
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			leaves(v.Field(i), texts, numbers)
		}
	case reflect.String:
		texts[strings.Trim(strings.TrimSpace(v.String()), `"`)] = true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		numbers[float64(v.Int())] = true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		numbers[float64(v.Uint())] = true
	case reflect.Float32, reflect.Float64:
		numbers[v.Float()] = true
	}
}

// Every number and every text of the file with every parameter is
// there once. Each of them is found in what was parsed, as the number
// or the text it is: none is dropped, and none is read as another.
func TestNoValueIsLost(t *testing.T) {
	text, err := os.ReadFile(everyParameter)
	if err != nil {
		t.Fatal(err)
	}
	a, err := parseText(string(text), false)
	if err != nil {
		t.Fatal(err)
	}
	texts, numbers := map[string]bool{}, map[float64]bool{}
	leaves(reflect.ValueOf(a), texts, numbers)
	checked, once := 0, map[string]bool{}
	for _, token := range tokensOf(t, string(text)) {
		if isKeyword(token) || token == readOnlyToken || token == readWriteToken || token == reservedToken {
			continue // the three are keywords that the list of keywords leaves out
		}
		checked++
		if n, err := strconv.ParseFloat(token, 64); err == nil {
			if !numbers[n] && !texts[token] {
				t.Errorf("the number %s is not in what was parsed", token)
			}
		} else if n, err := strconv.ParseInt(token, 0, 64); err == nil {
			if !numbers[float64(n)] && !texts[token] {
				t.Errorf("the number %s is not in what was parsed", token)
			}
		} else if !texts[strings.Trim(token, `"`)] {
			t.Errorf("the text %s is not in what was parsed", token)
		}
		if once[token] && (strings.HasPrefix(token, `"`) || strings.ContainsAny(token[:1], "0123456789-")) {
			t.Errorf("%s is in the file twice: a test could not tell the two apart", token)
		}
		once[token] = true
	}
	if checked < 350 {
		t.Errorf("%d values were looked for, the file has more than 350", checked)
	}
}

// silent turns the log of the package off for a test that makes the
// parser fail on purpose, many times.
func silent(t testing.TB) {
	old := log
	SetLogger(zerolog.Nop())
	t.Cleanup(func() { SetLogger(old) })
}

// A block that is cut off is refused, wherever it is cut: at the end of
// the file, and where the module ends in its middle. No parser may take
// what follows for one of its own parameters, or the lack of it for the
// end of its block.
func TestCutBlocksAreRefused(t *testing.T) {
	silent(t)
	cuts, accepted := 0, 0
	for _, name := range []string{demoFile, everyParameter} {
		text, err := readFileToString(name)
		if err != nil {
			t.Fatal(err)
		}
		blocks, err := moduleBlocks(text)
		if err != nil {
			t.Fatal(err)
		}
		for _, block := range blocks {
			toks := tokensOf(t, block)
			for len(toks) > 0 && toks[len(toks)-1] == emptyToken {
				toks = toks[:len(toks)-1] // what marks the end of the tokens
			}
			step := 1
			if len(toks) > 400 {
				step = 13 // the grammar of the interfaces and their data: 5000 tokens of one kind
			}
			for k := 1; k < len(toks); k += step {
				head := "ASAP2_VERSION 1 71\n/begin PROJECT p \"\"\n/begin MODULE m \"\"\n" + strings.Join(toks[:k], " ")
				for _, tail := range []string{"", "\n/end MODULE\n/end PROJECT\n"} {
					cuts++
					if _, err := parseText(head+tail, false); err == nil {
						if accepted++; accepted <= 20 {
							t.Errorf("%s: %s cut after %d of %d tokens (… %s) and followed by %q is read without an error", name, toks[0], k, len(toks), strings.Join(toks[atLeast(k-3, 0):k], " "), tail)
						}
					}
				}
			}
		}
	}
	if accepted > 0 || cuts < 10000 {
		t.Errorf("%d of %d cut files were read without an error", accepted, cuts)
	}
}

// A block of the module that is closed, with its first value missing: every
// value after it stands where another one is expected. The goroutines of the
// parallel parser each read their share of the module and report what they
// met, where the sequential parser stops at the first error. Both have to
// refuse the file.
func TestBrokenBlocksAreRefusedInParallel(t *testing.T) {
	silent(t)
	before := numProc
	SetParallelism(4)
	defer SetParallelism(before)
	// what has no values of its own in a fixed order
	free := map[string]bool{beginA2mlToken: true, beginIfDataToken: true}
	kinds := map[string]bool{}
	for _, name := range []string{demoFile, everyParameter} {
		text, err := readFileToString(name)
		if err != nil {
			t.Fatal(err)
		}
		blocks, err := moduleBlocks(text)
		if err != nil {
			t.Fatal(err)
		}
		for i, block := range blocks {
			toks := tokensOf(t, block)
			for len(toks) > 0 && toks[len(toks)-1] == emptyToken {
				toks = toks[:len(toks)-1]
			}
			kind := toks[0]
			if kinds[kind] || free[kind] {
				continue
			}
			// the closed blocks before and after it give the goroutines their shares
			around := func(broken string) string {
				return "ASAP2_VERSION 1 71\n/begin PROJECT p \"\"\n/begin MODULE m \"\"\n" +
					strings.Join(blocks[:i], "\n") + "\n" + broken + "\n" + strings.Join(blocks[i+1:], "\n") +
					"\n/end MODULE\n/end PROJECT\n"
			}
			if _, err := parseText(around(block), true); err != nil {
				t.Fatalf("%s: the file with the whole %s is refused: %v", name, kind, err)
			}
			broken := toks[0] + " " + strings.Join(toks[2:], " ")
			for _, parallel := range []bool{true, false} {
				if _, err := parseText(around(broken), parallel); err == nil {
					t.Errorf("%s: %s %s without its first value is read without an error (parallel: %v)", name, kind, toks[1], parallel)
				}
			}
			kinds[kind] = true
		}
	}
	if len(kinds) < 20 {
		t.Errorf("%d kinds of blocks were broken: %v", len(kinds), kinds)
	}
}
