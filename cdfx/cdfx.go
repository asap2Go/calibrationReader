// Package cdfx reads calibration data files in the ASAM CDF format (file
// extension .cdfx, versions 2.0 and 2.1).
//
// Such a file holds the physical values of calibration objects as an MC
// tool exported them: no addresses and no data types, only names, values,
// axis points and units. The package reads the values and what describes
// them; the history of changes and the quality information of the format
// are not read.
package cdfx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// File is the content of a CDF file.
type File struct {
	// Name is the short name of the document.
	Name string
	// A2L and DataFile are the files the values were exported from, as the
	// document names them.
	A2L, DataFile string
	// Instances are the calibration objects in the order of the file. The
	// components of a structure are listed as objects of their own, named
	// <structure>.<component> like the elements of an INSTANCE in an A2L file.
	Instances []Instance
}

// Value is one value of an instance: a number, or a text.
type Value struct {
	Number float64
	Text   string
	IsText bool
}

// String returns the value as it is written in the file.
func (v Value) String() string {
	if v.IsText {
		return v.Text
	}
	return strconv.FormatFloat(v.Number, 'g', -1, 64)
}

// Axis is an axis of a curve, map or cuboid.
type Axis struct {
	Category string // STD_AXIS, COM_AXIS, FIX_AXIS, RES_AXIS, CURVE_AXIS
	Unit     string
	// Ref names the instance that holds the axis points, for axes that are
	// shared between objects; such an axis has no values of its own.
	Ref    string
	Values []Value
}

// Instance is a calibration object with its values.
type Instance struct {
	Name     string
	LongName string
	// Category is the kind of object: VALUE, VAL_BLK, CURVE, MAP, CUBOID,
	// CUBE_4, CUBE_5, ASCII, BOOLEAN, BLOB, COM_AXIS, RES_AXIS, ...
	Category string
	// Feature is the function the object belongs to.
	Feature string
	Unit    string
	// Dims are the sizes of the value array, X first, taken from the way the
	// values are grouped in the file.
	Dims []int
	// Values are the physical values, X varying fastest.
	Values []Value
	// Coded are the values in the coded form of the file, which is used for
	// objects without physical representation (BLOB: hexadecimal bytes).
	Coded []Value
	Axes  []Axis
	// Variants is the number of variants the file holds for the object. The
	// values are those of the first one.
	Variants int
}

// ReadFile reads a CDF file.
func ReadFile(path string, opts ...Option) (*File, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		settingsOf(opts).Log(&defaultLog).Error("could not read file", "path", path, "err", err)
		return nil, err
	}
	return Parse(raw, opts...)
}

// Parse reads the content of a CDF file.
func Parse(data []byte, opts ...Option) (*File, error) {
	s := settingsOf(opts)
	log := s.Log(&defaultLog)
	f, err := parse(data)
	if err != nil {
		log.Error("no CDF file", "err", err)
		return nil, err
	}
	for i := range f.Instances {
		if in := &f.Instances[i]; in.Variants > 1 {
			log.Warn("only the values of the first variant are read", "instance", in.Name, "variants", in.Variants)
		}
	}
	log.Debug("read CDF file", "name", f.Name, "instances", len(f.Instances))
	return f, nil
}

func parse(data []byte) (*File, error) {
	root, err := parseTree(data)
	if err != nil {
		return nil, fmt.Errorf("cdfx: %w", err)
	}
	if root.name != "MSRSW" {
		return nil, fmt.Errorf("cdfx: the document is a %s, not a CDF file (MSRSW)", root.name)
	}
	f := &File{Name: root.text("SHORT-NAME")}
	for _, sys := range root.path("SW-SYSTEMS", "SW-SYSTEM") {
		for _, tree := range sys.path("SW-INSTANCE-SPEC", "SW-INSTANCE-TREE") {
			if origin := tree.child("SW-INSTANCE-TREE-ORIGIN"); origin != nil && f.A2L == "" {
				f.A2L, f.DataFile = origin.text("SYMBOLIC-FILE"), origin.text("DATA-FILE")
			}
			for _, in := range tree.children("SW-INSTANCE") {
				f.Instances = appendInstances(f.Instances, in, "")
			}
		}
	}
	return f, nil
}

