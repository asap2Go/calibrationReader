package a2l

import (
	"math"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/rs/zerolog/log"
)

var tokenList []string
var moduleCount uint32

// object counts seen by the tokenizer, used to presize the module maps
var characteristicCount, measurementCount, axisPtsCount int

type tokenGenerator struct {
	index int
}

func (tg *tokenGenerator) current() string {
	if tg.index <= len(tokenList)-1 {
		return tokenList[tg.index]
	} else {
		return emptyToken
	}
}

func (tg *tokenGenerator) next() string {
	if tg.index < len(tokenList)-1 {
		tg.index++
		return tokenList[tg.index]
	} else {
		return emptyToken
	}

}

func (tg *tokenGenerator) previous() {
	tg.index--
}

func buildTokenGeneratorFromString(str string) (tokenGenerator, error) {
	//initialize moduleCount to zero
	moduleCount = 0
	characteristicCount, measurementCount, axisPtsCount = 0, 0, 0

	//replace escaped quotation marks
	if strings.Contains(str, `\"`) {
		str = strings.ReplaceAll(str, `\"`, `'`)
	}

	tokenList = scanTokensParallel(str, numProc)
	countObjects(tokenList)
	tokenList = append(tokenList, emptyToken)
	tg := tokenGenerator{}
	tg.index = 0
	/*Set multithreading flag in accordance with the number of modules
	Currently there is no support for parsing multi-module files with multithreading enabled due to complexity reasons
	and minimal benefit due to overhead of detecting module borders and parser coordination / channel creation.*/
	if moduleCount > 1 {
		useMultithreading = false
		log.Info().Uint32("number of modules", moduleCount).Msg("multiple modules detected, parsing singlethreaded")
	} else {
		useMultithreading = true
		log.Info().Msg("only one module detected, parsing multithreaded")
	}
	return tg, nil
}

// wordScanner yields whitespace separated words of a string without copying.
// Words are substrings of the input, so no allocation happens per word.
type wordScanner struct {
	s   string
	pos int
	// special is true when the last returned word contains '"' or '/'
	special bool
}

// byte classes: 1 = whitespace, 2 = '"' or '/'
var byteClass = func() (t [256]uint8) {
	for _, c := range " \t\n\r\v\f" {
		t[c] = 1
	}
	t['"'], t['/'] = 2, 2
	return
}()

// next returns the next word or "" at the end of input.
func (w *wordScanner) next() string {
	s, i := w.s, w.pos
	for i < len(s) && byteClass[s[i]] == 1 {
		i++
	}
	start := i
	var cls uint8
	for i < len(s) {
		c := byteClass[s[i]]
		if c == 1 {
			break
		}
		cls |= c
		i++
	}
	w.pos = i
	w.special = cls&2 != 0
	return s[start:i]
}

// skipLine moves to the beginning of the next line.
func (w *wordScanner) skipLine() {
	i := strings.IndexByte(w.s[w.pos:], '\n')
	if i < 0 {
		w.pos = len(w.s)
		return
	}
	w.pos += i + 1
}

// tokenScanner splits an A2L text into tokens:
//   - words are separated by whitespace
//   - a word containing "//" drops the rest of the line (including the word)
//   - "/*" ... "*/" comments are skipped word-wise
//   - quoted text is joined with single spaces until the quotation marks are balanced
//   - "/begin X" and "/end X" are joined to one token
//
// Between two tokens the scanner has no state besides its position. Two
// scanners that start a token at the same offset therefore produce identical
// token streams from there on, which is what the parallel tokenizer relies on.
type tokenScanner struct {
	w  wordScanner
	sb strings.Builder
}

// nextToken returns the next token and the offset of its first byte; ok is false at the end.
func (ts *tokenScanner) nextToken() (tok string, start int, ok bool) {
	w := &ts.w
	t := w.next()
	for t != "" {
		start = w.pos - len(t)
		if !w.special {
			// fast path: plain word without quotes, comments or "/begin"/"/end"
			return t, start, true
		}
		lc := strings.Index(t, beginLineCommentToken)
		mlc := strings.Index(t, beginMultilineCommentToken)
		if qt := strings.IndexByte(t, '"'); qt >= 0 {
			if mlc != -1 && mlc < qt {
				t = skipComment(w, t)
				continue
			}
			if lc != -1 && lc < qt {
				w.skipLine()
				t = w.next()
				continue
			}
			quotes := strings.Count(t, quotationMarkToken)
			if quotes%2 == 0 {
				return t, start, true
			}
			ts.sb.Reset()
			ts.sb.WriteString(t)
			for {
				n := w.next()
				if n == "" {
					break
				}
				ts.sb.WriteByte(' ')
				ts.sb.WriteString(n)
				quotes += strings.Count(n, quotationMarkToken)
				if quotes%2 == 0 {
					break
				}
			}
			return ts.sb.String(), start, true
		}
		if lc != -1 {
			w.skipLine()
			t = w.next()
			continue
		}
		if mlc != -1 {
			t = skipComment(w, t)
			continue
		}
		if !strings.Contains(t, endMultilineCommentToken) && (strings.Contains(t, "/begin") || strings.Contains(t, "/end")) {
			n := w.next()
			if n == "" {
				return "", 0, false
			}
			return t + spaceToken + n, start, true
		}
		return t, start, true
	}
	return "", 0, false
}

// scanTokens tokenizes the whole string sequentially.
func scanTokens(str string, tl []string) []string {
	ts := tokenScanner{w: wordScanner{s: str}}
	for {
		t, _, ok := ts.nextToken()
		if !ok {
			return tl
		}
		tl = append(tl, t)
	}
}

