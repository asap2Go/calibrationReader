package srec19

import (
	"errors"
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
	testLogLevel.Set(slog.LevelDebug)
	hexPath := "../testing/ASAP2_Demo_V171_code.s19"
	h, err := ParseFromFile(hexPath)
	if err == nil {
		if h.Size() != 102720 {
			err = errors.New("wrong length of dataset")
			t.Fatalf("failed parsing with error: %s.", err)
		}
	} else {
		t.Fatalf("failed parsing with error: %s.", err)
	}
}

func BenchmarkParseFromFile(b *testing.B) {
	configureLogger()
	testLogLevel.Set(slog.LevelWarn)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		startTime := time.Now()
		hexPath := "../testing/ASAP2_Demo_V171_code.s19"
		h, err := ParseFromFile(hexPath)
		if err != nil {
			defaultLog.Get().Error("failed parsing with error:", "err", err)
			defaultLog.Get().Debug("length of data in hex file: " + fmt.Sprint(h.Size()))
		}
		endTime := time.Now()
		elapsed := endTime.Sub(startTime)
		defaultLog.Get().Warn("time for parsing srec19 bench file: " + fmt.Sprint(elapsed.Milliseconds()) + "[ms]")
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

// configureLogger lets the package log to the file srec19_test.log and to stdout,
// with the time and the place in the source. The file is created anew by
// the first call of a test run.
func configureLogger() error {
	testLog.once.Do(func() {
		file, err := os.Create("srec19_test.log")
		if err != nil {
			testLog.err = err
			return
		}
		options := &slog.HandlerOptions{Level: testLogLevel, AddSource: true}
		SetLogger(slog.New(slog.NewTextHandler(io.MultiWriter(file, os.Stdout), options)))
	})
	return testLog.err
}
