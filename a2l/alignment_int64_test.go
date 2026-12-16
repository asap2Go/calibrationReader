package a2l

import (
	"log/slog"
	"testing"
)

//create unit tests for the following functions: parseAlignmentInt64
// - valid alignmentInt64
// - empty alignmentInt64
// - invalid alignmentInt64
// - unexpected token

func TestParseAlignmentInt64_Valid(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// valid alignmentInt64
	tokenList = []string{emptyToken, "4"}
	tok := newTokenGenerator()
	_, err := parseAlignmentInt64(&tok)
	if err != nil {
		t.Fatalf("failed parsing with error: %s.", err)
	}
}

func TestParseAlignmentInt64_Empty(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// empty alignmentInt64
	tokenList = []string{emptyToken, emptyToken}
	tok := newTokenGenerator()
	_, err := parseAlignmentInt64(&tok)
	if err == nil {
		t.Fatalf("failed test with undetected error: %s.", err)
	}
}

func TestParseAlignmentInt64_UnexpectedKeyword(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// invalid alignmentInt64
	tokenList = []string{emptyToken, beginA2mlToken}
	tok := newTokenGenerator()
	_, err := parseAlignmentInt64(&tok)
	if err == nil {
		t.Fatalf("failed test with undetected error: %s.", err)
	}
}

func TestParseAlignmentInt64_Invalid(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	// invalid alignmentInt64
	tokenList = []string{emptyToken, "2.5"}
	tok := newTokenGenerator()
	_, err := parseAlignmentInt64(&tok)
	if err == nil {
		t.Fatalf("failed test with undetected error: %s.", err)
	}
}
