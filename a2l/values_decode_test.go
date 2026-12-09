package a2l

import (
	"encoding/binary"
	"math"
	"math/rand"
	"testing"
)

// referenceReorder is the former allocating implementation, kept as test oracle.
func referenceReorder(b []byte, order ByteOrderEnum) []byte {
	n := len(b)
	out := make([]byte, n)
	switch order {
	case MsbFirst, LittleEndian:
		copy(out, b)
	case MsbFirstMswLast:
		for w := 0; w < n/2; w++ {
			copy(out[(n/2-1-w)*2:], b[w*2:w*2+2])
		}
		if n == 1 {
			out[0] = b[0]
		}
	case MsbLastMswFirst:
		for w := 0; w < n/2; w++ {
			out[w*2], out[w*2+1] = b[w*2+1], b[w*2]
		}
		if n == 1 {
			out[0] = b[0]
		}
	default:
		for i := 0; i < n; i++ {
			out[i] = b[n-1-i]
		}
	}
	return out
}

func referenceDecode(b []byte, dt DataTypeEnum, order ByteOrderEnum) float64 {
	be := referenceReorder(b, order)
	switch dt {
	case UBYTE:
		return float64(be[0])
	case SBYTE:
		return float64(int8(be[0]))
	case UWORD:
		return float64(binary.BigEndian.Uint16(be))
	case SWORD:
		return float64(int16(binary.BigEndian.Uint16(be)))
	case ULONG:
		return float64(binary.BigEndian.Uint32(be))
	case SLONG:
		return float64(int32(binary.BigEndian.Uint32(be)))
	case AUint64:
		return float64(binary.BigEndian.Uint64(be))
	case AInt64:
		return float64(int64(binary.BigEndian.Uint64(be)))
	case Float16Ieee:
		return float16ToFloat64(binary.BigEndian.Uint16(be))
	case Float32Ieee:
		return float64(math.Float32frombits(binary.BigEndian.Uint32(be)))
	case Float64Ieee:
		return math.Float64frombits(binary.BigEndian.Uint64(be))
	}
	return math.NaN()
}

func TestDecodeValueMatchesReference(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	orders := []ByteOrderEnum{MsbLast, MsbFirst, LittleEndian, BigEndian, MsbFirstMswLast, MsbLastMswFirst, undefinedByteorder}
	dts := []DataTypeEnum{UBYTE, SBYTE, UWORD, SWORD, ULONG, SLONG, AUint64, AInt64, Float16Ieee, Float32Ieee, Float64Ieee}
	for i := 0; i < 20000; i++ {
		dt := dts[r.Intn(len(dts))]
		order := orders[r.Intn(len(orders))]
		size, _ := dataTypeInfo(dt)
		b := make([]byte, size)
		r.Read(b)
		got, err := decodeValue(b, dt, order)
		if err != nil {
			t.Fatal(err)
		}
		want := referenceDecode(b, dt, order)
		if math.Float64bits(got) != math.Float64bits(want) && !(math.IsNaN(got) && math.IsNaN(want)) {
			t.Fatalf("%s %s % X: got %v want %v", dt, order, b, got, want)
		}
	}
}

// referenceReorderFnc is the former implementation (allocating per element), kept as oracle.
func referenceReorderFnc(vals []float64, act, sto []int, columnDir bool) []float64 {
	total := 1
	for _, a := range act {
		total *= a
	}
	out := make([]float64, 0, total)
	idx := make([]int, len(act))
	for k := 0; k < total; k++ {
		rem := k
		for d := range act {
			idx[d] = rem % act[d]
			rem /= act[d]
		}
		off, stride := 0, 1
		order := make([]int, len(act))
		for d := range order {
			order[d] = d
		}
		if columnDir && len(act) >= 2 {
			order[0], order[1] = 1, 0
		}
		for _, d := range order {
			off += idx[d] * stride
			stride *= sto[d]
		}
		out = append(out, vals[off])
	}
	return out
}

func TestReorderFncMatchesReference(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for i := 0; i < 3000; i++ {
		n := 1 + r.Intn(5)
		act, sto := make([]int, n), make([]int, n)
		total := 1
		for d := range act {
			sto[d] = 1 + r.Intn(5)
			act[d] = 1 + r.Intn(sto[d])
			if r.Intn(2) == 0 {
				act[d] = sto[d]
			}
			total *= sto[d]
		}
		vals := make([]float64, total)
		for j := range vals {
			vals[j] = float64(j)
		}
		col := r.Intn(2) == 0
		got := reorderFnc(append([]float64(nil), vals...), act, sto, col)
		want := referenceReorderFnc(vals, act, sto, col)
		if len(got) != len(want) {
			t.Fatalf("len %d want %d (act %v sto %v col %v)", len(got), len(want), act, sto, col)
		}
		for j := range got {
			if got[j] != want[j] {
				t.Fatalf("act %v sto %v col %v: got %v want %v", act, sto, col, got, want)
			}
		}
	}
}
