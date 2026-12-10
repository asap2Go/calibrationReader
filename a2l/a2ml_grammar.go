package a2l

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// The A2ML block of a MODULE describes, in the ASAM MCD-2 MC metalanguage,
// how the IF_DATA blocks of that module are built. This file turns the text
// of the block into a tree of types; if_data_decode.go uses the tree to
// structure IF_DATA.

// A2MLKind is the kind of an A2ML type.
type A2MLKind string

const (
	// A2MLPredefined is one of the predefined types char, int, long, int64,
	// uchar, uint, ulong, uint64, float and double.
	A2MLPredefined A2MLKind = "predefined"
	// A2MLEnum is an enumeration: one keyword out of a list.
	A2MLEnum A2MLKind = "enum"
	// A2MLStruct is a fixed sequence of members.
	A2MLStruct A2MLKind = "struct"
	// A2MLTaggedStruct is a set of optional entries in any order, each
	// introduced by its tag.
	A2MLTaggedStruct A2MLKind = "taggedstruct"
	// A2MLTaggedUnion is one entry out of several, chosen by its tag.
	A2MLTaggedUnion A2MLKind = "taggedunion"
)

// A2MLType is a type of the A2ML block.
type A2MLType struct {
	Kind A2MLKind
	// Name is the name of a predefined type ("uint") or the identifier of
	// the type, which is empty for a type that is only used where it is
	// written.
	Name        string
	Enumerators []A2MLEnumerator // A2MLEnum
	Members     []A2MLMember     // A2MLStruct
	Tagged      []A2MLTagged     // A2MLTaggedStruct, A2MLTaggedUnion
}

// A2MLEnumerator is one keyword of an enumeration. An enumerator without a
// value in the A2ML block counts on from the one before it, starting at 0.
type A2MLEnumerator struct {
	Keyword string
	Value   int64
}

// A2MLMember is a type with an optional array size.
type A2MLMember struct {
	Type *A2MLType
	Dims []int
}

// IsString reports whether the member is an array of char. Such a member is
// one text in quotation marks in IF_DATA and not a list of numbers.
func (m A2MLMember) IsString() bool {
	return len(m.Dims) > 0 && m.Type.Kind == A2MLPredefined && m.Type.Name == "char"
}

// A2MLTagged is an entry of a taggedstruct or taggedunion, or a block at the
// top level of the A2ML block.
type A2MLTagged struct {
	Tag string
	// Block: the entry is written as /begin Tag ... /end Tag.
	Block bool
	// Member is what follows the tag; nil when the tag stands alone.
	Member *A2MLMember
	// MemberRepeats: the member may follow any number of times.
	MemberRepeats bool
	// Repeats: the whole entry, with its tag, may occur any number of times.
	Repeats bool
}

// A2MLGrammar is the interpreted A2ML block of a MODULE.
type A2MLGrammar struct {
	// Types are the types declared at the top level.
	Types []*A2MLType
	// Blocks are the blocks declared at the top level. The one with the tag
	// IF_DATA describes the IF_DATA blocks of the module.
	Blocks []A2MLTagged
}

// ifDataBlock returns the declaration that describes an IF_DATA block of the
// given interface name. A file can declare IF_DATA more than once, one
// declaration per interface.
func (g *A2MLGrammar) ifDataBlock(name string) *A2MLTagged {
	var first *A2MLTagged
	for i := range g.Blocks {
		b := &g.Blocks[i]
		if b.Tag != "IF_DATA" {
			continue
		}
		if first == nil {
			first = b
		}
		if b.Member != nil && b.Member.Type.tagged(name) != nil {
			return b
		}
	}
	return first
}

// tagged returns the entry with the given tag, or nil.
func (t *A2MLType) tagged(tag string) *A2MLTagged {
	for i := range t.Tagged {
		if t.Tagged[i].Tag == tag {
			return &t.Tagged[i]
		}
	}
	return nil
}

// a2mlCache holds the interpreted A2ML block of a module. Module is copied
// by value while it is built, so the module only holds a pointer to it.
type a2mlCache struct {
	once    sync.Once
	grammar *A2MLGrammar
	err     error
}

