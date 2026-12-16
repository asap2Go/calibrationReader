package a2l

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unsafe"

	"github.com/asap2Go/calibrationReader/v2/internal/fastio"
	"github.com/asap2Go/calibrationReader/v2/internal/options"
)

var (
	//useMultithreading generally enables multithreaded parsing of a2l-file.
	//will be automatically deactivated if the tokenizer recognizes that multiple modules are present.
	//deactivate for debugging.
	useMultithreading = true
	//numProc is the number of goroutines of the file being parsed (see
	//WithParallelism and SetParallelism).
	numProc = defaultParallelism()
	//parsing guards the tokens, which are package variables: one file is
	//parsed at a time, a second call waits. The logger and the number of
	//goroutines of that file (log, numProc) are part of this state.
	parsing sync.Mutex
	//parallelism is the number of goroutines set with SetParallelism, 0
	//for the default. It is read when a file starts, so it is atomic.
	parallelism atomic.Int64
)

func defaultParallelism() int {
	if n := parallelism.Load(); n > 0 {
		return int(n)
	}
	return runtime.GOMAXPROCS(0) * 2
}

// SetParallelism sets the number of goroutines the parser uses for the
// parallel tokenizer and module parser of the calls that do not bring
// their own with WithParallelism. n <= 0 restores the default, two per
// processor (GOMAXPROCS). It may be called at any time: a file that is
// being parsed keeps the number it started with.
func SetParallelism(n int) {
	if n < 0 {
		n = 0
	}
	parallelism.Store(int64(n))
}

// beginParse takes over the settings of a call for the file that is
// parsed next. The caller holds parsing.
func beginParse(s options.Settings) {
	log = s.Log(&defaultLog)
	numProc = s.Parallelism
	if numProc == 0 {
		numProc = defaultParallelism()
	}
}

// A2L is the main struct returned by the a2l package.
// it contains all datatypes parsed from the .a2l file
type A2L struct {
	Asap2Version asap2Version
	A2mlVersion  a2mlVersion
	Project      Project
}

// toHashMap recursively generates a HashMap of all structs and their values in the a2l struct
// potentially useful if goPy is used to build a python library of calibrationReader
// Warnings returns the warnings of all modules (see Module.Warnings). With
// several modules every text begins with the name of its module.
func (a *A2L) Warnings() []string {
	var w []string
	for i := range a.Project.Modules {
		m := &a.Project.Modules[i]
		for _, text := range m.warnings {
			if len(a.Project.Modules) > 1 {
				text = "MODULE " + m.Name + ": " + text
			}
			w = append(w, text)
		}
	}
	return w
}

func (a *A2L) toHashMap() (map[string]interface{}, error) {
	var m map[string]interface{}
	bytes, err := json.Marshal(a)
	if err != nil {
		defaultLog.Get().Error("could not serialize a2l struct into json", "err", err)
		return m, err
	}
	err = json.Unmarshal(bytes, &m)
	if err != nil {
		defaultLog.Get().Error("could not deserialize json into hashmap", "err", err)
		return m, err
	}
	return m, err
}

