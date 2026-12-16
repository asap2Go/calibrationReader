package ihex32

import "testing"

func TestDecodeRecordTypes(t *testing.T) {
	// type 02 (segment base 0x1000 -> 0x10000) and type 04 (linear base 0x0002 -> 0x20000)
	text := ":020000021000EC\n:0100000011EE\n:020000040002F8\n:02001000223399\n:00000001FF\n"
	h, err := decodeText(text, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[uint32]byte{0x10000: 0x11, 0x20010: 0x22, 0x20011: 0x33}
	if h.Size() != len(want) {
		t.Fatalf("got %v", h)
	}
	for a, v := range want {
		if got, _ := h.Byte(a); got != v {
			t.Fatalf("0x%X: got %02X want %02X (%v)", a, got, v, h)
		}
	}
}

func TestDecodeRejectsBadChecksumAndOverlap(t *testing.T) {
	if _, err := decodeText(":0100000011EF\n", 1, nil); err == nil {
		t.Fatal("bad checksum not detected")
	}
	if _, err := decodeText(":0100000011EE\n:0100000011EE\n", 1, nil); err == nil {
		t.Fatal("overlapping data not detected")
	}
}
