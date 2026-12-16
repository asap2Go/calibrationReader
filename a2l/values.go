package a2l

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Memory gives read access to an ECU memory image (Intel HEX, S19, ...).
// The returned slice may alias the image and is treated as read-only.
type Memory interface {
	ReadBytes(addr uint32, n uint32) ([]byte, error)
}

// AxisValues holds the axis points of one dimension of a calibration object.
type AxisValues struct {
	Attribute string    // STD_AXIS, COM_AXIS, FIX_AXIS, RES_AXIS, CURVE_AXIS
	Ref       string    // referenced AXIS_PTS / CURVE for COM_, RES_ and CURVE_AXIS
	Raw       []float64 // ECU internal values (nil for CURVE_AXIS)
	Phys      []float64
	Text      []string // set when the axis uses a verbal conversion
	// DataType is the data type the axis points have in memory (UBYTE,
	// SWORD, FLOAT32_IEEE, ...); empty for axes that are not stored as points.
	DataType string
	Format   string // display format of the axis points
	Unit     string // physical unit of the axis points
}

// CalibrationValues is the decoded content of a CHARACTERISTIC, AXIS_PTS or BLOB.
// Multi-dimensional values are flattened with the X index varying fastest,
// independent of the memory layout (ROW_DIR / COLUMN_DIR).
type CalibrationValues struct {
	Name   string
	Kind   string // VALUE, VAL_BLK, CURVE, MAP, CUBOID, CUBE_4, CUBE_5, ASCII, AXIS_PTS, BLOB
	Dims   []int  // X first
	Raw    []float64
	Phys   []float64
	Text   []string // set when the values use a verbal conversion
	String string   // ASCII
	Bytes  []byte   // BLOB
	// DataType is the data type the values have in memory (UBYTE, SWORD,
	// FLOAT32_IEEE, ...); empty for BLOB and for calculated values.
	DataType string
	Axes     []AxisValues
	// RescalePairs is set for AXIS_PTS with AXIS_RESCALE_X: (axis, virtual) pairs.
	RescalePairs [][2]float64
	// Format is the display format ("%<length>.<layout>") from FORMAT or the COMPU_METHOD.
	Format string
	// Unit is the physical unit of the COMPU_METHOD.
	Unit string
	// LowerLimit/UpperLimit are the physical limits of the object (EXTENDED_LIMITS
	// when present, the mandatory limits otherwise). LimitsSet is false when the
	// object has no limits (BLOB, ASCII).
	LowerLimit, UpperLimit float64
	LimitsSet              bool

	decreasing bool // AXIS_PTS deposited with INDEX_DECR
}

// Decimals returns the number of decimal places of the display format, or -1.
func (cv *CalibrationValues) Decimals() int {
	f := strings.Trim(cv.Format, "\" ")
	i := strings.IndexByte(f, '.')
	if i < 0 {
		return -1
	}
	d, err := strconv.Atoi(f[i+1:])
	if err != nil {
		return -1
	}
	return d
}

var axisSuffix = [5]string{"X", "Y", "Z", "4", "5"}

// ---------------------------------------------------------------------------
// record layout elements

type rlKind int

const (
	rlFncValues rlKind = iota
	rlAxisPts
	rlNoAxisPts
	rlAxisRescale
	rlNoRescale
	rlOffset
	rlShiftOp
	rlDistOp
	rlIdentification
	rlReserved
	rlRipAddrW
	rlRipAddr
	rlSrcAddr
)

type rlElement struct {
	kind     rlKind
	pos      uint16
	dim      int // 0..4 for per-axis elements
	datatype DataTypeEnum
	size     uint32 // RESERVED
	decr     bool
	addr     AddrTypeEnum
	maxPairs int
}

func (k rlKind) String() string {
	return [...]string{"FNC_VALUES", "AXIS_PTS", "NO_AXIS_PTS", "AXIS_RESCALE", "NO_RESCALE", "OFFSET",
		"SHIFT_OP", "DIST_OP", "IDENTIFICATION", "RESERVED", "RIP_ADDR_W", "RIP_ADDR", "SRC_ADDR"}[k]
}

func (rl *RecordLayout) elements() ([]rlElement, error) {
	var el []rlElement
	add := func(set bool, e rlElement) {
		if set {
			el = append(el, e)
		}
	}
	if rl.FncValues.PositionSet {
		el = append(el, rlElement{kind: rlFncValues, pos: rl.FncValues.Position, datatype: rl.FncValues.Datatype, addr: rl.FncValues.Addresstype})
	}
	ap := []struct {
		set  bool
		pos  uint16
		dt   DataTypeEnum
		incr indexOrderEnum
		addr AddrTypeEnum
	}{
		{rl.AxisPtsX.PositionSet, rl.AxisPtsX.Position, rl.AxisPtsX.Datatype, rl.AxisPtsX.IndexIncr, rl.AxisPtsX.Addressing},
		{rl.AxisPtsY.PositionSet, rl.AxisPtsY.Position, rl.AxisPtsY.Datatype, rl.AxisPtsY.IndexIncr, rl.AxisPtsY.Addressing},
		{rl.AxisPtsZ.PositionSet, rl.AxisPtsZ.Position, rl.AxisPtsZ.Datatype, rl.AxisPtsZ.IndexIncr, rl.AxisPtsZ.Addressing},
		{rl.AxisPts4.PositionSet, rl.AxisPts4.Position, rl.AxisPts4.Datatype, rl.AxisPts4.IndexIncr, rl.AxisPts4.Addressing},
		{rl.AxisPts5.PositionSet, rl.AxisPts5.Position, rl.AxisPts5.Datatype, rl.AxisPts5.IndexIncr, rl.AxisPts5.Addressing},
	}
	for d, a := range ap {
		add(a.set, rlElement{kind: rlAxisPts, pos: a.pos, dim: d, datatype: a.dt, decr: a.incr == indexDecr, addr: a.addr})
	}
	type pd struct {
		set bool
		pos uint16
		dt  DataTypeEnum
	}
	perDim := func(kind rlKind, list [5]pd) {
		for d, x := range list {
			add(x.set, rlElement{kind: kind, pos: x.pos, dim: d, datatype: x.dt})
		}
	}
	perDim(rlNoAxisPts, [5]pd{
		{rl.NoAxisPtsX.PositionSet, rl.NoAxisPtsX.Position, rl.NoAxisPtsX.Datatype},
		{rl.NoAxisPtsY.PositionSet, rl.NoAxisPtsY.Position, rl.NoAxisPtsY.Datatype},
		{rl.NoAxisPtsZ.PositionSet, rl.NoAxisPtsZ.Position, rl.NoAxisPtsZ.Datatype},
		{rl.NoAxisPts4.PositionSet, rl.NoAxisPts4.Position, rl.NoAxisPts4.Datatype},
		{rl.NoAxisPts5.PositionSet, rl.NoAxisPts5.Position, rl.NoAxisPts5.Datatype}})
	perDim(rlOffset, [5]pd{
		{rl.OffsetX.PositionSet, rl.OffsetX.Position, rl.OffsetX.Datatype},
		{rl.OffsetY.PositionSet, rl.OffsetY.Position, rl.OffsetY.Datatype},
		{rl.OffsetZ.PositionSet, rl.OffsetZ.Position, rl.OffsetZ.Datatype},
		{rl.Offset4.PositionSet, rl.Offset4.Position, rl.Offset4.Datatype},
		{rl.Offset5.PositionSet, rl.Offset5.Position, rl.Offset5.Datatype}})
	perDim(rlShiftOp, [5]pd{
		{rl.ShiftOpX.PositionSet, rl.ShiftOpX.Position, rl.ShiftOpX.Datatype},
		{rl.ShiftOpY.PositionSet, rl.ShiftOpY.Position, rl.ShiftOpY.Datatype},
		{rl.ShiftOpZ.PositionSet, rl.ShiftOpZ.Position, rl.ShiftOpZ.Datatype},
		{rl.ShiftOp4.PositionSet, rl.ShiftOp4.Position, rl.ShiftOp4.Datatype},
		{rl.ShiftOp5.PositionSet, rl.ShiftOp5.Position, rl.ShiftOp5.Datatype}})
	perDim(rlDistOp, [5]pd{
		{rl.DistOpX.PositionSet, rl.DistOpX.Position, rl.DistOpX.Datatype},
		{rl.DistOpY.PositionSet, rl.DistOpY.Position, rl.DistOpY.Datatype},
		{rl.DistOpZ.PositionSet, rl.DistOpZ.Position, rl.DistOpZ.Datatype},
		{rl.DistOp4.PositionSet, rl.DistOp4.Position, rl.DistOp4.Datatype},
		{rl.DistOp5.PositionSet, rl.DistOp5.Position, rl.DistOp5.Datatype}})
	perDim(rlRipAddr, [5]pd{
		{rl.RipAddrX.positionSet, rl.RipAddrX.position, rl.RipAddrX.datatype},
		{rl.RipAddrY.PositionSet, rl.RipAddrY.Position, rl.RipAddrY.Datatype},
		{rl.RipAddrZ.PositionSet, rl.RipAddrZ.Position, rl.RipAddrZ.Datatype},
		{rl.RipAddr4.PositionSet, rl.RipAddr4.Position, rl.RipAddr4.Datatype},
		{rl.RipAddr5.PositionSet, rl.RipAddr5.Position, rl.RipAddr5.Datatype}})
	perDim(rlSrcAddr, [5]pd{
		{rl.SrcAddrX.positionSet, rl.SrcAddrX.position, rl.SrcAddrX.datatype},
		{rl.SrcAddrY.positionSet, rl.SrcAddrY.position, rl.SrcAddrY.datatype},
		{rl.SrcAddrZ.positionSet, rl.SrcAddrZ.position, rl.SrcAddrZ.datatype},
		{rl.SrcAddr4.positionSet, rl.SrcAddr4.position, rl.SrcAddr4.datatype},
		{rl.SrcAddr5.positionSet, rl.SrcAddr5.position, rl.SrcAddr5.datatype}})
	add(rl.RipAddrW.PositionSet, rlElement{kind: rlRipAddrW, pos: rl.RipAddrW.Position, datatype: rl.RipAddrW.Datatype})
	add(rl.Identification.PositionSet, rlElement{kind: rlIdentification, pos: rl.Identification.Position, datatype: rl.Identification.Datatype})
	add(rl.NoRescaleX.PositionSet, rlElement{kind: rlNoRescale, pos: rl.NoRescaleX.Position, datatype: rl.NoRescaleX.Datatype})
	add(rl.AxisRescaleX.PositionSet, rlElement{kind: rlAxisRescale, pos: rl.AxisRescaleX.Position, datatype: rl.AxisRescaleX.Datatype,
		decr: rl.AxisRescaleX.IndexIncr == indexDecr, addr: rl.AxisRescaleX.Adressing, maxPairs: int(rl.AxisRescaleX.MaxNumberOfRescalePairs)})
	reserved := rl.ReservedList
	if len(reserved) == 0 && rl.Reserved.PositionSet {
		reserved = []Reserved{rl.Reserved}
	}
	for _, r := range reserved {
		size := uint32(1)
		switch r.DataSize {
		case WORD:
			size = 2
		case LONG:
			size = 4
		}
		el = append(el, rlElement{kind: rlReserved, pos: r.Position, size: size})
	}
	sort.SliceStable(el, func(i, j int) bool { return el[i].pos < el[j].pos })
	for i := 1; i < len(el); i++ {
		if el[i].pos == el[i-1].pos {
			return el, fmt.Errorf("record layout %s: position %d used twice (%s, %s)", rl.Name, el[i].pos, el[i-1].kind, el[i].kind)
		}
	}
	return el, nil
}

