package a2l

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// An IF_DATA block is a list of words whose meaning the A2L itself does not
// define: the A2ML block of the module says which word is a number, which a
// text and where a group of values begins. This file reads an IF_DATA block
// along the A2ML block and returns it as a tree.

// IfDataKind is the kind of an IfDataNode.
type IfDataKind string

const (
	// IfDataNumber is a value of a predefined A2ML type; Text is the number
	// as it is written in the file (decimal, hexadecimal or floating point).
	IfDataNumber IfDataKind = "number"
	// IfDataString is a text; Text is its content without quotation marks.
	IfDataString IfDataKind = "string"
	// IfDataEnum is a value of an enumeration; Text is its keyword.
	IfDataEnum IfDataKind = "enum"
	// IfDataTag is a group of values introduced by a tag.
	IfDataTag IfDataKind = "tag"
	// IfDataBlock is a group of values between /begin Tag and /end Tag.
	IfDataBlock IfDataKind = "block"
)

// IfDataNode is an element of a structured IF_DATA block: a value, or a
// group of values with its tag. The children of a group are its values and
// the groups inside it, in the order of the file. Structs of the A2ML block
// do not appear as nodes of their own: their members are children of the
// group they are written in.
type IfDataNode struct {
	Kind     IfDataKind    `json:"kind"`
	Tag      string        `json:"tag,omitempty"`
	Text     string        `json:"text,omitempty"`
	Children []*IfDataNode `json:"children,omitempty"`
}

// Find returns the first group with the given tag below n, searching in the
// order of the file, or nil. It can be called on a nil node, so lookups can
// be chained: root.Find("SEGMENT").Find("CHECKSUM").
func (n *IfDataNode) Find(tag string) *IfDataNode {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Tag == tag && (c.Kind == IfDataTag || c.Kind == IfDataBlock) {
			return c
		}
		if f := c.Find(tag); f != nil {
			return f
		}
	}
	return nil
}

// FindAll returns all groups with the given tag below n in the order of the file.
func (n *IfDataNode) FindAll(tag string) []*IfDataNode {
	if n == nil {
		return nil
	}
	var out []*IfDataNode
	for _, c := range n.Children {
		if c.Tag == tag && (c.Kind == IfDataTag || c.Kind == IfDataBlock) {
			out = append(out, c)
		}
		out = append(out, c.FindAll(tag)...)
	}
	return out
}

// Values returns the values that belong to the group n itself, without the
// groups inside it.
func (n *IfDataNode) Values() []*IfDataNode {
	if n == nil {
		return nil
	}
	var out []*IfDataNode
	for _, c := range n.Children {
		if c.Kind != IfDataTag && c.Kind != IfDataBlock {
			out = append(out, c)
		}
	}
	return out
}

// Int returns the value of a number node as a signed integer.
func (n *IfDataNode) Int() (int64, error) {
	if n == nil || n.Kind != IfDataNumber {
		return 0, errors.New("not a number")
	}
	return strconv.ParseInt(n.Text, 0, 64)
}

// Uint returns the value of a number node as an unsigned integer.
func (n *IfDataNode) Uint() (uint64, error) {
	if n == nil || n.Kind != IfDataNumber {
		return 0, errors.New("not a number")
	}
	return strconv.ParseUint(n.Text, 0, 64)
}

// Float returns the value of a number node as a floating point number.
func (n *IfDataNode) Float() (float64, error) {
	if n == nil || n.Kind != IfDataNumber {
		return 0, errors.New("not a number")
	}
	if v, err := strconv.ParseFloat(n.Text, 64); err == nil {
		return v, nil
	}
	if v, err := strconv.ParseInt(n.Text, 0, 64); err == nil {
		return float64(v), nil
	}
	v, err := strconv.ParseUint(n.Text, 0, 64)
	return float64(v), err
}

// ---------------------------------------------------------------------------
// where IF_DATA blocks are found

// Name returns the interface name of the block: the word after /begin IF_DATA.
func (id IfData) Name() string { return id.name }

// Tokens returns the words of the block after its name, as the A2L writes them.
func (id IfData) Tokens() []string { return id.data }

