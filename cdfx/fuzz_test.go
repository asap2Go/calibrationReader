package cdfx

import (
	"os"
	"testing"
)

// A CDF file comes from another program: whatever it holds, reading it
// must end with a file or an error.
func FuzzParse(f *testing.F) {
	if demo, err := os.ReadFile("../testing/ASAP2_Demo_V171.cdfx"); err == nil {
		f.Add(demo)
	}
	for _, s := range []string{
		"",
		"<MSRSW/>",
		`<?xml version="1.0"?><MSRSW><SW-SYSTEMS><SW-SYSTEM><SW-INSTANCE-SPEC><SW-INSTANCE-TREE><SW-INSTANCE><SHORT-NAME>A</SHORT-NAME><CATEGORY>VALUE</CATEGORY><SW-VALUE-CONT><SW-VALUES-PHYS><V>1.5</V></SW-VALUES-PHYS></SW-VALUE-CONT></SW-INSTANCE></SW-INSTANCE-TREE></SW-INSTANCE-SPEC></SW-SYSTEM></SW-SYSTEMS></MSRSW>`,
		`<MSRSW><SW-INSTANCE><SHORT-NAME>M</SHORT-NAME><CATEGORY>MAP</CATEGORY><SW-VALUE-CONT><SW-ARRAYSIZE><V>2</V><V>2</V></SW-ARRAYSIZE><SW-VALUES-PHYS><VG><V>1</V><VT>two</VT></VG><VG><V>3</V></VG></SW-VALUES-PHYS></SW-VALUE-CONT><SW-AXIS-CONTS><SW-AXIS-CONT><SW-VALUES-PHYS><V>0</V><V>1</V></SW-VALUES-PHYS></SW-AXIS-CONT></SW-AXIS-CONTS></SW-INSTANCE></MSRSW>`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		Parse(data)
	})
}