// axisDataType returns the data type of the axis points of dimension d that
// the record layout stores, or "" when it stores none.
func (li *layoutInfo) axisDataType(d int) string {
	for _, e := range li.el {
		if e.dim == d && (e.kind == rlAxisPts || e.kind == rlAxisRescale) {
			return string(e.datatype)
		}
	}
	return ""
}

func (rl *RecordLayout) fixNoAxisPts(d int) (int, bool) {
	f := [5]struct {
		n   uint16
		set bool
	}{
		{rl.FixNoAxisPtsX.NumberOfAxisPoints, rl.FixNoAxisPtsX.NumberOfAxisPointsSet},
		{rl.FixNoAxisPtsY.NumberOfAxisPoints, rl.FixNoAxisPtsY.NumberOfAxisPointsSet},
		{rl.FixNoAxisPtsZ.NumberOfAxisPoints, rl.FixNoAxisPtsZ.NumberOfAxisPointsSet},
		{rl.FixNoAxisPts4.NumberOfAxisPoints, rl.FixNoAxisPts4.NumberOfAxisPointsSet},
		{rl.FixNoAxisPts5.NumberOfAxisPoints, rl.FixNoAxisPts5.NumberOfAxisPointsSet},
	}[d]
	return int(f.n), f.set
}

// ---------------------------------------------------------------------------
// low level memory access

// DataTypeSize returns the size in bytes of an ASAM data type.
func DataTypeSize(dt DataTypeEnum) uint32 {
	switch dt {
	case UBYTE, SBYTE:
		return 1
	case UWORD, SWORD, Float16Ieee:
		return 2
	case ULONG, SLONG, Float32Ieee:
		return 4
	case AUint64, AInt64, Float64Ieee:
		return 8
	}
	return 0
}

// data type classes for alignment lookup
const (
	alignByte = iota
	alignWord
	alignLong
	alignInt64
	alignFloat16
	alignFloat32
	alignFloat64
	numAlignClasses
)

// alignTable holds the alignment border per data type class of one record layout.
type alignTable [numAlignClasses]uint32

// dataTypeInfo returns size and alignment class of an ASAM data type (size 0 = unsupported).
func dataTypeInfo(dt DataTypeEnum) (uint32, int) {
	switch dt {
	case UBYTE, SBYTE:
		return 1, alignByte
	case UWORD, SWORD:
		return 2, alignWord
	case ULONG, SLONG:
		return 4, alignLong
	case AUint64, AInt64:
		return 8, alignInt64
	case Float16Ieee:
		return 2, alignFloat16
	case Float32Ieee:
		return 4, alignFloat32
	case Float64Ieee:
		return 8, alignFloat64
	}
	return 0, 0
}

// memReader reads consecutive values from the memory image. It deliberately
// holds only small data: a pointer to a large RecordLayout here would escape
// to the heap because of the interface call on mem.
type memReader struct {
	mem   Memory
	align *alignTable
	order ByteOrderEnum
	pos   uint32
	// nearOffset is added to pointers inside records (ECU_CALIBRATION_OFFSET)
	nearOffset uint32
	// trace, when set, collects where every value (axis point, function
	// value) is stored. readVal then returns the index into trace instead of
	// the value, so the index travels through the same reordering as the
	// value would and tells where each logical element lives.
	trace *[]valueLoc
}

// valueLoc is the memory location of one stored value.
type valueLoc struct {
	addr  uint32
	dt    DataTypeEnum
	order ByteOrderEnum
}

// readVal reads one value of an object (as opposed to structural fields
// such as NO_AXIS_PTS); see memReader.trace.
func (r *memReader) readVal(dt DataTypeEnum) (float64, error) {
	if r.trace == nil {
		return r.read(dt)
	}
	size, class := dataTypeInfo(dt)
	if size == 0 {
		return 0, fmt.Errorf("unsupported datatype %q", dt)
	}
	r.alignTo(class)
	if _, err := r.mem.ReadBytes(r.pos, size); err != nil {
		return 0, err
	}
	*r.trace = append(*r.trace, valueLoc{r.pos, dt, r.order})
	r.pos += size
	return float64(len(*r.trace) - 1), nil
}

func pickAlign(rlSet bool, rlVal uint16, mcSet bool, mcVal uint16, def uint32) uint32 {
	if rlSet && rlVal > 0 {
		return uint32(rlVal)
	}
	if mcSet && mcVal > 0 {
		return uint32(mcVal)
	}
	return def
}

