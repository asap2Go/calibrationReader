package srec19

import "testing"

func TestDecodeS1S2S3(t *testing.T) {
	text := "S005000048446E\nS1051000AABB85\nS205012345CCC5\nS30701234567DDEE5D\nS9030000FC\n"
	h, err := decodeText(text, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[uint32]byte{0x1000: 0xAA, 0x1001: 0xBB, 0x012345: 0xCC, 0x01234567: 0xDD, 0x01234568: 0xEE}
	if h.Size() != len(want) {
		t.Fatalf("got %v", h)
	}
	for a, v := range want {
		if got, _ := h.Byte(a); got != v {
			t.Fatalf("0x%X: got %02X want %02X", a, got, v)
		}
	}
}

func TestDecodeRejectsBadChecksum(t *testing.T) {
	if _, err := decodeText("S1051000AABB84\n", 1, nil); err == nil {
		t.Fatal("bad checksum not detected")
	}
}