// parallelMinSize is the input size from which tokenizing is split across goroutines.
var parallelMinSize = 1 << 20

type tokenChunk struct {
	tokens  []string
	offsets []int32 // start offset of each token
	endPos  int     // scanner position after the last token
}

// bytesPerToken is used to estimate token slice capacities; real A2L files
// have about 13 bytes per whitespace separated word and somewhat fewer tokens.
const bytesPerToken = 14

// scanTokensParallel tokenizes chunks of the input speculatively in parallel.
// Each chunk starts at a line start and assumes it is not inside a comment or
// string. When merging, the scanner of the preceding part continues past its
// chunk end until it starts a token at an offset where the next chunk also
// started one; from that point on both streams are identical, so the rest of
// the next chunk is taken over. If a chunk started inside a comment or string,
// its wrong leading tokens are thereby discarded automatically.
func scanTokensParallel(str string, workers int) []string {
	if workers < 2 || len(str) < parallelMinSize || len(str) > math.MaxInt32 {
		return scanTokens(str, make([]string, 0, len(str)/bytesPerToken+16))
	}
	bounds := make([]int, workers+1)
	bounds[workers] = len(str)
	for i := 1; i < workers; i++ {
		p := len(str) * i / workers
		if p < bounds[i-1] {
			p = bounds[i-1]
		}
		if nl := strings.IndexByte(str[p:], '\n'); nl >= 0 {
			p += nl + 1
		} else {
			p = len(str)
		}
		bounds[i] = p
	}
	chunks := make([]tokenChunk, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			lo, hi := bounds[i], bounds[i+1]
			ts := tokenScanner{w: wordScanner{s: str, pos: lo}}
			est := (hi-lo)/bytesPerToken + 16
			c := tokenChunk{tokens: make([]string, 0, est), offsets: make([]int32, 0, est)}
			for ts.w.pos < hi {
				t, start, ok := ts.nextToken()
				if !ok {
					break
				}
				if start >= hi {
					// token belongs to the next chunk; do not consume it
					ts.w.pos = start
					break
				}
				c.tokens = append(c.tokens, t)
				c.offsets = append(c.offsets, int32(start))
			}
			c.endPos = ts.w.pos
			chunks[i] = c
		}(i)
	}
	wg.Wait()

	// Determine the sequence of token segments (cheap, sequential): normally
	// just the chunks themselves; bridge tokens appear only when a chunk border
	// fell into a comment or string.
	segs := make([][]string, 0, 2*workers+1)
	segs = append(segs, chunks[0].tokens)
	ts := tokenScanner{w: wordScanner{s: str, pos: chunks[0].endPos}}
	eof := false
	for j := 1; j < workers && !eof; j++ {
		c := &chunks[j]
		var bridge []string
		for {
			save := ts.w.pos
			t, start, ok := ts.nextToken()
			if !ok {
				eof = true
				break
			}
			if start >= bounds[j+1] {
				// passed chunk j completely without meeting it (chunk inside a comment/string)
				ts.w.pos = save
				break
			}
			if k := searchInt32(c.offsets, int32(start)); k >= 0 {
				segs = append(segs, bridge, c.tokens[k:])
				bridge = nil
				ts.w.pos = c.endPos
				break
			}
			bridge = append(bridge, t)
		}
		if len(bridge) > 0 {
			segs = append(segs, bridge)
		}
	}
	if !eof {
		var tail []string
		for {
			t, _, ok := ts.nextToken()
			if !ok {
				break
			}
			tail = append(tail, t)
		}
		segs = append(segs, tail)
	}

	// copy all segments into the final slice in parallel
	total := 0
	for _, sg := range segs {
		total += len(sg)
	}
	tl := make([]string, total, total+1) // +1 for the end marker appended by the caller
	pos := 0
	for _, sg := range segs {
		if len(sg) == 0 {
			continue
		}
		wg.Add(1)
		go func(dst, src []string) {
			defer wg.Done()
			copy(dst, src)
		}(tl[pos:pos+len(sg)], sg)
		pos += len(sg)
	}
	wg.Wait()
	return tl
}

// searchInt32 returns the index of v in the ascending slice a, or -1.
func searchInt32(a []int32, v int32) int {
	lo, hi := 0, len(a)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if a[mid] < v {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(a) && a[lo] == v {
		return lo
	}
	return -1
}

// countObjects sets the module and object counters from the token list.
func countObjects(tl []string) {
	for _, t := range tl {
		if len(t) < 6 || t[0] != '/' || t[1] != 'b' {
			continue
		}
		switch t {
		case beginModuleToken:
			atomic.AddUint32(&moduleCount, 1)
		case "/begin CHARACTERISTIC":
			characteristicCount++
		case "/begin MEASUREMENT":
			measurementCount++
		case "/begin AXIS_PTS":
			axisPtsCount++
		}
	}
}

// skipComment skips a multiline comment that starts in word t and returns the next word after it.
func skipComment(w *wordScanner, t string) string {
	if strings.Contains(t, endMultilineCommentToken) {
		return w.next()
	}
	for {
		n := w.next()
		if n == "" {
			return ""
		}
		if strings.Contains(n, endMultilineCommentToken) {
			return w.next()
		}
	}
}

func isKeyword(str string) bool {
	//look whether the given string is contained in the list of
	//valid a2l tokens as defined in tokens.go
	_, exists := keywordMap[str]
	return exists
}

// mock function for testing purposes
func newTokenGenerator() tokenGenerator {
	// create a new token generator
	tok := tokenGenerator{}
	tok.index = 0
	return tok
}

func atLeast(n, min int) int {
	if n < min {
		return min
	}
	return n
}