// alignments resolves the alignment per data type class: RECORD_LAYOUT, then
// MOD_COMMON, then the defaults of the standard. rl may be nil.
func (m *Module) alignments(rl *RecordLayout) alignTable {
	mc := &m.ModCommon
	if rl == nil {
		rl = &RecordLayout{}
	}
	var t alignTable
	t[alignByte] = pickAlign(rl.AlignmentByte.AlignmentBorderSet, rl.AlignmentByte.AlignmentBorder, mc.AlignmentByte.AlignmentBorderSet, mc.AlignmentByte.AlignmentBorder, 1)
	t[alignWord] = pickAlign(rl.AlignmentWord.AlignmentBorderSet, rl.AlignmentWord.AlignmentBorder, mc.AlignmentWord.AlignmentBorderSet, mc.AlignmentWord.AlignmentBorder, 2)
	t[alignLong] = pickAlign(rl.AlignmentLong.AlignmentBorderSet, rl.AlignmentLong.AlignmentBorder, mc.AlignmentLong.AlignmentBorderSet, mc.AlignmentLong.AlignmentBorder, 4)
	t[alignInt64] = pickAlign(rl.AlignmentInt64.AlignmentBorderSet, rl.AlignmentInt64.AlignmentBorder, mc.AlignmentInt64.AlignmentBorderSet, mc.AlignmentInt64.AlignmentBorder, 8)
	t[alignFloat16] = pickAlign(rl.AlignmentFloat16Ieee.AlignmentBorderSet, rl.AlignmentFloat16Ieee.AlignmentBorder, mc.AlignmentFloat16Ieee.AlignmentBorderSet, mc.AlignmentFloat16Ieee.AlignmentBorder, 2)
	t[alignFloat32] = pickAlign(rl.AlignmentFloat32Ieee.AlignmentBorderSet, rl.AlignmentFloat32Ieee.AlignmentBorder, mc.AlignmentFloat32Ieee.AlignmentBorderSet, mc.AlignmentFloat32Ieee.AlignmentBorder, 4)
	t[alignFloat64] = pickAlign(rl.AlignmentFloat64Ieee.AlignmentBorderSet, rl.AlignmentFloat64Ieee.AlignmentBorder, mc.AlignmentFloat64Ieee.AlignmentBorderSet, mc.AlignmentFloat64Ieee.AlignmentBorder, 8)
	return t
}

// layoutInfo is the prepared form of a RECORD_LAYOUT: sorted elements and
// alignment table, computed once per module instead of once per object.
type layoutInfo struct {
	rl    *RecordLayout
	el    []rlElement
	err   error
	align alignTable
}

func (m *Module) newLayoutInfo(rl *RecordLayout) *layoutInfo {
	el, err := rl.elements()
	return &layoutInfo{rl: rl, el: el, err: err, align: m.alignments(rl)}
}

// prepareLayouts builds the caches of resolved dependencies (record layouts,
// conversions, formulas). It is called once after parsing; afterwards the
// caches are only read, so decoding may run concurrently.
func (m *Module) prepareLayouts() {
	m.noteMisplacedKeywords() // before the instances add objects of their own
	m.layouts = make(map[string]*layoutInfo, len(m.RecordLayouts))
	for name := range m.RecordLayouts {
		rl := m.RecordLayouts[name]
		m.layouts[name] = m.newLayoutInfo(&rl)
	}
	if len(m.instances) > 0 {
		if m.Characteristics == nil {
			m.Characteristics = map[string]Characteristic{}
		}
		if m.AxisPts == nil {
			m.AxisPts = map[string]axisPts{}
		}
		if m.blobs == nil {
			m.blobs = map[string]blob{}
		}
		if m.Measurements == nil {
			m.Measurements = map[string]measurement{}
		}
		m.expandInstances()
	}
	if len(m.variantCoding.varCharacteristic) > 0 {
		m.expandVariants()
	}
	m.prepareConversions()
	m.prepareFormulas()
	m.curvesOnAxis = m.findAlternateCurves()
}

// layout returns the prepared record layout. Modules that were not built by
// the parser (no cache) get an uncached layout.
func (m *Module) layout(name string) (*layoutInfo, bool) {
	if li, ok := m.layouts[name]; ok {
		return li, true
	}
	rl, ok := m.RecordLayouts[name]
	if !ok {
		return nil, false
	}
	return m.newLayoutInfo(&rl), true
}

func (r *memReader) alignTo(class int) {
	if a := r.align[class]; a > 1 && r.pos%a != 0 {
		r.pos += a - r.pos%a
	}
}

// loadUint assembles an unsigned integer from 1, 2, 4 or 8 bytes in the given byte order.
func loadUint(b []byte, order ByteOrderEnum) uint64 {
	n := len(b)
	var v uint64
	switch order {
	case MsbFirst, LittleEndian: // Motorola (LITTLE_ENDIAN is the deprecated alias, see spec)
		for i := 0; i < n; i++ {
			v = v<<8 | uint64(b[i])
		}
	case MsbFirstMswLast: // big endian words, first word least significant
		if n == 1 {
			return uint64(b[0])
		}
		for w := n/2 - 1; w >= 0; w-- {
			v = v<<16 | uint64(b[2*w])<<8 | uint64(b[2*w+1])
		}
	case MsbLastMswFirst: // little endian words, first word most significant
		if n == 1 {
			return uint64(b[0])
		}
		for w := 0; w < n/2; w++ {
			v = v<<16 | uint64(b[2*w+1])<<8 | uint64(b[2*w])
		}
	default: // MSB_LAST (Intel), BIG_ENDIAN alias, or unset
		for i := n - 1; i >= 0; i-- {
			v = v<<8 | uint64(b[i])
		}
	}
	return v
}

// decodeValue converts the raw bytes of one value into a float64 without allocating.
func decodeValue(b []byte, dt DataTypeEnum, order ByteOrderEnum) (float64, error) {
	if len(b) == 0 {
		return 0, fmt.Errorf("no data for datatype %q", dt)
	}
	v := loadUint(b, order)
	switch dt {
	case UBYTE:
		return float64(uint8(v)), nil
	case SBYTE:
		return float64(int8(v)), nil
	case UWORD:
		return float64(uint16(v)), nil
	case SWORD:
		return float64(int16(v)), nil
	case ULONG:
		return float64(uint32(v)), nil
	case SLONG:
		return float64(int32(v)), nil
	case AUint64:
		return float64(v), nil
	case AInt64:
		return float64(int64(v)), nil
	case Float16Ieee:
		return float16ToFloat64(uint16(v)), nil
	case Float32Ieee:
		return float64(math.Float32frombits(uint32(v))), nil
	case Float64Ieee:
		return math.Float64frombits(v), nil
	}
	return 0, fmt.Errorf("unsupported datatype %q", dt)
}

func float16ToFloat64(h uint16) float64 {
	sign := 1.0
	if h&0x8000 != 0 {
		sign = -1
	}
	exp := int((h >> 10) & 0x1f)
	frac := float64(h & 0x3ff)
	switch exp {
	case 0:
		return sign * math.Ldexp(frac, -24)
	case 31:
		if frac == 0 {
			return sign * math.Inf(1)
		}
		return math.NaN()
	}
	return sign * math.Ldexp(1+frac/1024, exp-15)
}

func (r *memReader) read(dt DataTypeEnum) (float64, error) {
	size, class := dataTypeInfo(dt)
	if size == 0 {
		return 0, fmt.Errorf("unsupported datatype %q", dt)
	}
	r.alignTo(class)
	b, err := r.mem.ReadBytes(r.pos, size)
	if err != nil {
		return 0, err
	}
	r.pos += size
	return decodeValue(b, dt, r.order)
}

