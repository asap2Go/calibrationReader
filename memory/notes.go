package memory

import "strconv"

// maxNotes is the number of skipped lines that are described one by one.
// A file that is no data file at all has as many such lines as it is long.
const maxNotes = 100

// note is one skipped line.
type note struct {
	line   int
	reason string
}

// Notes collects the lines a reader of a data file left out, with their
// numbers. A reader that works on several parts of a file at once keeps
// the notes of every part and joins them in the order of the parts.
type Notes struct {
	lines   int // lines seen so far
	skipped []note
	total   int // skipped lines, also those that are not described
}

// Line starts the next line.
func (n *Notes) Line() { n.lines++ }

// Skip notes that the line started last was left out, and why.
func (n *Notes) Skip(reason string) {
	n.total++
	if len(n.skipped) < maxNotes {
		n.skipped = append(n.skipped, note{n.lines, reason})
	}
}

// Append adds the notes of the part of the file that follows the lines
// seen so far.
func (n *Notes) Append(o *Notes) {
	for _, s := range o.skipped {
		if len(n.skipped) == maxNotes {
			break
		}
		n.skipped = append(n.skipped, note{n.lines + s.line, s.reason})
	}
	n.total += o.total
	n.lines += o.lines
}

// Warnings returns one text for every skipped line, in the order of the
// file, and a last one with the number of lines that are not described.
func (n *Notes) Warnings() []string {
	if n.total == 0 {
		return nil
	}
	w := make([]string, 0, len(n.skipped)+1)
	for _, s := range n.skipped {
		w = append(w, "line "+strconv.Itoa(s.line)+" skipped: "+s.reason)
	}
	if more := n.total - len(n.skipped); more > 0 {
		w = append(w, strconv.Itoa(more)+" more lines skipped")
	}
	return w
}

// Image returns the image of what b holds, with the notes as its warnings.
func (n *Notes) Image(b *Builder) (*Image, error) {
	im, err := b.Image()
	if err != nil {
		return nil, err
	}
	im.Warnings = n.Warnings()
	return im, nil
}