// A2ML returns the interpreted A2ML block of the module. The block is
// interpreted at the first call and the result is kept, so it costs nothing
// for programs that do not ask for it. Safe for concurrent use.
func (m *Module) A2ML() (*A2MLGrammar, error) {
	if !m.a2ml.formatSpecificationSet {
		return nil, errors.New("the MODULE has no A2ML block")
	}
	if m.a2mlCache == nil {
		return parseA2MLGrammar(m.a2ml.formatSpecification)
	}
	c := m.a2mlCache
	c.once.Do(func() { c.grammar, c.err = parseA2MLGrammar(m.a2ml.formatSpecification) })
	return c.grammar, c.err
}

// ---------------------------------------------------------------------------
// lexer

type amlTokKind uint8

const (
	amlEOF amlTokKind = iota
	amlIdent
	amlNumber
	amlString // text without the quotation marks
	amlPunct
)

type amlToken struct {
	kind amlTokKind
	text string
	pos  int // offset in the A2ML text
}

func isAmlIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isAmlIdentPart(c byte) bool {
	return isAmlIdentStart(c) || c >= '0' && c <= '9' || c == '.'
}

func lexA2ML(src string) ([]amlToken, error) {
	toks := make([]amlToken, 0, len(src)/6)
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\v' || c == '\f':
			i++
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return nil, amlError(src, i, "comment is not closed")
			}
			i += end + 4
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			end := strings.IndexByte(src[i:], '\n')
			if end < 0 {
				end = len(src) - i
			}
			i += end
		case c == '"':
			end := strings.IndexByte(src[i+1:], '"')
			if end < 0 {
				return nil, amlError(src, i, "text is not closed")
			}
			toks = append(toks, amlToken{amlString, src[i+1 : i+1+end], i})
			i += end + 2
		case isAmlIdentStart(c):
			j := i + 1
			for j < len(src) && isAmlIdentPart(src[j]) {
				j++
			}
			toks = append(toks, amlToken{amlIdent, src[i:j], i})
			i = j
		case c >= '0' && c <= '9' || (c == '-' || c == '+') && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9':
			j := i + 1
			for j < len(src) && isAmlIdentPart(src[j]) {
				j++
			}
			toks = append(toks, amlToken{amlNumber, src[i:j], i})
			i = j
		case strings.IndexByte("{}[]();,=*", c) >= 0:
			toks = append(toks, amlToken{amlPunct, src[i : i+1], i})
			i++
		default:
			return nil, amlError(src, i, fmt.Sprintf("unexpected character %q", c))
		}
	}
	return append(toks, amlToken{kind: amlEOF, pos: len(src)}), nil
}

// amlError names the line of the A2ML block, counted from its first line.
func amlError(src string, pos int, msg string) error {
	return fmt.Errorf("A2ML line %d: %s", 1+strings.Count(src[:pos], "\n"), msg)
}

// ---------------------------------------------------------------------------
// parser

var amlPredefined = func() map[string]*A2MLType {
	m := make(map[string]*A2MLType)
	for _, n := range []string{"char", "int", "long", "int64", "uchar", "uint", "ulong", "uint64", "float", "double"} {
		m[n] = &A2MLType{Kind: A2MLPredefined, Name: n}
	}
	return m
}()

type amlParser struct {
	src  string
	toks []amlToken
	pos  int
	// scopes holds the named types of every open pair of braces; a name is
	// "kind identifier", as struct x and enum x are different types.
	scopes []map[string]*A2MLType
}

