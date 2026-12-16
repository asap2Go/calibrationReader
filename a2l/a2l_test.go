package a2l

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"
)

func TestParseFromFile(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	a2lPath := "../testing/ASAP2_Demo_V171_allKeywords_noBOM.a2l"
	startTime := time.Now()
	a, err := ParseFromFile(a2lPath)
	if err != nil {
		t.Fatalf("failed parsing with error: %s.", err)
	}
	endTime := time.Now()
	elapsed := endTime.Sub(startTime)
	log.Debug("finished parsing:", "project name", a.Project.Name)
	log.Debug("time for parsing a2l test file: " + fmt.Sprint(elapsed.Milliseconds()) + "[ms]")
}

func TestMapify(t *testing.T) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	a2lPath := "../testing/ASAP2_Demo_V171_allKeywords_noBOM.a2l"
	a, err := ParseFromFile(a2lPath)
	if err != nil {
		t.Fatalf("failed parsing with error: %s.", err)
	}
	startTime := time.Now()
	_, err = a.toHashMap()
	if err != nil {
		t.Fatalf("failed to convert a2l struct into hashmap %s.", err)
	}
	endTime := time.Now()
	elapsed := endTime.Sub(startTime)

	log.Debug("finished parsing:", "project name", a.Project.Name)
	log.Debug("time for parsing a2l test file: " + fmt.Sprint(elapsed.Milliseconds()) + "[ms]")
}

func BenchmarkParseFromFile(b *testing.B) {
	configureLogger()
	testLogLevel.Set(slog.LevelError)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a2lPath := "../testing/ASAP2_Demo_V171_allKeywords_noBOM.a2l"
		startTime := time.Now()
		a, err := ParseFromFile(a2lPath)
		if err != nil {
			log.Error("failed parsing with error:", "err", err)
		}
		endTime := time.Now()
		elapsed := endTime.Sub(startTime)
		log.Debug("finished parsing:", "project name", a.Project.Name)
		log.Warn("time for parsing a2l bench file: " + fmt.Sprint(elapsed.Milliseconds()) + "[ms]")
	}
}

// testLogLevel is the level from which configureLogger lets the package
// log. The tests set it; what the parsers report about every keyword is at
// debug level.
var testLogLevel = new(slog.LevelVar)

var testLog struct {
	once sync.Once
	err  error
}

// configureLogger lets the package log to the file a2l_test.log and to stdout,
// with the time and the place in the source. The file is created anew by
// the first call of a test run.
func configureLogger() error {
	testLog.once.Do(func() {
		file, err := os.Create("a2l_test.log")
		if err != nil {
			testLog.err = err
			return
		}
		options := &slog.HandlerOptions{Level: testLogLevel, AddSource: true}
		log = slog.New(slog.NewTextHandler(io.MultiWriter(file, os.Stdout), options))
	})
	return testLog.err
}

// The tokens are package variables, so files given from several goroutines
// must be parsed one after the other.
func TestParseFromFileConcurrently(t *testing.T) {
	files := []string{"../testing/ASAP2_Demo_V171.a2l", "../testing/ASAP2_Demo_V171_allKeywords.a2l"}
	want := make([]int, len(files))
	for i, f := range files {
		a, err := ParseFromFile(f)
		if err != nil {
			t.Fatal(err)
		}
		want[i] = len(a.Project.Modules[0].Characteristics)
	}
	const rounds = 8
	errs := make(chan error, rounds*len(files))
	for r := 0; r < rounds; r++ {
		for i, f := range files {
			go func(i int, f string) {
				a, err := ParseFromFile(f)
				if err == nil && len(a.Project.Modules[0].Characteristics) != want[i] {
					err = fmt.Errorf("%s: %d characteristics, want %d", f, len(a.Project.Modules[0].Characteristics), want[i])
				}
				errs <- err
			}(i, f)
		}
	}
	for n := 0; n < rounds*len(files); n++ {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}
