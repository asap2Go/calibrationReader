package calibrationReader

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// logged returns a logger that writes lines of key=value pairs from the
// given level on into a buffer. The handler writes one line at a time,
// whichever goroutine logs.
func logged(level slog.Level) (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: level})), &buf
}

// The library must not log on its own, must not use or replace the default
// logger of log/slog, and must not create files in the working directory.
func TestSilentByDefault(t *testing.T) {
	SetLogger(nil)
	old := slog.Default()
	global, written := logged(slog.LevelDebug)
	slog.SetDefault(global)
	defer slog.SetDefault(old)
	os.Remove("calibReader.log")

	cd, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	if _, errs := cd.ReadAllValues(); len(errs) != 0 {
		t.Fatalf("%d values failed", len(errs))
	}
	// a file that is refused is an error that is returned, not one that is printed
	if _, err := ReadCalibration("testing/does_not_exist.a2l", "testing/ASAP2_Demo_V171.hex"); err == nil {
		t.Error("missing file not reported")
	}
	if written.Len() != 0 {
		t.Errorf("library wrote to the default logger: %.200s", written.String())
	}
	if slog.Default() != global {
		t.Error("library replaced the default logger")
	}
	if _, err := os.Stat("calibReader.log"); err == nil {
		t.Error("library created calibReader.log")
	}
}

// With a logger the parsers of all packages report through it, from several
// goroutines: errors at error level, what was put right at warn level and
// everything else at debug level.
func TestSetLogger(t *testing.T) {
	defer SetLogger(nil)
	levels := func(text string) map[string]int {
		n := map[string]int{}
		for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
			if i := strings.Index(line, "level="); i >= 0 {
				n[strings.Fields(line[i+len("level="):])[0]]++
			}
		}
		return n
	}

	// debug level: every keyword that is parsed
	logger, buf := logged(slog.LevelDebug)
	SetLogger(logger)
	// this description file defines an instance twice, which is a warning
	if _, err := ReadCalibration("testing/ASAP2_Demo_V171_allKeywords.a2l", "testing/ASAP2_Demo_V171.hex"); err != nil {
		t.Fatal(err)
	}
	if n := levels(buf.String()); n["DEBUG"] < 100 || n["WARN"] == 0 || n["INFO"] != 0 || n["ERROR"] != 0 {
		t.Errorf("log lines by level while a sound file is read: %v", n)
	}
	// info level, the default of a handler: none of that
	logger, buf = logged(slog.LevelInfo)
	SetLogger(logger)
	if _, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex"); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Errorf("log at info level while a sound file is read: %.300s", buf.String())
	}
	// an error is reported at warn level, with its cause, and returned
	logger, buf = logged(slog.LevelWarn)
	SetLogger(logger)
	if _, err := ReadCalibration("testing/does_not_exist.a2l", "testing/ASAP2_Demo_V171.hex"); err == nil {
		t.Fatal("missing file not reported")
	}
	if n := levels(buf.String()); n["ERROR"] == 0 || n["DEBUG"] != 0 || n["INFO"] != 0 || !strings.Contains(buf.String(), "err=") {
		t.Errorf("log of a file that is not there: %v\n%.300s", n, buf.String())
	}
	// a line of a data file that is no record is a warning that names the line
	damaged := filepath.Join(t.TempDir(), "damaged.hex")
	if err := os.WriteFile(damaged, []byte(":0100000011EE\ncut here\n:00000001FF\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	if _, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", damaged); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "level=WARN") || !strings.Contains(buf.String(), `line="cut here"`) {
		t.Errorf("log of a data file with a line that is no record: %.300s", buf.String())
	}
	// nil switches the log off again
	buf.Reset()
	SetLogger(nil)
	if _, err := ReadCalibration("testing/does_not_exist.a2l", "testing/ASAP2_Demo_V171.hex"); err == nil {
		t.Fatal("missing file not reported")
	}
	if buf.Len() != 0 {
		t.Errorf("log after it was switched off: %.200s", buf.String())
	}
}

// LogToFile writes warnings and errors, and where in the source they come
// from, and nothing below them.
func TestLogToFile(t *testing.T) {
	defer SetLogger(nil)
	path := filepath.Join(t.TempDir(), "reader.log")
	f, err := LogToFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex"); err != nil {
		t.Fatal(err)
	}
	_, err = ReadCalibration("testing/does_not_exist.a2l", "testing/ASAP2_Demo_V171.hex")
	f.Close()
	if err == nil {
		t.Fatal("missing file not reported")
	}
	content, _ := os.ReadFile(path)
	if text := string(content); !strings.Contains(text, "level=ERROR") || !strings.Contains(text, "source=") || strings.Contains(text, "level=DEBUG") {
		t.Errorf("log file: %q", content)
	}
	if _, err := LogToFile(filepath.Join(t.TempDir(), "no such folder", "reader.log")); err == nil {
		t.Error("a log file in a folder that is not there is no error")
	}
}

// A logger given to a call gets what the readers of both files report, the
// default logger nothing; nil keeps the call silent. SetLogger may change
// the default while other goroutines read files.
func TestWithLogger(t *testing.T) {
	fallback, fallbackBuf := logged(slog.LevelWarn)
	SetLogger(fallback)
	defer SetLogger(nil)
	given, givenBuf := logged(slog.LevelWarn)
	damaged := filepath.Join(t.TempDir(), "damaged.s19")
	if err := os.WriteFile(damaged, []byte("S107100001020304DE\ncut here\nS9030000FC\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCalibration("testing/ASAP2_Demo_V171_allKeywords.a2l", damaged, WithLogger(given), WithParallelism(2)); err != nil {
		t.Fatal(err)
	}
	if text := givenBuf.String(); !strings.Contains(text, "duplicate object names") || !strings.Contains(text, `line="cut here"`) || fallbackBuf.Len() != 0 {
		t.Errorf("the logger of the call got %.300q, the default %.300q", text, fallbackBuf.String())
	}
	givenBuf.Reset()
	if _, err := ReadDescription("testing/does_not_exist.a2l", WithLogger(given)); err == nil || !strings.Contains(givenBuf.String(), "level=ERROR") {
		t.Errorf("a description file that is not there: %v, logged %.300q", err, givenBuf.String())
	}
	givenBuf.Reset()
	if _, err := ReadDataFile(damaged, WithLogger(nil), Option{}); err != nil || fallbackBuf.Len() != 0 {
		t.Errorf("WithLogger(nil): %v, the default got %.300q", err, fallbackBuf.String())
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				SetLogger(fallback)
				return
			}
			if _, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex", WithParallelism(i)); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
}
