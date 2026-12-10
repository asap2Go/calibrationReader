package memory

import (
	"reflect"
	"testing"
)

// The notes of the parts of a file are those of the whole file: line
// numbers go on from part to part, and only the first lines are described.
func TestNotes(t *testing.T) {
	var whole Notes
	parts := make([]Notes, 3)
	for line := 1; line <= 300; line++ {
		part := &parts[(line-1)/100]
		whole.Line()
		part.Line()
		if line%2 == 0 {
			whole.Skip("not a record")
			part.Skip("not a record")
		}
	}
	var joined Notes
	for i := range parts {
		joined.Append(&parts[i])
	}
	want := whole.Warnings()
	if got := joined.Warnings(); !reflect.DeepEqual(got, want) {
		t.Errorf("joined parts give %d warnings, the whole file %d", len(got), len(want))
	}
	if len(want) != maxNotes+1 || want[0] != "line 2 skipped: not a record" ||
		want[maxNotes-1] != "line 200 skipped: not a record" || want[maxNotes] != "50 more lines skipped" {
		t.Errorf("warnings: %d, first %q, last two %q", len(want), want[0], want[len(want)-2:])
	}
	if w := new(Notes).Warnings(); w != nil {
		t.Errorf("warnings of a file without skipped lines: %q", w)
	}
}
