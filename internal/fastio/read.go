// Package fastio reads whole files with several goroutines.
package fastio

import (
	"io"
	"os"
	"runtime"
	"sync"
)

// parallelMinSize is the file size from which ReadFile uses several readers.
var parallelMinSize int64 = 4 << 20

// partSize is the minimum number of bytes per reader.
const partSize = 1 << 20

// ReadFile returns the content of the file. Large files are read by several
// goroutines, each with its own file handle (on Windows, concurrent reads
// through one handle are serialized), so copying from the page cache and
// faulting in the fresh buffer pages are spread over the cores.
func ReadFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := fi.Size()
	workers := runtime.GOMAXPROCS(0)
	if n := int(size / partSize); n < workers {
		workers = n
	}
	if !fi.Mode().IsRegular() || size < parallelMinSize || workers < 2 || int64(int(size)) != size {
		return os.ReadFile(path)
	}
	buf := make([]byte, size)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		lo, hi := size*int64(w)/int64(workers), size*int64(w+1)/int64(workers)
		wg.Add(1)
		go func(w int, lo, hi int64) {
			defer wg.Done()
			g := f
			if w > 0 {
				var err error
				if g, err = os.Open(path); err != nil {
					errs[w] = err
					return
				}
				defer g.Close()
			}
			_, errs[w] = g.ReadAt(buf[lo:hi], lo)
		}(w, lo, hi)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			if err == io.EOF {
				// the file shrank while reading; fall back to a plain read
				return os.ReadFile(path)
			}
			return nil, err
		}
	}
	// the file may have grown since Stat; keep the semantics of os.ReadFile
	var probe [1]byte
	if n, _ := f.ReadAt(probe[:], size); n > 0 {
		return os.ReadFile(path)
	}
	return buf, nil
}
