package a2l

import (
	"strings"
	"sync"
	"sync/atomic"

	"github.com/rs/zerolog/log"
)

// tokenList is the legacy token representation; unit tests set it directly.
// The tokenizer fills tokens instead, which holds no pointers per token.
var tokenList []string
var tokens tokenStore
var moduleCount uint32

// object counts seen by the tokenizer, used to presize the module maps
var characteristicCount, measurementCount, axisPtsCount int

type tokenGenerator struct {
	index int
}

func (tg *tokenGenerator) current() string {
	if tg.index < tokenCount() {
		return tokenAt(tg.index)
	}
	return emptyToken
}

func (tg *tokenGenerator) next() string {
	if tg.index < tokenCount()-1 {
		tg.index++
		return tokenAt(tg.index)
	}
	return emptyToken
}

// tokSpan is one token: a substring of the source (off, n) or, when the
// extraBit is set in n, an entry of tokenStore.extra (index n&^extraBit).
// off is always the offset of the token's first byte in the source.
type tokSpan struct {
	off uint32
	n   uint32
}

const extraBit = 1 << 31

// tokenStore holds the token stream without a pointer per token, so the
// garbage collector does not need to scan millions of string headers.
type tokenStore struct {
	src   string
	spans []tokSpan
	extra []string // tokens that are not a contiguous substring of src (rare)
}

func (ts *tokenStore) at(i int) string {
	sp := ts.spans[i]
	if sp.n&extraBit != 0 {
		return ts.extra[sp.n&^extraBit]
	}
	return ts.src[sp.off : sp.off+sp.n]
}

// strings materializes all tokens (tests and debugging).
func (ts *tokenStore) strings() []string {
	out := make([]string, len(ts.spans))
	for i := range ts.spans {
		out[i] = ts.at(i)
	}
	return out
}

func tokenCount() int {
	if tokenList != nil {
		return len(tokenList)
	}
	return len(tokens.spans)
}

func tokenAt(i int) string {
	if tokenList != nil {
		return tokenList[i]
	}
	return tokens.at(i)
}

// releaseTokens frees the token stream after parsing.
func releaseTokens() {
	tokenList = nil
	tokens = tokenStore{}
	endModuleIndex = -1
	moduleObjectStarts = nil
}

func (tg *tokenGenerator) previous() {
	tg.index--
}

func buildTokenGeneratorFromString(str string) (tokenGenerator, error) {
	return buildTokenGenerator(str, false)
}

// buildTokenGenerator tokenizes str. cleaned reports that str went through
// cleanBytesString, which already removed every escaped character, so the
// search for escaped quotation marks can be skipped.
func buildTokenGenerator(str string, cleaned bool) (tokenGenerator, error) {
	//initialize moduleCount to zero
	moduleCount = 0
	characteristicCount, measurementCount, axisPtsCount = 0, 0, 0

	//replace escaped quotation marks
	if !cleaned && strings.Contains(str, `\"`) {
		str = strings.ReplaceAll(str, `\"`, `'`)
	}

	tokenList = nil
	tokens = scanTokensParallel(str, numProc)
	countObjects(&tokens, numProc)
	// end marker: an empty extra token
	tokens.spans = append(tokens.spans, tokSpan{off: uint32(len(str)), n: extraBit | uint32(len(tokens.extra))})
	tokens.extra = append(tokens.extra, emptyToken)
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
// Joined tokens (quoted text spanning several words, "/begin X") are returned as
// a substring of the source when the words are separated by exactly one space;
// otherwise a new string is built and owned is true.
func (ts *tokenScanner) nextToken() (tok string, start int, owned bool, ok bool) {
	w := &ts.w
	t := w.next()
	for t != "" {
		start = w.pos - len(t)
		if !w.special {
			// fast path: plain word without quotes, comments or "/begin"/"/end"
			return t, start, false, true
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
				return t, start, false, true
			}
			// join words until the quotation marks are balanced; stay a substring
			// of the source as long as every gap is a single space
			contiguous := true
			end := w.pos
			ts.sb.Reset()
			for {
				n := w.next()
				if n == "" {
					break
				}
				nStart := w.pos - len(n)
				if contiguous && (nStart != end+1 || w.s[end] != ' ') {
					contiguous = false
					ts.sb.WriteString(w.s[start:end])
				}
				if !contiguous {
					ts.sb.WriteByte(' ')
					ts.sb.WriteString(n)
				}
				end = w.pos
				quotes += strings.Count(n, quotationMarkToken)
				if quotes%2 == 0 {
					break
				}
			}
			if contiguous {
				return w.s[start:end], start, false, true
			}
			return ts.sb.String(), start, true, true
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
				return "", 0, false, false
			}
			if nStart := w.pos - len(n); nStart == start+len(t)+1 && w.s[start+len(t)] == ' ' {
				return w.s[start:w.pos], start, false, true
			}
			return t + spaceToken + n, start, true, true
		}
		return t, start, false, true
	}
	return "", 0, false, false
}