func parseA2MLGrammar(src string) (*A2MLGrammar, error) {
	toks, err := lexA2ML(src)
	if err != nil {
		return nil, err
	}
	p := &amlParser{src: src, toks: toks, scopes: []map[string]*A2MLType{{}}}
	g := &A2MLGrammar{}
	for p.peek().kind != amlEOF {
		if p.skipPunct(";") {
			continue
		}
		if p.isIdent("block") {
			b, err := p.block()
			if err != nil {
				return nil, err
			}
			g.Blocks = append(g.Blocks, b)
		} else {
			t, err := p.typeName()
			if err != nil {
				return nil, err
			}
			g.Types = append(g.Types, t)
		}
		if err := p.expect(";"); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func (p *amlParser) peek() amlToken { return p.toks[p.pos] }

func (p *amlParser) isIdent(word string) bool {
	t := p.peek()
	return t.kind == amlIdent && t.text == word
}

func (p *amlParser) isPunct(c string) bool {
	t := p.peek()
	return t.kind == amlPunct && t.text == c
}

func (p *amlParser) skipPunct(c string) bool {
	if p.isPunct(c) {
		p.pos++
		return true
	}
	return false
}

func (p *amlParser) errorf(format string, args ...interface{}) error {
	return amlError(p.src, p.peek().pos, fmt.Sprintf(format, args...))
}

func (p *amlParser) found() string {
	t := p.peek()
	if t.kind == amlEOF {
		return "the end of the block"
	}
	return strconv.Quote(t.text)
}

func (p *amlParser) expect(c string) error {
	if !p.skipPunct(c) {
		return p.errorf("expected %q, found %s", c, p.found())
	}
	return nil
}

// endOfEntry expects the semicolon after an entry of a body. Files in the
// field leave it out after the last entry, so a closing brace ends an entry
// as well.
func (p *amlParser) endOfEntry() error {
	if p.isPunct("}") {
		return nil
	}
	return p.expect(";")
}

func (p *amlParser) constant() (int64, error) {
	t := p.peek()
	if t.kind != amlNumber {
		return 0, p.errorf("expected a number, found %s", p.found())
	}
	v, err := strconv.ParseInt(t.text, 0, 64)
	if err != nil {
		return 0, p.errorf("%q is not a whole number", t.text)
	}
	p.pos++
	return v, nil
}

func (p *amlParser) tag() (string, error) {
	t := p.peek()
	if t.kind != amlString {
		return "", p.errorf("expected a tag in quotation marks, found %s", p.found())
	}
	p.pos++
	return t.text, nil
}

func (p *amlParser) lookup(kind A2MLKind, name string) (*A2MLType, error) {
	key := string(kind) + " " + name
	for i := len(p.scopes) - 1; i >= 0; i-- {
		if t, ok := p.scopes[i][key]; ok {
			return t, nil
		}
	}
	return nil, p.errorf("%s %s is used before it is defined", kind, name)
}

// typeName parses a predefined type, a type with a body, or the reference
// to a type that was defined before.
func (p *amlParser) typeName() (*A2MLType, error) {
	t := p.peek()
	if t.kind != amlIdent {
		return nil, p.errorf("expected a type, found %s", p.found())
	}
	if pre, ok := amlPredefined[t.text]; ok {
		p.pos++
		return pre, nil
	}
	kind := A2MLKind(t.text)
	switch kind {
	case A2MLEnum, A2MLStruct, A2MLTaggedStruct, A2MLTaggedUnion:
	default:
		return nil, p.errorf("expected a type, found %s", p.found())
	}
	p.pos++
	name := ""
	if n := p.peek(); n.kind == amlIdent {
		name = n.text
		p.pos++
	}
	if !p.isPunct("{") {
		if name == "" {
			return nil, p.errorf("%s needs a name or a body, found %s", kind, p.found())
		}
		return p.lookup(kind, name)
	}
	typ := &A2MLType{Kind: kind, Name: name}
	if name != "" {
		// known before its body is read, so that a type can contain itself
		p.scopes[len(p.scopes)-1][string(kind)+" "+name] = typ
	}
	p.pos++
	p.scopes = append(p.scopes, map[string]*A2MLType{})
	var err error
	switch kind {
	case A2MLEnum:
		err = p.enumBody(typ)
	case A2MLStruct:
		err = p.structBody(typ)
	case A2MLTaggedStruct:
		err = p.taggedStructBody(typ)
	default:
		err = p.taggedUnionBody(typ)
	}
	p.scopes = p.scopes[:len(p.scopes)-1]
	if err != nil {
		return nil, err
	}
	return typ, p.expect("}")
}

func (p *amlParser) enumBody(typ *A2MLType) error {
	next := int64(0)
	for !p.isPunct("}") {
		kw, err := p.tag()
		if err != nil {
			return err
		}
		if p.skipPunct("=") {
			if next, err = p.constant(); err != nil {
				return err
			}
		}
		typ.Enumerators = append(typ.Enumerators, A2MLEnumerator{Keyword: kw, Value: next})
		next++
		if !p.skipPunct(",") {
			break
		}
	}
	return nil
}

func (p *amlParser) member() (*A2MLMember, error) {
	t, err := p.typeName()
	if err != nil {
		return nil, err
	}
	m := &A2MLMember{Type: t}
	for p.skipPunct("[") {
		n, err := p.constant()
		if err != nil {
			return nil, err
		}
		if n < 0 || n > 1<<24 {
			return nil, p.errorf("array size %d is out of range", n)
		}
		m.Dims = append(m.Dims, int(n))
		if err := p.expect("]"); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (p *amlParser) structBody(typ *A2MLType) error {
	for !p.isPunct("}") {
		if p.skipPunct(";") {
			continue
		}
		if p.isIdent("block") || p.peek().kind == amlString {
			// Not part of the metalanguage, but written by files in the
			// field: a tagged entry directly in a struct. It is read as a
			// taggedstruct with this one entry at that place.
			e, err := p.taggedEntry()
			if err != nil {
				return err
			}
			typ.Members = append(typ.Members, A2MLMember{Type: &A2MLType{Kind: A2MLTaggedStruct, Tagged: []A2MLTagged{e}}})
		} else {
			m, err := p.member()
			if err != nil {
				return err
			}
			typ.Members = append(typ.Members, *m)
		}
		if err := p.endOfEntry(); err != nil {
			return err
		}
	}
	return nil
}

// optionalMember parses what may follow a tag: nothing, a member, or a
// member in "( )*". Files in the field close the content of "( )*" with a
// semicolon of its own, as in ("RASTER" uchar; )*; which is accepted.
func (p *amlParser) optionalMember(e *A2MLTagged) error {
	var err error
	if p.skipPunct("(") {
		if e.Member, err = p.member(); err != nil {
			return err
		}
		e.MemberRepeats = true
		p.skipPunct(";")
		if err = p.expect(")"); err != nil {
			return err
		}
		return p.expect("*")
	}
	if p.isPunct(";") || p.isPunct(")") {
		return nil
	}
	e.Member, err = p.member()
	return err
}

func (p *amlParser) block() (A2MLTagged, error) {
	p.pos++ // "block"
	e := A2MLTagged{Block: true}
	var err error
	if e.Tag, err = p.tag(); err != nil {
		return e, err
	}
	return e, p.optionalMember(&e)
}

func (p *amlParser) taggedEntry() (A2MLTagged, error) {
	if p.isIdent("block") {
		return p.block()
	}
	var e A2MLTagged
	var err error
	if e.Tag, err = p.tag(); err != nil {
		return e, err
	}
	return e, p.optionalMember(&e)
}

func (p *amlParser) taggedStructBody(typ *A2MLType) error {
	for !p.isPunct("}") {
		if p.skipPunct(";") {
			continue
		}
		repeats := p.skipPunct("(")
		e, err := p.taggedEntry()
		if err != nil {
			return err
		}
		if repeats {
			e.Repeats = true
			p.skipPunct(";")
			if err := p.expect(")"); err != nil {
				return err
			}
			if err := p.expect("*"); err != nil {
				return err
			}
		}
		typ.Tagged = append(typ.Tagged, e)
		if err := p.endOfEntry(); err != nil {
			return err
		}
	}
	return nil
}

func (p *amlParser) taggedUnionBody(typ *A2MLType) error {
	for !p.isPunct("}") {
		if p.skipPunct(";") {
			continue
		}
		e, err := p.taggedEntry()
		if err != nil {
			return err
		}
		typ.Tagged = append(typ.Tagged, e)
		if err := p.endOfEntry(); err != nil {
			return err
		}
	}
	return nil
}
