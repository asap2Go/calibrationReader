package a2l

import (
	"bytes"
	"runtime"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
)

// toUTF8 returns the A2L file content as UTF-8. The encoding is taken from
// the byte order mark (UTF-8, UTF-16 or UTF-32, either byte order). Without
// a byte order mark the standard prescribes ISO-8859-1; content that is
// valid UTF-8 is kept as UTF-8, because a Latin-1 text with non-ASCII
// characters is practically never valid UTF-8.
// Large inputs are checked and converted by several goroutines.
func toUTF8(b []byte) []byte {
	switch {
	case bytes.HasPrefix(b, []byte{0x00, 0x00, 0xFE, 0xFF}):
		return decodeUTF32(b[4:], true)
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE, 0x00, 0x00}):
		return decodeUTF32(b[4:], false)
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		return decodeUTF16(b[2:], true)
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		return decodeUTF16(b[2:], false)
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return b[3:]
	}
	parts := asciiAlignedParts(b, runtime.GOMAXPROCS(0))
	high := make([]int, len(parts))
	valid := make([]bool, len(parts))
	runParts(len(parts), func(i int) {
		p := parts[i]
		n := 0
		for _, c := range p {
			if c >= 0x80 {
				n++
			}
		}
		high[i] = n
		valid[i] = n == 0 || utf8.Valid(p)
	})
	total, allValid := 0, true
	for i := range parts {
		total += high[i]
		allValid = allValid && valid[i]
	}
	if total == 0 || allValid {
		return b
	}
	// ISO-8859-1: every byte >= 0x80 becomes a two byte UTF-8 sequence
	out := make([]byte, len(b)+total)
	offs := make([]int, len(parts))
	for i := 1; i < len(parts); i++ {
		offs[i] = offs[i-1] + len(parts[i-1]) + high[i-1]
	}
	runParts(len(parts), func(i int) {
		w := offs[i]
		for _, c := range parts[i] {
			if c < 0x80 {
				out[w] = c
				w++
			} else {
				out[w], out[w+1] = 0xC0|c>>6, 0x80|c&0x3F
				w += 2
			}
		}
	})
	return out
}

// asciiAlignedParts splits b into at most n parts that start at an ASCII
// byte, so no UTF-8 sequence is split. Small inputs stay in one part.
func asciiAlignedParts(b []byte, n int) [][]byte {
	if n < 2 || len(b) < 1<<20 {
		return [][]byte{b}
	}
	parts := make([][]byte, 0, n)
	start := 0
	for k := 1; k < n; k++ {
		end := len(b) * k / n
		if end < start {
			end = start
		}
		for end < len(b) && b[end] >= 0x80 {
			end++
		}
		parts = append(parts, b[start:end])
		start = end
	}
	return append(parts, b[start:])
}

func runParts(n int, f func(int)) {
	if n == 1 {
		f(0)
		return
	}
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			f(i)
		}(i)
	}
	wg.Wait()
}

func decodeUTF16(b []byte, bigEndian bool) []byte {
	u := make([]uint16, len(b)/2)
	for i := range u {
		if bigEndian {
			u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		} else {
			u[i] = uint16(b[2*i+1])<<8 | uint16(b[2*i])
		}
	}
	return []byte(string(utf16.Decode(u)))
}

func decodeUTF32(b []byte, bigEndian bool) []byte {
	out := make([]byte, 0, len(b))
	var buf [4]byte
	for i := 0; i+4 <= len(b); i += 4 {
		var r rune
		if bigEndian {
			r = rune(b[i])<<24 | rune(b[i+1])<<16 | rune(b[i+2])<<8 | rune(b[i+3])
		} else {
			r = rune(b[i+3])<<24 | rune(b[i+2])<<16 | rune(b[i+1])<<8 | rune(b[i])
		}
		if !utf8.ValidRune(r) {
			r = utf8.RuneError
		}
		n := utf8.EncodeRune(buf[:], r)
		out = append(out, buf[:n]...)
	}
	return out
}