// scanTokens tokenizes the whole string sequentially into strings (reference
// implementation for tests).
func scanTokens(str string, tl []string) []string {
	ts := tokenScanner{w: wordScanner{s: str}}
	for {
		t, _, _, ok := ts.nextToken()
		if !ok {
			return tl
		}
		tl = append(tl, t)
	}
}

// parallelMinSize is the input size from which tokenizing is split across goroutines.
var parallelMinSize = 1 << 20

// bytesPerToken is used to estimate token slice capacities; real A2L files
// have about 13 bytes per whitespace separated word and somewhat fewer tokens.
const bytesPerToken = 14

// spanBuilder collects tokens of one part of the source as spans.
type spanBuilder struct {
	spans []tokSpan
	extra []string
}

func (b *spanBuilder) add(t string, start int, owned bool) {
	if owned {
		b.spans = append(b.spans, tokSpan{off: uint32(start), n: extraBit | uint32(len(b.extra))})
		b.extra = append(b.extra, t)
		return
	}
	b.spans = append(b.spans, tokSpan{off: uint32(start), n: uint32(len(t))})
}

type tokenChunk struct {
	spanBuilder
	endPos int // scanner position after the last token
}

// searchSpan returns the index of the span starting at off, or -1.
func searchSpan(a []tokSpan, off uint32) int {
	lo, hi := 0, len(a)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if a[mid].off < off {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(a) && a[lo].off == off {
		return lo
	}
	return -1
}

// scanTokensParallel tokenizes chunks of the input speculatively in parallel.
// Each chunk starts at a line start and assumes it is not inside a comment or
// string. When merging, the scanner of the preceding part continues past its
// chunk end until it starts a token at an offset where the next chunk also
// started one; from that point on both streams are identical, so the rest of
// the next chunk is taken over. If a chunk started inside a comment or string,
// its wrong leading tokens are thereby discarded automatically.
func scanTokensParallel(str string, workers int) tokenStore {
	if workers < 2 || len(str) < parallelMinSize || len(str) >= extraBit {
		var b spanBuilder
		b.spans = make([]tokSpan, 0, len(str)/bytesPerToken+16)
		ts := tokenScanner{w: wordScanner{s: str}}
		for {
			t, start, owned, ok := ts.nextToken()
			if !ok {
				break
			}
			b.add(t, start, owned)
		}
		return tokenStore{src: str, spans: b.spans, extra: b.extra}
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
			c := &chunks[i]
			c.spans = make([]tokSpan, 0, (hi-lo)/bytesPerToken+16)
			for ts.w.pos < hi {
				t, start, owned, ok := ts.nextToken()
				if !ok {
					break
				}
				if start >= hi {
					// token belongs to the next chunk; do not consume it
					ts.w.pos = start
					break
				}
				c.add(t, start, owned)
			}
			c.endPos = ts.w.pos
		}(i)
	}
	wg.Wait()

	// Determine the sequence of segments (cheap, sequential): normally just the
	// chunks themselves; bridge tokens appear only when a chunk border fell into
	// a comment or string.
	type segment struct {
		spans []tokSpan
		extra []string
	}
	segs := make([]segment, 0, 2*workers+1)
	segs = append(segs, segment{chunks[0].spans, chunks[0].extra})
	ts := tokenScanner{w: wordScanner{s: str, pos: chunks[0].endPos}}
	eof := false
	for j := 1; j < workers && !eof; j++ {
		c := &chunks[j]
		var bridge spanBuilder
		for {
			save := ts.w.pos
			t, start, owned, ok := ts.nextToken()
			if !ok {
				eof = true
				break
			}
			if start >= bounds[j+1] {
				// passed chunk j completely without meeting it (chunk inside a comment/string)
				ts.w.pos = save
				break
			}
			if k := searchSpan(c.spans, uint32(start)); k >= 0 {
				segs = append(segs, segment{bridge.spans, bridge.extra}, segment{c.spans[k:], c.extra})
				bridge = spanBuilder{}
				ts.w.pos = c.endPos
				break
			}
			bridge.add(t, start, owned)
		}
		if len(bridge.spans) > 0 {
			segs = append(segs, segment{bridge.spans, bridge.extra})
		}
	}
	if !eof {
		var tail spanBuilder
		for {
			t, start, owned, ok := ts.nextToken()
			if !ok {
				break
			}
			tail.add(t, start, owned)
		}
		segs = append(segs, segment{tail.spans, tail.extra})
	}

	// copy all segments into the final arrays in parallel; extra indices are
	// rebased onto the merged extra slice (only referenced extras are kept)
	total, totalExtra := 0, 0
	for _, sg := range segs {
		total += len(sg.spans)
		totalExtra += len(sg.extra)
	}
	out := tokenStore{src: str, spans: make([]tokSpan, total, total+1), extra: make([]string, 0, totalExtra+1)}
	pos := 0
	for _, sg := range segs {
		if len(sg.spans) == 0 {
			continue
		}
		base := uint32(len(out.extra))
		out.extra = append(out.extra, sg.extra...)
		wg.Add(1)
		go func(dst, src []tokSpan, base uint32) {
			defer wg.Done()
			copy(dst, src)
			if base == 0 {
				return
			}
			for i := range dst {
				if dst[i].n&extraBit != 0 {
					dst[i].n += base
				}
			}
		}(out.spans[pos:pos+len(sg.spans)], sg.spans, base)
		pos += len(sg.spans)
	}
	wg.Wait()
	return out
}

