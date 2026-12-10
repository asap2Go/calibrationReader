package calibrationReader

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"
)

// The library must not log on its own, must not touch zerolog's global
// logger or level, and must not create files in the working directory.
func TestSilentByDefault(t *testing.T) {
	SetLogger(zerolog.Nop())
	var global bytes.Buffer
	oldLogger, oldLevel := zlog.Logger, zerolog.GlobalLevel()
	zlog.Logger = zerolog.New(&global)
	zerolog.SetGlobalLevel(zerolog.TraceLevel)
	defer func() {
		zlog.Logger = oldLogger
		zerolog.SetGlobalLevel(oldLevel)
	}()
	os.Remove("calibReader.log")

	cd, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	if _, errs := cd.ReadAllValues(); len(errs) != 0 {
		t.Fatalf("%d values failed", len(errs))
	}
	if global.Len() != 0 {
		t.Errorf("library wrote to the global zerolog logger: %.200s", global.String())
	}
	if zerolog.GlobalLevel() != zerolog.TraceLevel {
		t.Errorf("library changed the global log level to %v", zerolog.GlobalLevel())
	}
	if _, err := os.Stat("calibReader.log"); err == nil {
		t.Error("library created calibReader.log")
	}
}

func TestSetLogger(t *testing.T) {
	defer SetLogger(zerolog.Nop())
	oldLevel := zerolog.GlobalLevel()
	zerolog.SetGlobalLevel(zerolog.TraceLevel)
	defer zerolog.SetGlobalLevel(oldLevel)

	// info level: the parsers of all packages report through the logger,
	// from several goroutines, hence the synchronized writer
	var buf bytes.Buffer
	out := zerolog.SyncWriter(&buf)
	SetLogger(zerolog.New(out).Level(zerolog.InfoLevel))
	if _, err := ReadCalibration("testing/ASAP2_Demo_V171.a2l", "testing/ASAP2_Demo_V171.hex"); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(buf.String(), "\n"); n < 100 {
		t.Errorf("only %d log lines at info level", n)
	}
	// an error is reported at warn level, and returned
	buf.Reset()
	SetLogger(zerolog.New(out).Level(zerolog.WarnLevel))
	if _, err := ReadCalibration("testing/does_not_exist.a2l", "testing/ASAP2_Demo_V171.hex"); err == nil {
		t.Fatal("missing file not reported")
	}
	if !strings.Contains(buf.String(), `"level":"error"`) {
		t.Errorf("error not logged: %.200s", buf.String())
	}
	if strings.Contains(buf.String(), `"level":"info"`) {
		t.Error("info output at warn level")
	}
}

func TestLogToFile(t *testing.T) {
	defer SetLogger(zerolog.Nop())
	path := filepath.Join(t.TempDir(), "reader.log")
	f, err := LogToFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ReadCalibration("testing/does_not_exist.a2l", "testing/ASAP2_Demo_V171.hex")
	f.Close()
	if err == nil {
		t.Fatal("missing file not reported")
	}
	content, _ := os.ReadFile(path)
	if !strings.Contains(string(content), "ERROR") {
		t.Errorf("log file: %q", content)
	}
}
