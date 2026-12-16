package a2l

import (
	"bytes"
	"log/slog"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// The logger of a call gets what the parser reports, the default logger
// gets it from the calls without one, and nil keeps a call silent.
func TestOptionLogger(t *testing.T) {
	const file = "../testing/ASAP2_Demo_V171.a2l"
	var given, fallback bytes.Buffer
	debug := &slog.HandlerOptions{Level: slog.LevelDebug}
	SetLogger(slog.New(slog.NewTextHandler(&fallback, debug)))
	defer SetLogger(nil)

	if _, err := ReadFile(file, WithLogger(slog.New(slog.NewTextHandler(&given, debug)))); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(given.String(), "finished parsing") || fallback.Len() != 0 {
		t.Errorf("the logger of the call got %d bytes, the default %d", given.Len(), fallback.Len())
	}
	given.Reset()
	if _, err := ParseFromFile(file); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fallback.String(), "finished parsing") || given.Len() != 0 {
		t.Errorf("without a logger of the call the default got %d bytes", fallback.Len())
	}
	fallback.Reset()
	if _, err := ReadFile(file, WithLogger(nil), Option{}); err != nil {
		t.Fatal(err)
	}
	if fallback.Len() != 0 {
		t.Errorf("WithLogger(nil) did not keep the call silent: %d bytes", fallback.Len())
	}
	a, err := ReadFile(filepath.Join(t.TempDir(), "none.a2l"), WithLogger(slog.New(slog.NewTextHandler(&given, nil))))
	if err == nil || a != nil || !strings.Contains(given.String(), "could not be read") {
		t.Errorf("a file that is not there: %v, %v, logged %q", a, err, given.String())
	}
}

// The number of goroutines does not change what is read, and files read
// at the same time, each with a logger of its own, do not log into the
// logger of another.
func TestOptionParallelism(t *testing.T) {
	const file = "../testing/ASAP2_Demo_V171_allKeywords.a2l"
	one, err := ReadFile(file, WithParallelism(1))
	if err != nil {
		t.Fatal(err)
	}
	SetParallelism(3)
	defer SetParallelism(0)
	var wg sync.WaitGroup
	logs := make([]bytes.Buffer, 4)
	results := make([]*A2L, len(logs))
	for i := range logs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			l := slog.New(slog.NewTextHandler(&logs[i], &slog.HandlerOptions{Level: slog.LevelDebug})).With("call", i)
			opts := []Option{WithLogger(l)}
			if i%2 == 0 {
				opts = append(opts, WithParallelism(i+2), WithParallelism(-1))
			}
			results[i], _ = ReadFile(file, opts...)
		}(i)
	}
	wg.Wait()
	for i := range logs {
		if results[i] == nil || len(results[i].Project.Modules) != len(one.Project.Modules) {
			t.Fatalf("call %d did not read the file", i)
		}
		if !reflect.DeepEqual(results[i].Project.Modules[0].Elements(), one.Project.Modules[0].Elements()) {
			t.Errorf("call %d read other objects than one goroutine does", i)
		}
		mark := " call=" + strconv.Itoa(i)
		for _, line := range strings.Split(strings.TrimSpace(logs[i].String()), "\n") {
			if !strings.Contains(line+" ", mark+" ") {
				t.Errorf("call %d logged a line of another call: %s", i, line)
				break
			}
		}
	}
}