// countObjects sets the module and object counters from the token stream.
// objectCounts are the numbers countObjects gathers from (a part of) the token stream.
type objectCounts struct {
	modules, characteristics, measurements, axisPts int
	endModule                                       int // index of the first "/end MODULE", -1 if none
	beginModule                                     int // index of the first "/begin MODULE", -1 if none
	delta                                           int // nesting depth change over the range
}

// prefixes of the tokens that open and close a block
const (
	blockBeginPrefix = "/begin"
	blockEndPrefix   = "/end"
)

// blockToken reports whether token i opens (+1) or closes (-1) a block.
func blockToken(ts *tokenStore, i int) int {
	sp := ts.spans[i]
	src := ts.src
	if sp.off+1 >= uint32(len(src)) || src[sp.off] != '/' {
		return 0
	}
	switch src[sp.off+1] {
	case 'b':
		if strings.HasPrefix(ts.at(i), blockBeginPrefix) {
			return 1
		}
	case 'e':
		if strings.HasPrefix(ts.at(i), blockEndPrefix) {
			return -1
		}
	}
	return 0
}

// countObjectsRange counts the objects in the token range [lo, hi).
func countObjectsRange(ts *tokenStore, lo, hi int) objectCounts {
	c := objectCounts{endModule: -1, beginModule: -1}
	for i := lo; i < hi; i++ {
		switch blockToken(ts, i) {
		case 1:
			c.delta++
			switch ts.at(i) {
			case beginModuleToken:
				c.modules++
				if c.beginModule < 0 {
					c.beginModule = i
				}
			case "/begin CHARACTERISTIC":
				c.characteristics++
			case "/begin MEASUREMENT":
				c.measurements++
			case "/begin AXIS_PTS":
				c.axisPts++
			}
		case -1:
			c.delta--
			if c.endModule < 0 && ts.at(i) == endModuleToken {
				c.endModule = i
			}
		}
	}
	return c
}