// ReadFile reads a description file (A2L). It may be called from several
// goroutines; the files are parsed one after the other. A file that the
// parser cannot read completely is an error: nil is returned with it.
func ReadFile(path string, opts ...Option) (*A2L, error) {
	a, err := ParseFromFile(path, opts...)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ParseFromFile reads a description file, as ReadFile does, and returns the
// result as a value; with an error it holds what was read up to it. This
// is how the function works in version 1.
func ParseFromFile(filepath string, opts ...Option) (A2L, error) {
	var err error
	var text string
	var tg tokenGenerator
	var a A2L

	parsing.Lock()
	defer parsing.Unlock()
	beginParse(settingsOf(opts))
	startTime := time.Now()
	//read a2l file from a text file
	text, err = readFileToString(filepath)
	if err != nil {
		log.Error("a2l file could not be read:", "err", err)
		return a, err
	}
	//divide a2l file into individual tokens
	tg, err = buildTokenGenerator(text, true)
	if err != nil {
		log.Error("could not create tokens from a2l file:", "err", err)
		return a, err
	}
	//then parse the tokens created by the tokenizer
	a, err = parseA2l(&tg)
	//the token list is a package global; release it so it does not keep
	//several MB of token headers alive for the lifetime of the program
	releaseTokens()
	if err != nil {
		log.Error("failed parsing with error:", "err", err)
		return a, err
	}

	log.Debug("finished parsing:", "project name", a.Project.Name)
	endTime := time.Now()
	elapsed := endTime.Sub(startTime)
	log.Debug("time for parsing file: " + fmt.Sprint(elapsed.Milliseconds()))
	return a, nil
}

// parseA2l handles the parsing of the a2l struct.
// as opposed to ParseFromFile which also handles creation of the tokenizer and file reading, etc.
func parseA2l(tok *tokenGenerator) (A2L, error) {
	a2l := A2L{}
	var err error
forLoop:
	for {
		switch tok.current() {
		case asap2VersionToken:
			a2l.Asap2Version, err = parseASAP2Version(tok)
			if err != nil {
				log.Error("a2l asap2Version could not be parsed", "err", err)
				break forLoop
			} else {
				log.Debug("a2l asap2Version successfully parsed")
			}
		case a2mlVersionToken:
			a2l.A2mlVersion, err = parseA2MLVersion(tok)
			if err != nil {
				log.Error("a2l a2mlVersion could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("a2l a2mlVersion successfully parsed")
		case beginProjectToken:
			a2l.Project, err = parseProject(tok)
			if err != nil {
				log.Error("a2l project could not be parsed", "err", err)
				break forLoop
			}
			log.Debug("a2l project successfully parsed")
		default:
			if tok.current() == emptyToken {
				log.Debug("a2l parsed")
				break forLoop
			} else if isKeyword(tok.current()) {
				err = errors.New("unexpected token " + tok.current())
				log.Error("a2l could not be parsed", "err", err)
				break forLoop
			}
		}
		tok.next()
	}
	if err == nil && !a2l.Project.nameSet {
		err = errors.New("no PROJECT in the file")
		log.Error("a2l could not be parsed", "err", err)
	}
	return a2l, err
}

// readFileToString opens and reads a file, then returns a string value
func readFileToString(filepath string) (string, error) {
	bytesString, err := fastio.ReadFile(filepath)
	if err != nil {
		return "", err
	}
	cleanedStr := cleanBytesString(toUTF8(bytesString))
	return cleanedStr, nil
}

// cleanBytesString prepares the text of a file for the tokenizer, which
// finds the end of a string by counting quotation marks. An escaped
// quotation mark (a backslash before it) is therefore rewritten in its
// other form, two quotation marks, which keeps the count even. Every other
// escape sequence stays as it is; unquote resolves them when a string is
// read. Unprintable characters at both ends are removed. It works in place
// and returns a string that shares bs: the caller must not use bs
// afterwards.
func cleanBytesString(bs []byte) string {
	for i := bytes.IndexByte(bs, '\\'); i >= 0 && i+1 < len(bs); {
		if bs[i+1] == '"' {
			bs[i] = '"'
		}
		// the character after a backslash does not start a sequence
		next := bytes.IndexByte(bs[i+2:], '\\')
		if next < 0 {
			break
		}
		i += 2 + next
	}
	//view the bytes as string without copying the whole file
	str := bytesToString(bs)
	//remove unprintable chars at the start and end of the a2l file
	str = strings.TrimFunc(str, func(r rune) bool {
		return !unicode.IsGraphic(r)
	})
	return str
}

// bytesToString returns a string sharing the memory of b (no copy).
// b must not be modified afterwards.
func bytesToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return *(*string)(unsafe.Pointer(&b))
}
