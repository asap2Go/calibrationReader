package a2l

import (
	"log/slog"
	"testing"
)

//create unit tests for the following functions: parseAlignmentWord
// - valid alignmentWord
// - empty alignmentWord
// - invalid alignmentWord
// - unexpected token

func TestParseAlignmentWord_Valid(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// valid alignmentWord
	tokenList = []string{emptyToken, "0"}
	tok := newTokenGenerator()
	_, err := parseAlignmentWord(&tok)
	if err != nil {
		t.Fatalf("failed parsing with error: %s.", err)
	}
}

func TestParseAlignmentWord_Empty(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// empty alignmentWord
	tokenList = []string{emptyToken, emptyToken}
	tok := newTokenGenerator()
	_, err := parseAlignmentWord(&tok)
	if err == nil {
		t.Fatalf("failed test with undetected error: %s.", err)
	}
}

func TestParseAlignmentWord_UnexpectedKeyword(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// invalid alignmentWord
	tokenList = []string{emptyToken, beginAnnotationToken}
	tok := newTokenGenerator()
	_, err := parseAlignmentWord(&tok)
	if err == nil {
		t.Fatalf("failed test with undetected error: %s.", err)
	}
}

func TestParseAlignmentWord_Invalid(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// invalid alignmentWord
	tokenList = []string{emptyToken, "3.876"}
	tok := newTokenGenerator()
	_, err := parseAlignmentWord(&tok)
	if err == nil {
		t.Fatalf("failed test with undetected error: %s.", err)
	}
}