// endModuleIndex is the token index of the first "/end MODULE" found by
// countObjects (-1 if none); only valid for the tokenStore it was computed on.
var endModuleIndex = -1

// moduleObjectStarts are the token indices of the "/begin X" tokens directly
// inside the (single) module, in ascending order. The parallel module parser
// starts its goroutines at these indices, so none of them starts inside an
// object and mistakes a nested block (e.g. the IF_DATA of a CHARACTERISTIC)
// for a module level one. nil if unknown (several modules, unbalanced blocks).
var moduleObjectStarts []int32

// countObjects counts modules and the large object types (to presize the
// module maps), finds the first "/end MODULE" and, for a single module, the
// start of every module level object; in parallel for large inputs.
func countObjects(ts *tokenStore, workers int) {
	n := len(ts.spans)
	if workers < 2 || n < parallelMinSize/bytesPerToken {
		workers = 1
	}
	parts := make([]objectCounts, workers)
	bounds := make([]int, workers+1)
	for w := range bounds {
		bounds[w] = n * w / workers
	}
	forEachPart(workers, func(w int) {
		parts[w] = countObjectsRange(ts, bounds[w], bounds[w+1])
	})
	endModuleIndex = -1
	moduleObjectStarts = nil
	beginModule := -1
	for _, c := range parts {
		atomic.AddUint32(&moduleCount, uint32(c.modules))
		characteristicCount += c.characteristics
		measurementCount += c.measurements
		axisPtsCount += c.axisPts
		if endModuleIndex < 0 && c.endModule >= 0 {
			endModuleIndex = c.endModule
		}
		if beginModule < 0 && c.beginModule >= 0 {
			beginModule = c.beginModule
		}
	}
	if moduleCount != 1 || beginModule < 0 || endModuleIndex < beginModule {
		return
	}
	// nesting depth at the start of every part (prefix sums of the deltas)
	// and inside the module (depth after its "/begin MODULE")
	startDepth := make([]int, workers)
	for w := 1; w < workers; w++ {
		startDepth[w] = startDepth[w-1] + parts[w-1].delta
	}
	moduleDepth := 1
	for w := 0; w < workers; w++ {
		if beginModule < bounds[w+1] {
			moduleDepth = startDepth[w] + 1
			for i := bounds[w]; i < beginModule; i++ {
				moduleDepth += blockToken(ts, i)
			}
			break
		}
	}
	found := make([][]int32, workers)
	forEachPart(workers, func(w int) {
		lo, hi := bounds[w], bounds[w+1]
		if lo <= beginModule {
			lo = beginModule + 1
		}
		if hi > endModuleIndex {
			hi = endModuleIndex
		}
		if lo >= hi {
			return
		}
		d := startDepth[w]
		for i := bounds[w]; i < lo; i++ {
			d += blockToken(ts, i)
		}
		var out []int32
		for i := lo; i < hi; i++ {
			switch blockToken(ts, i) {
			case 1:
				if d == moduleDepth {
					out = append(out, int32(i))
				}
				d++
			case -1:
				d--
			}
		}
		found[w] = out
	})
	total := 0
	for _, f := range found {
		total += len(f)
	}
	starts := make([]int32, 0, total)
	for _, f := range found {
		starts = append(starts, f...)
	}
	// the blocks must be balanced: the depth before "/end MODULE" is the module depth
	d := 0
	for w := 0; w < workers; w++ {
		if endModuleIndex < bounds[w+1] {
			d = startDepth[w]
			for i := bounds[w]; i < endModuleIndex; i++ {
				d += blockToken(ts, i)
			}
			break
		}
	}
	if d == moduleDepth && n < 1<<31 {
		moduleObjectStarts = starts
	}
}

// forEachPart runs f(0..parts-1), concurrently if parts > 1.
func forEachPart(parts int, f func(int)) {
	if parts == 1 {
		f(0)
		return
	}
	var wg sync.WaitGroup
	for w := 0; w < parts; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			f(w)
		}(w)
	}
	wg.Wait()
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
