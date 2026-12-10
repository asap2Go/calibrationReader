package a2l

import (
	"os"
	"strings"
	"testing"
)

// Token counts produced by the former line/field based tokenizer; the
// single-pass scanner must produce exactly the same token stream.
func TestTokenizerTokenCounts(t *testing.T) {
	for file, want := range map[string]int{
		"../testing/ASAP2_Demo_V171.a2l":             9825,
		"../testing/ASAP2_Demo_V171_allKeywords.a2l": 10421,
	} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := buildTokenGeneratorFromString(string(b)); err != nil {
			t.Fatal(err)
		}
		if got := tokenCount(); got != want {
			t.Errorf("%s: %d tokens, want %d", file, got, want)
		}
	}
}

func TestTokenizerCommentsAndStrings(t *testing.T) {
	in := "/begin MODULE m \"long  text\nacross lines\" // line comment\n a /* multi\n line */ b c/*x*/ \"x\"\n/end MODULE"
	if _, err := buildTokenGeneratorFromString(in); err != nil {
		t.Fatal(err)
	}
	want := []string{"/begin MODULE", "m", "\"long text across lines\"", "a", "b", "\"x\"", "/end MODULE", ""}
	if got := tokens.strings(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// An escaped quotation mark becomes two quotation marks, every other
// escape sequence stays, and the ends lose what cannot be printed.
func TestCleanBytesString(t *testing.T) {
	for in, want := range map[string]string{
		`a\"b`:                 `a""b`,
		`x\\y`:                 `x\\y`,
		`"ends with \\"`:       `"ends with \\"`,
		`\\\"`:                 `\\""`,
		"q\\\nz":               "q\\\nz",
		`ä\öü`:                 `ä\öü`,
		`end\`:                 `end\`,
		"plain":                "plain",
		`C:\temp\file "\"q\""`: `C:\temp\file """q"""`,
		"\x00\n keep \t\n\x01": " keep ",
	} {
		if got := cleanBytesString([]byte(in)); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

// A string with escaped quotation marks and words between them is one
// token, and reads as it was meant.
func TestTokenizerEscapedQuotationMarks(t *testing.T) {
	in := `/begin MODULE m "reset for \"repeat stop\" and ""more words"" \\" x "\"" /end MODULE`
	if _, err := buildTokenGeneratorFromString(in); err != nil {
		t.Fatal(err)
	}
	got := tokens.strings()
	want := []string{"/begin MODULE", "m", `"reset for ""repeat stop"" and ""more words"" \\"`, "x", `""""`, "/end MODULE", ""}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
	if text := unquote(got[2]); text != `reset for "repeat stop" and "more words" \` {
		t.Errorf("the string reads %q", text)
	}
}

// The parallel tokenizer must produce exactly the sequential token stream,
// independent of where the chunk borders fall (inside comments, strings, ...).
func TestParallelTokenizerMatchesSequential(t *testing.T) {
	old := parallelMinSize
	parallelMinSize = 0
	defer func() { parallelMinSize = old }()

	var adversarial strings.Builder
	for i := 0; i < 200; i++ {
		adversarial.WriteString("/begin CHARACTERISTIC c" + strings.Repeat("x", i%7) + "\n \"long\ndescription // not a comment\n /* neither */ end\"\n")
		adversarial.WriteString("/* comment spanning\n several\n lines with \"quotes\n and /begin keywords */ VALUE 0x1234\n")
		adversarial.WriteString("// line comment \"with quote\n 1 2 3 /*c*/ 4\n/end CHARACTERISTIC\n")
	}
	inputs := map[string]string{"adversarial": adversarial.String()}
	for _, f := range []string{"../testing/ASAP2_Demo_V171.a2l", "../testing/ASAP2_Demo_V171_allKeywords.a2l"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		inputs[f] = string(b)
	}
	for name, in := range inputs {
		want := scanTokens(in, nil)
		for workers := 2; workers <= 97; workers += 5 {
			store := scanTokensParallel(in, workers)
			got := store.strings()
			if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
				t.Fatalf("%s with %d workers: %d tokens, want %d", name, workers, len(got), len(want))
			}
		}
	}
}
