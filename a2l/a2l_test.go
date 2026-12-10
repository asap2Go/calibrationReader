package a2l

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestParseFromFile(t *testing.T) {
	configureLogger()
	zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	a2lPath := "../testing/ASAP2_Demo_V171_allKeywords_noBOM.a2l"
	startTime := time.Now()
	a, err := ParseFromFile(a2lPath)
	if err != nil {
		t.Fatalf("failed parsing with error: %s.", err)
	}
	endTime := time.Now()
	elapsed := endTime.Sub(startTime)
	log.Info().Str("project name", a.Project.Name).Msg("finished parsing:")
	log.Info().Msg("time for parsing a2l test file: " + fmt.Sprint(elapsed.Milliseconds()) + "[ms]")
}

func TestMapify(t *testing.T) {
	configureLogger()
	zerolog.SetGlobalLevel(zerolog.ErrorLevel)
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

	log.Info().Str("project name", a.Project.Name).Msg("finished parsing:")
	log.Info().Msg("time for parsing a2l test file: " + fmt.Sprint(elapsed.Milliseconds()) + "[ms]")
}

func BenchmarkParseFromFile(b *testing.B) {
	configureLogger()
	zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a2lPath := "../testing/ASAP2_Demo_V171_allKeywords_noBOM.a2l"
		startTime := time.Now()
		a, err := ParseFromFile(a2lPath)
		if err != nil {
			log.Err(err).Msg("failed parsing with error:")
		}
		endTime := time.Now()
		elapsed := endTime.Sub(startTime)
		log.Info().Str("project name", a.Project.Name).Msg("finished parsing:")
		log.Warn().Msg("time for parsing a2l bench file: " + fmt.Sprint(elapsed.Milliseconds()) + "[ms]")
	}
}

// configureLogger adds a file logger, resets previous log file and does some formatting
func configureLogger() error {
	var err error
	var file *os.File
	file, err = os.Create("a2l_test.log")
	if err != nil {
		log.Error().Err(err).Msg("could not create calibration reader log-file")
		return err
	}
	fileWriter := zerolog.ConsoleWriter{Out: file, NoColor: true, TimeFormat: time.StampMicro}
	consoleWriter := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.StampMicro}
	consoleWriter.FormatLevel = func(i interface{}) string {
		return strings.ToUpper(fmt.Sprintf("| %s |", i))
	}
	fileWriter.FormatLevel = func(i interface{}) string {
		return strings.ToUpper(fmt.Sprintf("| %s |", i))
	}
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMicro
	log = zerolog.New(zerolog.MultiLevelWriter(fileWriter, consoleWriter)).With().Timestamp().Caller().Logger()
	return nil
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