// IfData returns the IF_DATA blocks at the level of the module, sorted by
// their interface name.
func (m *Module) IfData() []IfData {
	out := make([]IfData, 0, len(m.ifData))
	for _, id := range m.ifData {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// MemorySegmentNames returns the names of the MEMORY_SEGMENTs in the order of the file.
func (m *Module) MemorySegmentNames() []string {
	out := make([]string, len(m.ModPar.memorySegment))
	for i := range m.ModPar.memorySegment {
		out[i] = m.ModPar.memorySegment[i].name
	}
	return out
}

// SegmentIfData returns the IF_DATA blocks of the MEMORY_SEGMENT with the given name.
func (m *Module) SegmentIfData(segment string) []IfData {
	for i := range m.ModPar.memorySegment {
		if ms := &m.ModPar.memorySegment[i]; ms.name == segment {
			return ms.ifData
		}
	}
	return nil
}

// IfData returns the IF_DATA blocks of the CHARACTERISTIC.
func (c Characteristic) IfData() []IfData { return c.ifData }

// IfData returns the IF_DATA blocks of the AXIS_PTS object.
func (ap axisPts) IfData() []IfData { return ap.ifData }

// IfData returns the IF_DATA blocks of the MEASUREMENT.
func (m measurement) IfData() []IfData { return m.ifData }

// IfData returns the IF_DATA blocks of the FUNCTION.
func (f function) IfData() []IfData { return f.ifData }

// IfData returns the IF_DATA blocks of the GROUP.
func (g group) IfData() []IfData { return g.ifData }

// IfData returns the IF_DATA blocks of the INSTANCE.
func (i instance) IfData() []IfData { return i.ifData }

// ---------------------------------------------------------------------------
// decoding

// DecodeIfData structures an IF_DATA block of this module along the A2ML
// block of the module. The result is a block node with the tag IF_DATA; its
// first child is the group named after the interface (XCP, ETK, ...).
//
// A block that does not follow the A2ML block is decoded as far as possible:
// the returned tree holds everything that could be read, and the error names
// the first place where the block and its description disagree.
func (m *Module) DecodeIfData(id IfData) (*IfDataNode, error) {
	g, err := m.A2ML()
	if err != nil {
		return nil, err
	}
	return g.DecodeIfData(id)
}

// DecodeIfData structures an IF_DATA block along this A2ML block, see
// Module.DecodeIfData.
func (g *A2MLGrammar) DecodeIfData(id IfData) (*IfDataNode, error) {
	decl := g.ifDataBlock(id.name)
	if decl == nil {
		return nil, errors.New("the A2ML block does not describe IF_DATA")
	}
	d := &ifDataDecoder{toks: make([]string, 0, len(id.data)+1)}
	d.toks = append(append(d.toks, id.name), id.data...)
	root := &IfDataNode{Kind: IfDataBlock, Tag: decl.Tag}
	// the words of an IF_DATA block end before its /end, so it is read like
	// an entry without one
	if err := d.content(decl, false, nil, root); err != nil {
		d.problem(err)
	} else if d.pos < len(d.toks) {
		d.problem(d.unexpected(""))
	}
	if len(d.problems) == 0 {
		return root, nil
	}
	if len(d.problems) == 1 {
		return root, fmt.Errorf("IF_DATA %s: %w", id.name, d.problems[0])
	}
	return root, fmt.Errorf("IF_DATA %s: %w (and %d more)", id.name, d.problems[0], len(d.problems)-1)
}

type ifDataDecoder struct {
	toks     []string
	pos      int
	depth    int
	problems []error
}

// maxIfDataDepth stops an A2ML type that contains itself without reading a word.
const maxIfDataDepth = 200

func (d *ifDataDecoder) problem(err error) { d.problems = append(d.problems, err) }

func (d *ifDataDecoder) cur() (string, bool) {
	if d.pos < len(d.toks) {
		return d.toks[d.pos], true
	}
	return "", false
}

// unexpected describes the current word as not matching the A2ML block;
// where says what was read or expected there.
func (d *ifDataDecoder) unexpected(where string) error {
	if where != "" {
		where += ": "
	}
	if t, ok := d.cur(); ok {
		return fmt.Errorf("%s%q at word %d is not described by the A2ML block", where, t, d.pos)
	}
	return fmt.Errorf("%sthe block ends too early", where)
}

func isBlockBoundary(tok string) bool {
	return strings.HasPrefix(tok, "/begin ") || strings.HasPrefix(tok, "/end ")
}

// match returns the entry of a taggedstruct or taggedunion that the current
// word starts, or nil. block reports that the entry is written as
// /begin Tag. Files in the field also write entries this way that their A2ML
// block declares without "block", so both spellings are read.
func (d *ifDataDecoder) match(t *A2MLType) (e *A2MLTagged, block bool) {
	tok, ok := d.cur()
	if !ok {
		return nil, false
	}
	block = strings.HasPrefix(tok, "/begin ")
	if block {
		tok = tok[len("/begin "):]
	}
	for i := range t.Tagged {
		if e := &t.Tagged[i]; tok == e.Tag && (block || !e.Block) {
			return e, block
		}
	}
	return nil, false
}

// tagged reads one entry of a taggedstruct or taggedunion, starting at its
// tag. enclosing is the type the entry belongs to.
func (d *ifDataDecoder) tagged(e *A2MLTagged, block bool, enclosing *A2MLType, out *[]*IfDataNode) error {
	n := &IfDataNode{Kind: IfDataTag, Tag: e.Tag}
	if block {
		n.Kind = IfDataBlock
	}
	*out = append(*out, n)
	d.pos++
	return d.content(e, block, enclosing, n)
}

// content reads what follows the tag of e into n, for an entry written as a
// block up to and including its /end.
func (d *ifDataDecoder) content(e *A2MLTagged, block bool, enclosing *A2MLType, n *IfDataNode) error {
	var err error
	if e.Member != nil {
		if e.MemberRepeats {
			d.repeated(e.Member, enclosing, n)
		} else {
			err = d.member(e.Member, &n.Children)
		}
	}
	if !block {
		return err
	}
	end := "/end " + e.Tag
	if tok, ok := d.cur(); err == nil && ok && tok == end {
		d.pos++
		return nil
	}
	// the content does not match: report it and go on behind the block
	if err == nil {
		err = d.unexpected("block " + e.Tag)
	}
	d.problem(err)
	begin, open := "/begin "+e.Tag, 1
	for ; d.pos < len(d.toks); d.pos++ {
		switch d.toks[d.pos] {
		case begin:
			open++
		case end:
			if open--; open == 0 {
				d.pos++
				return nil
			}
		}
	}
	return fmt.Errorf("block %s is not closed", e.Tag)
}

// repeated reads a member as often as it follows. It ends at the end of the
// enclosing block, at the next entry of the enclosing type, or where the
// words stop to match the member.
func (d *ifDataDecoder) repeated(m *A2MLMember, enclosing *A2MLType, n *IfDataNode) {
	for {
		tok, ok := d.cur()
		if !ok || strings.HasPrefix(tok, "/end ") {
			return
		}
		if enclosing != nil {
			if next, _ := d.match(enclosing); next != nil {
				return
			}
		}
		pos, children, problems := d.pos, len(n.Children), len(d.problems)
		if err := d.member(m, &n.Children); err != nil || d.pos == pos {
			d.pos, n.Children, d.problems = pos, n.Children[:children], d.problems[:problems]
			return
		}
	}
}

func (d *ifDataDecoder) member(m *A2MLMember, out *[]*IfDataNode) error {
	if m.IsString() {
		tok, ok := d.cur()
		if !ok || isBlockBoundary(tok) {
			return d.unexpected("text expected")
		}
		d.pos++
		*out = append(*out, &IfDataNode{Kind: IfDataString, Text: unquote(tok)})
		return nil
	}
	count := 1
	for _, n := range m.Dims {
		count *= n
	}
	for i := 0; i < count; i++ {
		if err := d.value(m.Type, out); err != nil {
			return err
		}
	}
	return nil
}

func (d *ifDataDecoder) value(t *A2MLType, out *[]*IfDataNode) error {
	if d.depth++; d.depth > maxIfDataDepth {
		return errors.New("the A2ML types are nested too deeply")
	}
	defer func() { d.depth-- }()
	switch t.Kind {
	case A2MLPredefined:
		tok, ok := d.cur()
		if !ok || !isIfDataNumber(tok, t.Name) {
			return d.unexpected(t.Name + " expected")
		}
		d.pos++
		*out = append(*out, &IfDataNode{Kind: IfDataNumber, Text: tok})
	case A2MLEnum:
		tok, ok := d.cur()
		if !ok || !t.hasKeyword(tok) {
			return d.unexpected("keyword of enum " + t.Name + " expected")
		}
		d.pos++
		*out = append(*out, &IfDataNode{Kind: IfDataEnum, Text: tok})
	case A2MLStruct:
		for i := range t.Members {
			if err := d.member(&t.Members[i], out); err != nil {
				return err
			}
		}
	case A2MLTaggedStruct:
		for {
			e, block := d.match(t)
			if e == nil {
				return nil
			}
			if err := d.tagged(e, block, t, out); err != nil {
				return err
			}
		}
	case A2MLTaggedUnion:
		if e, block := d.match(t); e != nil {
			return d.tagged(e, block, t, out)
		}
	}
	return nil
}

func (t *A2MLType) hasKeyword(kw string) bool {
	for i := range t.Enumerators {
		if t.Enumerators[i].Keyword == kw {
			return true
		}
	}
	return false
}

// isIfDataNumber reports whether tok is a number that the predefined A2ML
// type can hold syntactically: whole numbers for the integer types, any
// number for float and double. The value range is not checked.
func isIfDataNumber(tok, typ string) bool {
	if tok == "" {
		return false
	}
	if _, err := strconv.ParseInt(tok, 0, 64); err == nil {
		return true
	}
	if _, err := strconv.ParseUint(tok, 0, 64); err == nil {
		return true
	}
	if typ == "float" || typ == "double" {
		_, err := strconv.ParseFloat(tok, 64)
		return err == nil
	}
	return false
}