func (r *memReader) readN(dt DataTypeEnum, n int) ([]float64, error) {
	out := make([]float64, n)
	for i := range out {
		v, err := r.readVal(dt)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// readIndirect follows a PBYTE/PWORD/PLONG/PLONGLONG pointer stored at the current position.
func (r *memReader) readPointer(at AddrTypeEnum) (uint32, error) {
	var dt DataTypeEnum
	switch at {
	case PBYTE:
		dt = UBYTE
	case PWORD:
		dt = UWORD
	case PLONG:
		dt = ULONG
	case PLONGLONG:
		dt = AUint64
	default:
		return 0, fmt.Errorf("unsupported address type %q", at)
	}
	v, err := r.read(dt)
	return uint32(v), err
}

// readBlock reads n values either directly at the current position or via pointer.
func (r *memReader) readBlock(dt DataTypeEnum, n int, at AddrTypeEnum) ([]float64, error) {
	if at == DIRECT || at == undefinedAddrtype {
		return r.readN(dt, n)
	}
	target, err := r.readPointer(at)
	if err != nil {
		return nil, err
	}
	sub := *r
	sub.pos = target + r.nearOffset
	return sub.readN(dt, n)
}

func parseAddress(s string) (uint32, error) {
	v, err := strconv.ParseUint(strings.TrimSpace(s), 0, 32)
	return uint32(v), err
}

func (m *Module) byteOrder(local ByteOrder) ByteOrderEnum {
	if local.ByteOrderSet {
		return local.ByteOrder
	}
	if m.ModCommon.ByteOrder.ByteOrderSet {
		return m.ModCommon.ByteOrder.ByteOrder
	}
	return MsbLast
}

// ---------------------------------------------------------------------------
// record layout walk

type layoutResult struct {
	noAxis   [5]int // -1 when not stored in memory
	axisRaw  [5][]float64
	axisDecr [5]bool
	offset   [5]*float64
	shift    [5]*float64
	dist     [5]*float64
	rescale  [][2]float64
	fncRaw   []float64 // logical order, X fastest
	dims     []int
	ident    *float64
	fncFound bool
}

// walk decodes a record layout starting at addr.
// axisCount returns the number of axis points of dimension d that is known
// without reading the record (COM_AXIS, FIX_AXIS, ...), or -1.
// maxPts is the maximum number of axis points per dimension.
// axisOrder overrides order for the axis points of a dimension (BYTE_ORDER
// at AXIS_DESCR); empty entries use order.
// curvesRow is the distance between two values of a curve stored with
// FNC_VALUES ALTERNATE_CURVES (see alternateCurvesRow), 0 for other objects.
func (m *Module) walk(li *layoutInfo, mem Memory, addr uint32, order ByteOrderEnum, axisOrder [5]ByteOrderEnum, ndims int,
	axisCount func(d int) int, maxPts [5]int, valBlkDims []int, curvesRow uint32, trace *[]valueLoc) (*layoutResult, error) {

	if li.err != nil {
		return nil, li.err
	}
	el, rl := li.el, li.rl
	r := &memReader{mem: mem, align: &li.align, order: order, pos: addr, nearOffset: m.calibrationOffset(), trace: trace}
	res := &layoutResult{}
	for d := range res.noAxis {
		res.noAxis[d] = -1
	}
	static := rl.StaticRecordLayout.valueSet && rl.StaticRecordLayout.value
	// STATIC_ADDRESS_OFFSETS: every element keeps the offset it has with the
	// maximum number of axis points, but FNC_VALUES are stored compactly
	staticOffsets := rl.StaticAddressOffsets.valueSet && rl.StaticAddressOffsets.value
	actual := func(d int) int {
		if res.noAxis[d] >= 0 {
			return res.noAxis[d]
		}
		if n := axisCount(d); n >= 0 {
			return n
		}
		if n, ok := rl.fixNoAxisPts(d); ok {
			return n
		}
		return maxPts[d]
	}
	stored := func(d int) int {
		if static || staticOffsets {
			if n, ok := rl.fixNoAxisPts(d); ok {
				return n
			}
			if maxPts[d] > 0 {
				return maxPts[d]
			}
		}
		return actual(d)
	}
	var fncIndexMode indexModeEnum = rl.FncValues.IndexMode
	// alternateAxis is the axis whose points are stored between the function
	// values (ALTERNATE_WITH_X / _WITH_Y), or -1
	alternateAxis := -1
	switch fncIndexMode {
	case AlternateWithX:
		alternateAxis = 0
	case AlternateWithY:
		alternateAxis = 1
	}

	for _, e := range el {
		switch e.kind {
		case rlNoAxisPts:
			v, err := r.read(e.datatype)
			if err != nil {
				return nil, err
			}
			res.noAxis[e.dim] = int(v)
			if maxPts[e.dim] > 0 && int(v) > maxPts[e.dim] {
				return nil, fmt.Errorf("NO_AXIS_PTS_%s = %d exceeds maximum %d", axisSuffix[e.dim], int(v), maxPts[e.dim])
			}
		case rlNoRescale:
			v, err := r.read(e.datatype)
			if err != nil {
				return nil, err
			}
			res.noAxis[0] = int(v) // number of rescale pairs, used by AXIS_RESCALE_X
		case rlAxisPts:
			if e.dim == alternateAxis {
				continue // read together with FNC_VALUES
			}
			n, s := actual(e.dim), stored(e.dim)
			if o := axisOrder[e.dim]; o != "" {
				r.order = o
			}
			vals, err := r.readBlock(e.datatype, s, e.addr)
			r.order = order
			if err != nil {
				return nil, err
			}
			vals = vals[:n]
			if e.decr {
				reverse(vals)
			}
			res.axisRaw[e.dim] = vals
			res.axisDecr[e.dim] = e.decr
		case rlAxisRescale:
			n := res.noAxis[0]
			if n < 0 {
				n = e.maxPairs
			}
			s := n
			if (static || staticOffsets) && e.maxPairs > 0 {
				s = e.maxPairs
			}
			vals, err := r.readBlock(e.datatype, 2*s, e.addr)
			if err != nil {
				return nil, err
			}
			pairs := make([][2]float64, n)
			for i := 0; i < n; i++ {
				pairs[i] = [2]float64{vals[2*i], vals[2*i+1]}
			}
			if e.decr {
				for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
					pairs[i], pairs[j] = pairs[j], pairs[i]
				}
			}
			res.rescale = pairs
			res.noAxis[0] = -1
		case rlOffset, rlShiftOp, rlDistOp:
			v, err := r.read(e.datatype)
			if err != nil {
				return nil, err
			}
			switch e.kind {
			case rlOffset:
				res.offset[e.dim] = &v
			case rlShiftOp:
				res.shift[e.dim] = &v
			default:
				res.dist[e.dim] = &v
			}
		case rlIdentification:
			v, err := r.read(e.datatype)
			if err != nil {
				return nil, err
			}
			res.ident = &v
		case rlRipAddrW, rlRipAddr, rlSrcAddr:
			if _, err := r.read(e.datatype); err != nil {
				return nil, err
			}
		case rlReserved:
			r.pos += e.size
		case rlFncValues:
			res.fncFound = true
			var act, sto []int
			if valBlkDims != nil {
				act, sto = valBlkDims, valBlkDims
			} else {
				for d := 0; d < ndims; d++ {
					act = append(act, actual(d))
					sto = append(sto, stored(d))
				}
			}
			res.dims = act
			if fncIndexMode == AlternateCurves {
				if curvesRow == 0 || len(act) != 1 {
					return nil, errors.New("FNC_VALUES ALTERNATE_CURVES is only defined for a CURVE")
				}
				if e.addr != DIRECT && e.addr != undefinedAddrtype {
					return nil, fmt.Errorf("FNC_VALUES ALTERNATE_CURVES with address type %s is not supported", e.addr)
				}
				// one value per row; the other curves of the row lie in between
				first := r.pos
				vals := make([]float64, act[0])
				for i := range vals {
					r.pos = first + uint32(i)*curvesRow
					v, err := r.readVal(e.datatype)
					if err != nil {
						return nil, err
					}
					vals[i] = v
				}
				res.fncRaw = vals
				continue
			}
			if alternateAxis >= 0 {
				if err := m.readAlternate(r, rl, e, act, res); err != nil {
					return nil, err
				}
				continue
			}
			total, maxTotal := 1, 1
			if staticOffsets {
				// the cells are addressed with the actual dimensions; the
				// elements behind keep their offsets for the maximum size
				for d := range act {
					maxTotal *= sto[d]
				}
				sto = act
			}
			for _, s := range sto {
				total *= s
			}
			vals, err := r.readBlock(e.datatype, total, e.addr)
			if err != nil {
				return nil, err
			}
			if staticOffsets && (e.addr == DIRECT || e.addr == undefinedAddrtype) && maxTotal > total {
				r.pos += uint32(maxTotal-total) * DataTypeSize(e.datatype)
			}
			res.fncRaw = reorderFnc(vals, act, sto, fncIndexMode == ColumnDir)
		}
	}
	return res, nil
}

func reverse(v []float64) {
	for i, j := 0, len(v)-1; i < j; i, j = i+1, j-1 {
		v[i], v[j] = v[j], v[i]
	}
}

// reorderFnc maps the stored values (dims sto, ROW_DIR: X fastest, COLUMN_DIR: Y fastest
// then X, then Z, Z4, Z5) to the logical order (X fastest) with the actual dims act.
// When storage and logical order coincide, vals is returned unchanged.
func reorderFnc(vals []float64, act, sto []int, columnDir bool) []float64 {
	n := len(act)
	swap := columnDir && n >= 2
	same := !swap
	total := 1
	for d := 0; d < n; d++ {
		total *= act[d]
		if act[d] != sto[d] {
			same = false
		}
	}
	if same || n > 5 {
		if len(vals) > total {
			vals = vals[:total]
		}
		return vals
	}
	// memory stride of each logical dimension
	var order, stride, idx [5]int
	for d := 0; d < n; d++ {
		order[d] = d
	}
	if swap {
		order[0], order[1] = 1, 0
	}
	s := 1
	for _, d := range order[:n] {
		stride[d] = s
		s *= sto[d]
	}
	out := make([]float64, total)
	for k := 0; k < total; k++ {
		off := 0
		for d := 0; d < n; d++ {
			off += idx[d] * stride[d]
		}
		out[k] = vals[off]
		for d := 0; d < n; d++ { // next logical index, X fastest
			idx[d]++
			if idx[d] < act[d] {
				break
			}
			idx[d] = 0
		}
	}
	return out
}

// readAlternate handles FNC_VALUES with ALTERNATE_WITH_X / _WITH_Y for curves and maps.
func (m *Module) readAlternate(r *memReader, rl *RecordLayout, e rlElement, act []int, res *layoutResult) error {
	mode := rl.FncValues.IndexMode
	axisDim := 0
	if mode == AlternateWithY {
		axisDim = 1
	}
	// the standard defines ALTERNATE_WITH_X for curves and maps and
	// ALTERNATE_WITH_Y for maps only
	if axisDim >= len(act) || len(act) > 2 {
		return fmt.Errorf("FNC_VALUES %s not applicable to %d-dimensional object", mode, len(act))
	}
	var axDT DataTypeEnum
	var axFirst, axDecr bool
	if axisDim == 0 {
		axDT, axFirst, axDecr = rl.AxisPtsX.Datatype, rl.AxisPtsX.Position < rl.FncValues.Position, rl.AxisPtsX.IndexIncr == indexDecr
	} else {
		axDT, axFirst, axDecr = rl.AxisPtsY.Datatype, rl.AxisPtsY.Position < rl.FncValues.Position, rl.AxisPtsY.IndexIncr == indexDecr
	}
	nAx := act[axisDim]
	inner := 1 // values per axis point
	if len(act) == 2 {
		inner = act[1-axisDim]
	}
	axis := make([]float64, nAx)
	block := make([][]float64, nAx)
	for i := 0; i < nAx; i++ {
		readAx := func() error {
			v, err := r.readVal(axDT)
			axis[i] = v
			return err
		}
		if axFirst {
			if err := readAx(); err != nil {
				return err
			}
		}
		vals, err := r.readN(e.datatype, inner)
		if err != nil {
			return err
		}
		block[i] = vals
		if !axFirst {
			if err := readAx(); err != nil {
				return err
			}
		}
	}
	if axDecr {
		reverse(axis)
		for i, j := 0, nAx-1; i < j; i, j = i+1, j-1 {
			block[i], block[j] = block[j], block[i]
		}
	}
	res.axisRaw[axisDim] = axis
	out := make([]float64, 0, nAx*inner)
	if len(act) == 1 {
		for i := 0; i < nAx; i++ {
			out = append(out, block[i][0])
		}
	} else if axisDim == 0 { // block[x][y] → X fastest
		for y := 0; y < inner; y++ {
			for x := 0; x < nAx; x++ {
				out = append(out, block[x][y])
			}
		}
	} else { // block[y][x]
		for y := 0; y < nAx; y++ {
			out = append(out, block[y]...)
		}
	}
	res.fncRaw = out
	return nil
}

// alternateCurves returns the names of the curves that are stored with
// FNC_VALUES ALTERNATE_CURVES on the common axis axisRef.
func (m *Module) alternateCurves(axisRef string) []string {
	if m.curvesOnAxis != nil {
		return m.curvesOnAxis[axisRef]
	}
	return m.findAlternateCurves()[axisRef]
}

// findAlternateCurves collects the curves stored with FNC_VALUES
// ALTERNATE_CURVES by the AXIS_PTS object of their common axis.
func (m *Module) findAlternateCurves() map[string][]string {
	used := false
	for name := range m.RecordLayouts {
		if m.RecordLayouts[name].FncValues.IndexMode == AlternateCurves {
			used = true
			break
		}
	}
	out := map[string][]string{}
	if !used {
		return out
	}
	for name, c := range m.Characteristics {
		if c.Type != Curve || len(c.axisDescr) == 0 || c.axisDescr[0].attribute != comAxis {
			continue
		}
		if rl, ok := m.RecordLayouts[c.Deposit]; ok && rl.FncValues.IndexMode == AlternateCurves {
			ref := c.axisDescr[0].axisPtsRef.axisPoints
			out[ref] = append(out[ref], name)
		}
	}
	return out
}

// alternateCurvesRow returns the distance between two values of the curve
// name, which is stored with FNC_VALUES ALTERNATE_CURVES.
//
// The curves that share a common axis are stored like an array of
// structures: a row of memory holds, for one axis point, one value of each
// of these curves, and the rows follow each other. The row is therefore made
// of the values of all curves with this index mode on the same AXIS_PTS
// object, in the order of their addresses, each aligned like its data type
// and the row as a whole like its largest member. The addresses of the
// curves must describe exactly such a row; anything else is reported instead
// of reading values from a guessed place.
func (m *Module) alternateCurvesRow(name string, c *Characteristic, mem Memory) (uint32, error) {
	if c.Type != Curve {
		return 0, fmt.Errorf("FNC_VALUES ALTERNATE_CURVES is only defined for a CURVE, not for %s", c.Type)
	}
	if len(c.axisDescr) == 0 || c.axisDescr[0].attribute != comAxis {
		return 0, errors.New("FNC_VALUES ALTERNATE_CURVES needs a common axis (COM_AXIS)")
	}
	ref := c.axisDescr[0].axisPtsRef.axisPoints
	type column struct {
		name        string
		addr        uint32
		size, align uint32
	}
	names := m.alternateCurves(ref)
	cols := make([]column, 0, len(names))
	for _, n := range names {
		cc := m.Characteristics[n]
		li, ok := m.layout(cc.Deposit)
		if !ok {
			return 0, because(ErrNotFound, "record layout %q of %s not found", cc.Deposit, n)
		}
		addr, err := m.objectAddress(n, cc.Address, mem)
		if err != nil {
			return 0, fmt.Errorf("address of %s: %w", n, err)
		}
		size, class := dataTypeInfo(li.rl.FncValues.Datatype)
		if size == 0 {
			return 0, fmt.Errorf("unsupported datatype %q of %s", li.rl.FncValues.Datatype, n)
		}
		align := li.align[class]
		if align == 0 {
			align = 1
		}
		cols = append(cols, column{n, addr, size, align})
	}
	sort.Slice(cols, func(i, j int) bool {
		if cols[i].addr != cols[j].addr {
			return cols[i].addr < cols[j].addr
		}
		return cols[i].name < cols[j].name
	})
	if len(cols) == 0 {
		return 0, fmt.Errorf("no curve with FNC_VALUES ALTERNATE_CURVES found on axis %s", ref)
	}
	end, rowAlign := cols[0].addr, uint32(1)
	for i, col := range cols {
		if i > 0 && col.addr == cols[i-1].addr && col.size == cols[i-1].size {
			continue // the same column under a second name
		}
		if rem := end % col.align; rem != 0 {
			end += col.align - rem
		}
		if col.addr != end {
			return 0, fmt.Errorf("FNC_VALUES ALTERNATE_CURVES: the curves on axis %s do not form one row: %s is at 0x%X, the row continues at 0x%X",
				ref, col.name, col.addr, end)
		}
		end += col.size
		if col.align > rowAlign {
			rowAlign = col.align
		}
	}
	row := end - cols[0].addr
	if rem := row % rowAlign; rem != 0 {
		row += rowAlign - rem
	}
	return row, nil
}

// ---------------------------------------------------------------------------
// public API

func dimsOf(t TypeEnum) int {
	switch t {
	case Curve:
		return 1
	case Map:
		return 2
	case Cuboid:
		return 3
	case Cube4:
		return 4
	case Cube5:
		return 5
	}
	return 0
}

// ReadValues decodes a CHARACTERISTIC, AXIS_PTS or BLOB by name.
func (m *Module) ReadValues(name string, mem Memory) (CalibrationValues, error) {
	if _, ok := m.Characteristics[name]; ok {
		return m.ReadCharacteristic(name, mem)
	}
	if _, ok := m.AxisPts[name]; ok {
		return m.ReadAxisPts(name, mem)
	}
	if _, ok := m.blobs[name]; ok {
		return m.ReadBlob(name, mem)
	}
	return CalibrationValues{}, because(ErrNotFound, "no CHARACTERISTIC, AXIS_PTS or BLOB named %q", name)
}

// CalibrationObjectNames lists all CHARACTERISTIC, AXIS_PTS and BLOB identifiers (sorted).
func (m *Module) CalibrationObjectNames() []string {
	names := make([]string, 0, len(m.Characteristics)+len(m.AxisPts)+len(m.blobs))
	for n := range m.Characteristics {
		names = append(names, n)
	}
	for n := range m.AxisPts {
		names = append(names, n)
	}
	for n := range m.blobs {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ReadBlob reads the raw bytes of a BLOB.
func (m *Module) ReadBlob(name string, mem Memory) (CalibrationValues, error) {
	b, ok := m.blobs[name]
	if !ok {
		return CalibrationValues{}, notFound("BLOB", name)
	}
	addr, err := m.objectAddress(name, b.address, mem)
	if err != nil {
		return CalibrationValues{}, objectError("BLOB", name, err)
	}
	if b.addressTypeSet && b.addressType != DIRECT {
		align := m.alignments(nil)
		r := &memReader{mem: mem, align: &align, order: m.byteOrder(ByteOrder{}), pos: addr}
		if addr, err = r.readPointer(b.addressType); err != nil {
			return CalibrationValues{}, objectError("BLOB", name, err)
		}
	}
	data, err := mem.ReadBytes(addr, b.size)
	if err != nil {
		return CalibrationValues{}, objectError("BLOB", name, err)
	}
	data = append([]byte(nil), data...) // do not hand out memory of the image
	return CalibrationValues{Name: name, Kind: "BLOB", Dims: []int{int(b.size)}, Bytes: data}, nil
}

// ReadAxisPts decodes an AXIS_PTS object (common axis or rescale axis).
func (m *Module) ReadAxisPts(name string, mem Memory) (CalibrationValues, error) {
	return m.readAxisPts(name, mem, nil)
}

// readAxisPts decodes an AXIS_PTS object. With trace set, Raw holds trace
// indices (see memReader.trace) and nothing is converted.
func (m *Module) readAxisPts(name string, mem Memory, trace *[]valueLoc) (CalibrationValues, error) {
	ap, ok := m.AxisPts[name]
	if !ok {
		return CalibrationValues{}, notFound("AXIS_PTS", name)
	}
	li, ok := m.layout(ap.depositIdent)
	if !ok {
		return CalibrationValues{}, objectError("AXIS_PTS", name, because(ErrNotFound, "record layout %q not found", ap.depositIdent))
	}
	addr, err := m.objectAddress(name, ap.address, mem)
	if err != nil {
		return CalibrationValues{}, objectError("AXIS_PTS", name, err)
	}
	maxPts := [5]int{int(ap.maxAxisPoints)}
	res, err := m.walk(li, mem, addr, m.byteOrder(ap.byteOrder), [5]ByteOrderEnum{}, 0, func(int) int { return -1 }, maxPts, nil, 0, trace)
	if err != nil {
		return CalibrationValues{}, objectError("AXIS_PTS", name, err)
	}
	cv := CalibrationValues{Name: name, Kind: "AXIS_PTS", DataType: li.axisDataType(0)}
	if trace != nil {
		if res.rescale != nil {
			return cv, objectErrorf("AXIS_PTS", name, "rescale axes cannot be written")
		}
		cv.Raw = res.axisRaw[0]
		cv.Dims = []int{len(cv.Raw)}
		return cv, nil
	}
	if res.rescale != nil {
		cv.RescalePairs = res.rescale
		for _, p := range res.rescale {
			ph, _, _, err := m.ConvertToPhys(ap.conversion, p[0])
			if err != nil {
				return cv, objectError("AXIS_PTS", name, err)
			}
			cv.Raw = append(cv.Raw, p[0], p[1])
			cv.Phys = append(cv.Phys, ph, p[1])
		}
		cv.Dims = []int{len(res.rescale), 2}
		return cv, nil
	}
	cv.Raw = res.axisRaw[0]
	cv.Dims = []int{len(cv.Raw)}
	cv.decreasing = res.axisDecr[0]
	cv.Format, cv.Unit = m.displayFormat(ap.format, ap.physUnit, ap.conversion)
	cv.LowerLimit, cv.UpperLimit, cv.LimitsSet = pickLimits(ap.lowerLimit, ap.upperLimit, ap.lowerLimitSet && ap.upperLimitSet, ap.extendedLimits)
	if m.differenceDeposit(ap.deposit) {
		cv.Raw = undoDifference(cv.Raw)
	}
	if cv.Phys, cv.Text, err = m.convertAll(ap.conversion, cv.Raw); err != nil {
		return cv, objectError("AXIS_PTS", name, err)
	}
	return cv, nil
}

// undoDifference converts axis points deposited as differences (DEPOSIT DIFFERENCE) to absolute values.
func undoDifference(v []float64) []float64 {
	out := make([]float64, len(v))
	acc := 0.0
	for i, x := range v {
		if i == 0 {
			acc = x
		} else {
			acc += x
		}
		out[i] = acc
	}
	return out
}

func (m *Module) convertAll(cm string, raw []float64) ([]float64, []string, error) {
	phys := make([]float64, len(raw))
	var text []string
	for i, v := range raw {
		p, t, isText, err := m.ConvertToPhys(cm, v)
		if err != nil {
			return nil, nil, err
		}
		phys[i] = p
		if isText {
			if text == nil {
				text = make([]string, len(raw))
			}
			text[i] = t
		}
	}
	return phys, text, nil
}

// applyBitMask masks the raw values and shifts them right by the position of
// the lowest mask bit (BIT_MASK). The result keeps the data type of the
// object: a signed value stays negative only when the mask leaves its sign
// bit in place (e.g. 0xFFFF on SWORD). A masked field is not sign-extended
// by itself; the standard reserves that for BIT_OPERATION SIGN_EXTEND.
func applyBitMask(raw []float64, mask string, dt DataTypeEnum) error {
	mk, err := strconv.ParseUint(strings.TrimSpace(mask), 0, 64)
	if err != nil {
		return fmt.Errorf("invalid BIT_MASK %q", mask)
	}
	if mk == 0 {
		return nil
	}
	shift := uint(0)
	for (mk>>shift)&1 == 0 {
		shift++
	}
	bits := uint(DataTypeSize(dt)) * 8
	if bits == 0 || bits > 64 {
		bits = 64
	}
	width := ^uint64(0)
	if bits < 64 {
		width = 1<<bits - 1
	}
	signed := dt == SBYTE || dt == SWORD || dt == SLONG || dt == AInt64
	for i, v := range raw {
		u := (uint64(int64(v)) & width & mk) >> shift
		if signed && u&(1<<(bits-1)) != 0 {
			if bits < 64 {
				u |= ^uint64(0) << bits
			}
			raw[i] = float64(int64(u))
			continue
		}
		raw[i] = float64(u)
	}
	return nil
}

// ReadCharacteristic decodes a CHARACTERISTIC including its axes.
func (m *Module) ReadCharacteristic(name string, mem Memory) (CalibrationValues, error) {
	return m.readCharacteristic(name, mem, 0)
}

func (m *Module) readCharacteristic(name string, mem Memory, depth int) (CalibrationValues, error) {
	return m.readCharacteristicT(name, mem, depth, nil)
}

// readCharacteristicT decodes a CHARACTERISTIC. With trace set, Raw and the
// Raw of its STD_AXIS axes hold trace indices (see memReader.trace) and
// nothing is masked or converted.
func (m *Module) readCharacteristicT(name string, mem Memory, depth int, trace *[]valueLoc) (CalibrationValues, error) {
	c, ok := m.Characteristics[name]
	if !ok {
		return CalibrationValues{}, notFound("CHARACTERISTIC", name)
	}
	if depth > 8 {
		return CalibrationValues{}, objectErrorf("CHARACTERISTIC", name, "reference depth exceeded")
	}
	cv := CalibrationValues{Name: name, Kind: string(c.Type)}
	if len(c.virtualCharacteristic) > 0 && c.virtualCharacteristic[0].formulaSet {
		return m.evalVirtual(c, mem, depth)
	}
	li, ok := m.layout(c.Deposit)
	if !ok {
		return cv, objectError("CHARACTERISTIC", name, because(ErrNotFound, "record layout %q not found", c.Deposit))
	}
	cv.DataType = string(li.rl.FncValues.Datatype)
	addr, err := m.objectAddress(name, c.Address, mem)
	if err != nil {
		return cv, objectError("CHARACTERISTIC", name, err)
	}
	order := m.byteOrder(c.byteOrder)

	if c.Type == ASCII {
		n := int(c.number.number)
		if c.MatrixDim.DimX > 0 {
			n = int(c.MatrixDim.DimX)
			if c.MatrixDim.DimY > 0 {
				n *= int(c.MatrixDim.DimY)
			}
		}
		b, err := mem.ReadBytes(addr, uint32(n))
		if err != nil {
			return cv, objectError("CHARACTERISTIC", name, err)
		}
		b = append([]byte(nil), b...) // do not hand out memory of the image
		cv.String, cv.Bytes = decodeString(b, c.encoding, order)
		cv.Dims = []int{n}
		return cv, nil
	}

	ndims := dimsOf(c.Type)
	var valBlk []int
	switch c.Type {
	case Value:
		valBlk = []int{1}
	case ValBlk:
		md := c.MatrixDim
		for _, d := range []uint16{md.DimX, md.DimY, md.DimZ, md.Dim4, md.Dim5} {
			if d > 1 || d == 1 && len(valBlk) == 0 {
				valBlk = append(valBlk, int(d))
			}
		}
		if len(valBlk) == 0 && c.number.numberSet {
			valBlk = []int{int(c.number.number)}
		}
		if len(valBlk) == 0 {
			return cv, objectErrorf("CHARACTERISTIC", name, "VAL_BLK without MATRIX_DIM/NUMBER")
		}
	}
	if len(c.axisDescr) < ndims {
		return cv, objectErrorf("CHARACTERISTIC", name, "%d AXIS_DESCR for %s", len(c.axisDescr), c.Type)
	}

	// resolve axes whose number of points does not come from this record
	axes := make([]AxisValues, ndims)
	known := [5]int{-1, -1, -1, -1, -1}
	var comDecr [5]bool
	var maxPts [5]int
	for d := 0; d < ndims; d++ {
		ad := &c.axisDescr[d]
		maxPts[d] = int(ad.maxAxisPoints)
		axes[d].Attribute = string(ad.attribute)
		switch ad.attribute {
		case comAxis:
			ref := ad.axisPtsRef.axisPoints
			ax, err := m.ReadAxisPts(ref, mem)
			if err != nil {
				return cv, objectErrorf("CHARACTERISTIC", name, "COM_AXIS: %w", err)
			}
			axes[d] = AxisValues{Attribute: string(ad.attribute), Ref: ref, Raw: ax.Raw, Phys: ax.Phys, Text: ax.Text, DataType: ax.DataType}
			known[d] = len(ax.Raw)
			comDecr[d] = ax.decreasing
		case curveAxis:
			ref := ad.curveAxisRef.curveAxis
			cu, err := m.readCharacteristic(ref, mem, depth+1)
			if err != nil {
				return cv, objectErrorf("CHARACTERISTIC", name, "CURVE_AXIS: %w", err)
			}
			axes[d] = AxisValues{Attribute: string(ad.attribute), Ref: ref, Phys: cu.Phys, Text: cu.Text}
			known[d] = len(cu.Phys)
			// like COM_AXIS: the curve's own axis order carries over
			comDecr[d] = cu.decreasing
		case fixAxis:
			if raw := fixAxisPoints(ad); raw != nil {
				axes[d].Raw = raw
				known[d] = len(raw)
			}
		case resAxis:
			axes[d].Ref = ad.axisPtsRef.axisPoints
		}
	}

	var axisOrder [5]ByteOrderEnum
	for d := 0; d < ndims && d < len(c.axisDescr); d++ {
		if c.axisDescr[d].byteOrder.ByteOrderSet {
			axisOrder[d] = c.axisDescr[d].byteOrder.ByteOrder
		}
	}
	var curvesRow uint32
	if li.rl.FncValues.IndexMode == AlternateCurves {
		if curvesRow, err = m.alternateCurvesRow(name, &c, mem); err != nil {
			return cv, objectError("CHARACTERISTIC", name, err)
		}
	}
	res, err := m.walk(li, mem, addr, order, axisOrder, ndims, func(d int) int { return known[d] }, maxPts, valBlk, curvesRow, trace)
	if err != nil {
		return cv, objectError("CHARACTERISTIC", name, err)
	}
	if !res.fncFound {
		return cv, objectErrorf("CHARACTERISTIC", name, "record layout %s has no FNC_VALUES", li.rl.Name)
	}
	cv.Dims, cv.Raw = res.dims, res.fncRaw
	cv.decreasing = ndims == 1 && res.axisDecr[0]
	// Axis points deposited with decreasing index imply that the function
	// values are deposited in decreasing order along that axis as well.
	for d := 0; d < ndims; d++ {
		if res.axisDecr[d] || comDecr[d] {
			cv.Raw = reverseAlong(cv.Raw, cv.Dims, d)
		}
	}
	if trace != nil {
		for d := 0; d < ndims; d++ {
			if c.axisDescr[d].attribute == stdAxis {
				axes[d].Raw = res.axisRaw[d]
			}
		}
		cv.Axes = axes
		return cv, nil
	}
	cv.Format, cv.Unit = m.displayFormat(c.format, c.physUnit, c.conversion)
	cv.LowerLimit, cv.UpperLimit, cv.LimitsSet = pickLimits(c.lowerLimit, c.upperLimit, c.lowerLimitSet && c.upperLimitSet, c.extendedLimits)
	if c.bitMask.maskSet {
		if err := applyBitMask(cv.Raw, c.bitMask.mask, li.rl.FncValues.Datatype); err != nil {
			return cv, objectError("CHARACTERISTIC", name, err)
		}
	}
	if cv.Phys, cv.Text, err = m.convertAll(c.conversion, cv.Raw); err != nil {
		return cv, objectError("CHARACTERISTIC", name, err)
	}

	for d := 0; d < ndims; d++ {
		ad := &c.axisDescr[d]
		ax := &axes[d]
		switch ad.attribute {
		case stdAxis:
			ax.Raw = res.axisRaw[d]
			ax.DataType = li.axisDataType(d)
			if m.differenceDeposit(ad.deposit) {
				ax.Raw = undoDifference(ax.Raw)
			}
		case fixAxis:
			if ax.Raw == nil {
				n := res.dims[d]
				off := 0.0
				if res.offset[d] != nil {
					off = *res.offset[d]
				}
				switch {
				case res.dist[d] != nil:
					ax.Raw = linspace(off, *res.dist[d], n)
				case res.shift[d] != nil:
					ax.Raw = linspace(off, math.Pow(2, *res.shift[d]), n)
				default:
					return cv, objectErrorf("CHARACTERISTIC", name, "FIX_AXIS %s without parameters", axisSuffix[d])
				}
			}
		case resAxis:
			ap, err := m.ReadAxisPts(ax.Ref, mem)
			if err != nil {
				return cv, objectErrorf("CHARACTERISTIC", name, "RES_AXIS: %w", err)
			}
			ax.Raw = rescaleAxis(ap.RescalePairs, res.dims[d])
		case comAxis, curveAxis:
			continue
		}
		if ax.Phys, ax.Text, err = m.convertAll(ad.conversion, ax.Raw); err != nil {
			return cv, objectErrorf("CHARACTERISTIC", name, "axis %s: %w", axisSuffix[d], err)
		}
	}
	for d := 0; d < ndims; d++ {
		ad := &c.axisDescr[d]
		axes[d].Format, axes[d].Unit = m.displayFormat(ad.format, ad.physUnit, ad.conversion)
	}
	cv.Axes = axes
	return cv, nil
}

// reverseAlong reverses a flattened (X fastest) array along dimension d.
func reverseAlong(v []float64, dims []int, d int) []float64 {
	out := make([]float64, len(v))
	stride := 1
	for i := 0; i < d; i++ {
		stride *= dims[i]
	}
	n := dims[d]
	for k := range v {
		i := (k / stride) % n
		j := k + (n-1-2*i)*stride
		out[j] = v[k]
	}
	return out
}

// displayFormat returns display format and unit of an object: FORMAT and
// PHYS_UNIT at the object win over the COMPU_METHOD, whose unit is its unit
// string or, if that is empty, the display string of its REF_UNIT.
func (m *Module) displayFormat(f format, pu physUnit, conversion string) (string, string) {
	cm, ok := m.CompuMethods[conversion]
	fs := ""
	unit := ""
	if ok {
		fs, unit = cm.Format, strings.Trim(cm.Unit, "\"")
		if unit == "" && cm.RefUnit.unitSet {
			if u, ok := m.Units[cm.RefUnit.unit]; ok {
				unit = strings.Trim(u.display, "\"")
			}
		}
	}
	if f.formatStringSet {
		fs = f.formatString
	}
	if pu.unitSet {
		unit = strings.Trim(pu.unit, "\"")
	}
	return strings.Trim(fs, "\""), unit
}

// differenceDeposit reports DEPOSIT DIFFERENCE of an axis; without DEPOSIT
// at the object the default of MOD_COMMON applies.
func (m *Module) differenceDeposit(d deposit) bool {
	if d.modeSet {
		return d.mode == Difference
	}
	return m.ModCommon.deposit.modeSet && m.ModCommon.deposit.mode == Difference
}

func pickLimits(lo, hi float64, set bool, ext extendedLimits) (float64, float64, bool) {
	if ext.lowerLimitSet && ext.upperLimitSet {
		return ext.lowerLimit, ext.upperLimit, true
	}
	return lo, hi, set
}

func linspace(off, step float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = off + float64(i)*step
	}
	return out
}

func fixAxisPoints(ad *axisDescr) []float64 {
	switch {
	case ad.fixAxisParDist.distanceSet:
		return linspace(float64(ad.fixAxisParDist.offset), float64(ad.fixAxisParDist.distance), int(ad.fixAxisParDist.numberapo))
	case ad.fixAxisPar.shiftSet:
		return linspace(float64(ad.fixAxisPar.offset), math.Pow(2, float64(ad.fixAxisPar.shift)), int(ad.fixAxisPar.numberapo))
	case len(ad.fixAxisParList) > 0 && ad.fixAxisParList[0].axisPtsValueSet:
		return append([]float64(nil), ad.fixAxisParList[0].axisPtsValue...)
	}
	return nil
}

// rescaleAxis computes n axis points from rescale pairs (axis_i, virtual_i)
// following the algorithm in the AXIS_RESCALE_X description.
func rescaleAxis(pairs [][2]float64, n int) []float64 {
	if len(pairs) == 0 || n <= 0 {
		return nil
	}
	if n == 1 {
		return []float64{pairs[0][0]}
	}
	first, last := pairs[0][1], pairs[len(pairs)-1][1]
	D := (last - first + 1) / float64(n-1)
	out := make([]float64, n)
	for k := 0; k < n; k++ {
		v := first + float64(k)*D
		switch {
		case k == 0:
			out[k] = pairs[0][0]
		case k == n-1:
			out[k] = pairs[len(pairs)-1][0]
		default:
			for i := 0; i < len(pairs)-1; i++ {
				a0, v0 := pairs[i][0], pairs[i][1]
				a1, v1 := pairs[i+1][0], pairs[i+1][1]
				if v >= v0 && (v < v1 || i == len(pairs)-2) {
					out[k] = a0 + (v-v0)*(a1-a0)/(v1-v0)
					break
				}
			}
		}
	}
	return out
}

func (m *Module) evalVirtual(c Characteristic, mem Memory, depth int) (CalibrationValues, error) {
	vc := c.virtualCharacteristic[0]
	env := &FormulaEnv{Vars: map[string][]float64{}}
	n := 1
	var dims []int
	var axes []AxisValues
	for i, ref := range vc.characteristic {
		in, err := m.readCharacteristic(ref, mem, depth+1)
		if err != nil {
			return CalibrationValues{}, objectErrorf("CHARACTERISTIC", c.Name, "VIRTUAL_CHARACTERISTIC: %w", err)
		}
		env.Vars["X"+strconv.Itoa(i+1)] = in.Phys
		if len(in.Phys) > n {
			n, dims, axes = len(in.Phys), in.Dims, in.Axes
		}
	}
	if dims == nil {
		dims = []int{1}
	}
	cv := CalibrationValues{Name: c.Name, Kind: string(c.Type), Dims: dims, Axes: axes, Phys: make([]float64, n)}
	f, err := m.formula(vc.formula)
	if err != nil {
		return cv, objectErrorf("CHARACTERISTIC", c.Name, "VIRTUAL_CHARACTERISTIC: %w", err)
	}
	for k := 0; k < n; k++ {
		env.Index = k
		v, err := f.Eval(env)
		if err != nil {
			return cv, objectErrorf("CHARACTERISTIC", c.Name, "VIRTUAL_CHARACTERISTIC: %w", err)
		}
		cv.Phys[k] = v
	}
	return cv, nil
}

// prepareFormulas compiles the formulas of all VIRTUAL_CHARACTERISTICs once.
func (m *Module) prepareFormulas() {
	m.formulas = make(map[string]*compiledOrErr)
	for name := range m.Characteristics {
		c := m.Characteristics[name]
		if len(c.virtualCharacteristic) > 0 && c.virtualCharacteristic[0].formulaSet {
			f := c.virtualCharacteristic[0].formula
			if _, ok := m.formulas[f]; !ok {
				cf, err := CompileFormula(f, m.ModPar.SystemConstants)
				m.formulas[f] = &compiledOrErr{cf, err}
			}
		}
	}
}

type compiledOrErr struct {
	f   *CompiledFormula
	err error
}

// formula returns the compiled formula (prepared or compiled now).
func (m *Module) formula(src string) (*CompiledFormula, error) {
	if c, ok := m.formulas[src]; ok {
		return c.f, c.err
	}
	return CompileFormula(src, m.ModPar.SystemConstants)
}

// decodeString decodes a CHARACTERISTIC of type ASCII. ENCODING selects
// UTF8, UTF16 or UTF32 (code units in ECU byte order); without ENCODING the
// object is an array of 8 bit characters, interpreted as ISO-8859-1 like an
// A2L file without byte order mark. The string ends at the first NUL
// character. bytes is the raw content up to that terminator.
func decodeString(b []byte, enc encodingEnum, order ByteOrderEnum) (string, []byte) {
	// The spec leaves the byte order of UTF-16/UTF-32 strings open. The ASAM
	// CDF 2.1 reference data stores them big-endian on a MSB_LAST ECU, which
	// is also the Unicode default without byte order mark. A BOM overrides it.
	switch enc {
	case UTF16:
		order = MsbFirst
		if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
			order, b = MsbLast, b[2:]
		} else if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
			b = b[2:]
		}
	case UTF32:
		order = MsbFirst
		if len(b) >= 4 && b[0] == 0xFF && b[1] == 0xFE && b[2] == 0 && b[3] == 0 {
			order, b = MsbLast, b[4:]
		} else if len(b) >= 4 && b[0] == 0 && b[1] == 0 && b[2] == 0xFE && b[3] == 0xFF {
			b = b[4:]
		}
	}
	unit := 1
	switch enc {
	case UTF16:
		unit = 2
	case UTF32:
		unit = 4
	}
	n := len(b) / unit * unit
	end := n
	for i := 0; i < n; i += unit {
		if loadUint(b[i:i+unit], order) == 0 {
			end = i
			break
		}
	}
	raw := b[:end]
	switch enc {
	case UTF8:
		return strings.ToValidUTF8(string(raw), "\uFFFD"), raw
	case UTF16:
		u := make([]uint16, 0, end/2)
		for i := 0; i < end; i += 2 {
			u = append(u, uint16(loadUint(raw[i:i+2], order)))
		}
		return string(utf16.Decode(u)), raw
	case UTF32:
		r := make([]rune, 0, end/4)
		for i := 0; i < end; i += 4 {
			c := rune(loadUint(raw[i:i+4], order))
			if !utf8.ValidRune(c) {
				c = utf8.RuneError
			}
			r = append(r, c)
		}
		return string(r), raw
	}
	return latin1ToUTF8(raw), raw
}

// latin1ToUTF8 converts ISO-8859-1 bytes to a UTF-8 string.
func latin1ToUTF8(b []byte) string {
	ascii := true
	for _, c := range b {
		if c >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return string(b)
	}
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r)
}

// calibrationOffset is ECU_CALIBRATION_OFFSET (MOD_PAR), the offset "that
// has to be added to each address of a characteristic". It is added to the
// address of every calibration object and to the near pointers inside
// records (AXIS_PTS_X, FNC_VALUES, ... with PBYTE/PWORD/PLONG/PLONGLONG
// addressing).
func (m *Module) calibrationOffset() uint32 {
	o := m.ModPar.ecuCalibrationOffset
	if !o.offsetSet {
		return 0
	}
	v, err := strconv.ParseInt(strings.TrimSpace(o.offset), 0, 64)
	if err != nil {
		return 0
	}
	return uint32(v)
}