// appendInstances adds an instance, or the components of a structure.
func appendInstances(out []Instance, n *node, prefix string) []Instance {
	name := prefix + n.text("SHORT-NAME")
	if parts := n.children("SW-INSTANCE"); len(parts) > 0 {
		for _, p := range parts {
			out = appendInstances(out, p, name+".")
		}
		return out
	}
	in := Instance{
		Name:     name,
		LongName: n.text("LONG-NAME"),
		Category: n.text("CATEGORY"),
		Feature:  n.text("SW-FEATURE-REF"),
	}
	holder := n
	if variants := n.path("SW-INSTANCE-PROPS-VARIANTS", "SW-INSTANCE-PROPS-VARIANT"); len(variants) > 0 && n.child("SW-VALUE-CONT") == nil {
		// CDF 2.0 keeps the values in variants even when there is only one
		in.Variants = len(variants)
		holder = variants[0]
	}
	if cont := holder.child("SW-VALUE-CONT"); cont != nil {
		in.Unit = cont.text("UNIT-DISPLAY-NAME")
		if phys := cont.child("SW-VALUES-PHYS"); phys != nil {
			in.Values, in.Dims = values(phys)
		}
		if coded := cont.child("SW-VALUES-CODED"); coded != nil {
			in.Coded, _ = values(coded)
			if in.Values == nil {
				_, in.Dims = values(coded)
			}
		}
	}
	for _, a := range holder.path("SW-AXIS-CONTS", "SW-AXIS-CONT") {
		axis := Axis{Category: a.text("CATEGORY"), Unit: a.text("UNIT-DISPLAY-NAME"), Ref: a.text("SW-INSTANCE-REF")}
		if phys := a.child("SW-VALUES-PHYS"); phys != nil {
			axis.Values, _ = values(phys)
		}
		in.Axes = append(in.Axes, axis)
	}
	return append(out, in)
}

// values returns the values below n in the order of the file and the sizes
// of the array they form. Values are grouped by the last dimension first: a
// map is a list of groups, one per Y, each holding the values along X.
func values(n *node) ([]Value, []int) {
	var out []Value
	var inner []int
	groups := 0
	for _, c := range n.kids {
		switch c.name {
		case "V":
			text := strings.TrimSpace(c.content)
			if f, err := strconv.ParseFloat(text, 64); err == nil {
				out = append(out, Value{Number: f})
			} else {
				out = append(out, Value{Text: text, IsText: true})
			}
		case "VT":
			out = append(out, Value{Text: c.content, IsText: true})
		case "VH":
			out = append(out, Value{Text: strings.Join(strings.Fields(c.content), ""), IsText: true})
		case "VG":
			v, dims := values(c)
			out = append(out, v...)
			if groups == 0 {
				inner = dims
			}
			groups++
		}
	}
	if groups > 0 {
		return out, append(inner, groups)
	}
	return out, []int{len(out)}
}

// ---------------------------------------------------------------------------
// the document as a tree

type node struct {
	name    string
	content string // character data directly inside the element
	kids    []*node
}

func (n *node) child(name string) *node {
	for _, c := range n.kids {
		if c.name == name {
			return c
		}
	}
	return nil
}

func (n *node) children(name string) []*node {
	var out []*node
	for _, c := range n.kids {
		if c.name == name {
			out = append(out, c)
		}
	}
	return out
}

// path returns the elements reached by following the names from n.
func (n *node) path(names ...string) []*node {
	level := []*node{n}
	for _, name := range names {
		var next []*node
		for _, l := range level {
			next = append(next, l.children(name)...)
		}
		level = next
	}
	return level
}

// text returns the text of a child element without surrounding blanks.
func (n *node) text(name string) string {
	if c := n.child(name); c != nil {
		return strings.TrimSpace(c.content)
	}
	return ""
}

func parseTree(data []byte) (*node, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.CharsetReader = latin1Reader
	var stack []*node
	var root *node
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &node{name: t.Name.Local}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.kids = append(parent.kids, n)
			} else if root == nil {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].content += string(t)
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("the document is empty")
	}
	return root, nil
}

// latin1Reader converts ISO-8859-1 input to UTF-8; the XML decoder itself
// only reads UTF-8.
func latin1Reader(charset string, in io.Reader) (io.Reader, error) {
	switch strings.ToUpper(charset) {
	case "ISO-8859-1", "ISO8859-1", "LATIN1", "WINDOWS-1252":
	default:
		return nil, fmt.Errorf("unsupported charset %s", charset)
	}
	b, err := io.ReadAll(in)
	if err != nil {
		return nil, err
	}
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return strings.NewReader(string(r)), nil
}
