package a2l

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// WritableMemory is a memory image whose bytes can be changed.
type WritableMemory interface {
	Memory
	// WriteBytes overwrites existing bytes; it must not grow the image.
	WriteBytes(addr uint32, b []byte) error
}

// WriteOptions control the checks made before values are written.
type WriteOptions struct {
	// IgnoreLimits writes values outside the limits of the object
	// (EXTENDED_LIMITS when present, the mandatory limits otherwise).
	IgnoreLimits bool
	// IgnoreReadOnly writes objects marked READ_ONLY.
	IgnoreReadOnly bool
	// IgnoreMonotony writes axis points that do not have the monotony the
	// axis declares with MONOTONY (STRICT_INCREASE, MON_DECREASE, ...), and,
	// for an axis without the keyword, points that are neither rising nor
	// falling throughout. Without the keyword repeated points are accepted;
	// an axis declared NOT_MON takes any points.
	IgnoreMonotony bool
}

// ---------------------------------------------------------------------------
// encoding of single values

// storeUint is the inverse of loadUint.
func storeUint(v uint64, n int, order ByteOrderEnum) []byte {
	b := make([]byte, n)
	switch order {
	case MsbFirst, LittleEndian:
		for i := n - 1; i >= 0; i-- {
			b[i] = byte(v)
			v >>= 8
		}
	case MsbFirstMswLast:
		if n == 1 {
			b[0] = byte(v)
			break
		}
		for w := 0; w < n/2; w++ {
			b[2*w+1] = byte(v)
			b[2*w] = byte(v >> 8)
			v >>= 16
		}
	case MsbLastMswFirst:
		if n == 1 {
			b[0] = byte(v)
			break
		}
		for w := n/2 - 1; w >= 0; w-- {
			b[2*w] = byte(v)
			b[2*w+1] = byte(v >> 8)
			v >>= 16
		}
	default:
		for i := 0; i < n; i++ {
			b[i] = byte(v)
			v >>= 8
		}
	}
	return b
}

func intRange(dt DataTypeEnum) (lo, hi float64, ok bool) {
	switch dt {
	case UBYTE:
		return 0, math.MaxUint8, true
	case SBYTE:
		return math.MinInt8, math.MaxInt8, true
	case UWORD:
		return 0, math.MaxUint16, true
	case SWORD:
		return math.MinInt16, math.MaxInt16, true
	case ULONG:
		return 0, math.MaxUint32, true
	case SLONG:
		return math.MinInt32, math.MaxInt32, true
	case AUint64:
		return 0, math.MaxUint64, true
	case AInt64:
		return math.MinInt64, math.MaxInt64, true
	}
	return 0, 0, false
}

// valueBits rounds v to the data type and returns its bit pattern.
func valueBits(v float64, dt DataTypeEnum) (uint64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("value %v cannot be stored", v)
	}
	if lo, hi, ok := intRange(dt); ok {
		r := math.Round(v)
		if r < lo || r > hi {
			return 0, fmt.Errorf("value %v does not fit %s", v, dt)
		}
		size, _ := dataTypeInfo(dt)
		if dt == AUint64 {
			if r >= math.MaxUint64 {
				return math.MaxUint64, nil
			}
			return uint64(r), nil
		}
		if r >= math.MaxInt64 {
			return math.MaxInt64, nil
		}
		u := uint64(int64(r))
		if size < 8 {
			u &= 1<<(8*size) - 1
		}
		return u, nil
	}
	switch dt {
	case Float16Ieee:
		return uint64(float64ToFloat16(v)), nil
	case Float32Ieee:
		f := float32(v)
		if math.IsInf(float64(f), 0) {
			return 0, fmt.Errorf("value %v does not fit %s", v, dt)
		}
		return uint64(math.Float32bits(f)), nil
	case Float64Ieee:
		return math.Float64bits(v), nil
	}
	return 0, fmt.Errorf("unsupported datatype %q", dt)
}

// float64ToFloat16 rounds to the nearest IEEE 754 half precision value.
func float64ToFloat16(f float64) uint16 {
	var sign uint16
	if math.Signbit(f) {
		sign, f = 0x8000, -f
	}
	if f == 0 {
		return sign
	}
	if math.IsInf(f, 0) {
		return sign | 0x7c00
	}
	frac, exp := math.Frexp(f) // f = frac * 2^exp, frac in [0.5, 1)
	e := exp - 1               // f = (2*frac) * 2^e
	if e < -14 {               // subnormal: units of 2^-24
		m := math.RoundToEven(math.Ldexp(f, 24))
		return sign | uint16(m) // m == 1024 becomes the smallest normal number
	}
	m := math.RoundToEven((2*frac - 1) * 1024)
	if m == 1024 {
		m, e = 0, e+1
	}
	if e > 15 {
		return sign | 0x7c00
	}
	return sign | uint16(e+15)<<10 | uint16(m)
}

// encodeValue converts a value into the bytes of its data type.
func encodeValue(v float64, dt DataTypeEnum, order ByteOrderEnum) ([]byte, error) {
	u, err := valueBits(v, dt)
	if err != nil {
		return nil, err
	}
	size, _ := dataTypeInfo(dt)
	return storeUint(u, int(size), order), nil
}

// ---------------------------------------------------------------------------
// physical → ECU internal

// ConvertToRaw converts a physical value into the ECU internal value of the
// named COMPU_METHOD. The result is not yet rounded to a data type.
// RAT_FUNC is evaluated directly (the standard defines it in this direction),
// FORM needs a FORMULA_INV, TAB_INTP/TAB_NOINTP are looked up in reverse.
// For TAB_VERB the value is taken as the internal value; texts are
// translated by TextToRaw.
func (m *Module) ConvertToRaw(compuMethod string, phys float64) (float64, error) {
	f, err := m.rawFunc(compuMethod)
	if err != nil {
		return 0, err
	}
	return f(phys)
}

func (m *Module) rawFunc(compuMethod string) (func(float64) (float64, error), error) {
	ident := func(p float64) (float64, error) { return p, nil }
	if compuMethod == "" || compuMethod == noCompuMethod {
		return ident, nil
	}
	cv, ok := m.converter(compuMethod)
	if !ok {
		return nil, fmt.Errorf("compu method %q not found", compuMethod)
	}
	if cv.err != nil {
		return nil, cv.err
	}
	cm := cv.cm
	switch cm.ConversionType {
	case Identical, TabVerb:
		return ident, nil
	case Linear:
		a, b := cm.CoeffsLinear.A, cm.CoeffsLinear.B
		if a == 0 {
			return nil, fmt.Errorf("compu method %q: LINEAR with factor 0 cannot be inverted", cm.Name)
		}
		return func(p float64) (float64, error) { return (p - b) / a, nil }, nil
	case RatFunc:
		c := cm.Coeffs
		return func(p float64) (float64, error) {
			den := c.D*p*p + c.E*p + c.F
			if den == 0 {
				return 0, fmt.Errorf("compu method %q: RAT_FUNC undefined for %v", cm.Name, p)
			}
			return (c.A*p*p + c.B*p + c.C) / den, nil
		}, nil
	case Form:
		if len(cm.Formula) == 0 || !cm.Formula[0].formulaInv.gxSet {
			return nil, fmt.Errorf("compu method %q: FORMULA_INV missing, values cannot be written", cm.Name)
		}
		inv, err := CompileFormula(unquote(cm.Formula[0].formulaInv.gx), m.ModPar.SystemConstants)
		if err != nil {
			return nil, fmt.Errorf("compu method %q: FORMULA_INV: %w", cm.Name, err)
		}
		return inv.EvalX, nil
	case TabIntp, TabNointp:
		ct, interp := cv.tab, cm.ConversionType == TabIntp
		return func(p float64) (float64, error) { return invertCompuTab(ct, interp, p) }, nil
	}
	return nil, fmt.Errorf("compu method %q: unsupported conversion type %q", cm.Name, cm.ConversionType)
}

// invertCompuTab finds the internal value of a physical table value: an
// exact entry, or for TAB_INTP the first segment that contains it.
func invertCompuTab(ct *CompuTab, interpolate bool, phys float64) (float64, error) {
	n := len(ct.InVal)
	if n == 0 || len(ct.OutVal) < n {
		return 0, fmt.Errorf("compu tab %q is empty", ct.Name)
	}
	for i := 0; i < n; i++ {
		if ct.OutVal[i] == phys {
			return ct.InVal[i], nil
		}
	}
	if interpolate {
		for i := 0; i < n-1; i++ {
			y0, y1 := ct.OutVal[i], ct.OutVal[i+1]
			if y0 != y1 && (phys-y0)*(phys-y1) < 0 {
				return ct.InVal[i] + (phys-y0)*(ct.InVal[i+1]-ct.InVal[i])/(y1-y0), nil
			}
		}
	}
	return 0, fmt.Errorf("compu tab %q has no entry for %v", ct.Name, phys)
}

// TextToRaw returns the internal value of a text of a verbal conversion
// (TAB_VERB table or STATUS_STRING_REF).
func (m *Module) TextToRaw(compuMethod, text string) (float64, error) {
	cv, ok := m.converter(compuMethod)
	if !ok {
		return 0, fmt.Errorf("compu method %q not found", compuMethod)
	}
	want := strings.TrimSpace(text)
	fromVTab := func(vt *CompuVTab) (float64, bool) {
		if vt == nil {
			return 0, false
		}
		for i, o := range vt.OutVal {
			if i < len(vt.InVal) && strings.TrimSpace(unquote(o)) == want {
				return vt.InVal[i], true
			}
		}
		return 0, false
	}
	fromRange := func(vr *CompuVTabRange) (float64, bool) {
		if vr == nil {
			return 0, false
		}
		for i, o := range vr.OutVal {
			if i < len(vr.InValMin) && strings.TrimSpace(unquote(o)) == want {
				return vr.InValMin[i], true
			}
		}
		return 0, false
	}
	for _, f := range []func() (float64, bool){
		func() (float64, bool) { return fromVTab(cv.vtab) },
		func() (float64, bool) { return fromRange(cv.vrange) },
		func() (float64, bool) { return fromVTab(cv.statusTab) },
		func() (float64, bool) { return fromRange(cv.statusRange) },
	} {
		if v, ok := f(); ok {
			return v, nil
		}
	}
	return 0, fmt.Errorf("compu method %q has no text %q", compuMethod, text)
}

// ---------------------------------------------------------------------------
// writing objects

type pendingWrite struct {
	addr uint32
	b    []byte
}

type fieldMask struct {
	mask  uint64
	shift uint
}

func parseFieldMask(bm bitMask) (*fieldMask, error) {
	if !bm.maskSet {
		return nil, nil
	}
	mk, err := strconv.ParseUint(strings.TrimSpace(bm.mask), 0, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid BIT_MASK %q", bm.mask)
	}
	if mk == 0 {
		return nil, nil
	}
	f := &fieldMask{mask: mk}
	for (mk>>f.shift)&1 == 0 {
		f.shift++
	}
	return f, nil
}

// encodeAt builds the writes for raw values at their traced locations.
// idx holds, per value, the index into locs (as float64, see memReader.trace).
func encodeAt(mem Memory, locs []valueLoc, idx, raw []float64, fm *fieldMask) ([]pendingWrite, error) {
	out := make([]pendingWrite, 0, len(raw))
	for k, v := range raw {
		i := int(idx[k])
		if i < 0 || i >= len(locs) {
			return nil, fmt.Errorf("element %d: no memory location", k)
		}
		loc := locs[i]
		size, _ := dataTypeInfo(loc.dt)
		if fm == nil {
			b, err := encodeValue(v, loc.dt, loc.order)
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", k, err)
			}
			out = append(out, pendingWrite{loc.addr, b})
			continue
		}
		// BIT_MASK: only the masked bits of the stored word change
		if _, _, isInt := intRange(loc.dt); !isInt {
			return nil, fmt.Errorf("element %d: BIT_MASK on %s", k, loc.dt)
		}
		if v != math.Round(v) {
			v = math.Round(v)
		}
		width := ^uint64(0)
		if size < 8 {
			width = 1<<(8*size) - 1
		}
		bits := uint64(int64(v)) & width
		if v < 0 && !(loc.dt == SBYTE || loc.dt == SWORD || loc.dt == SLONG || loc.dt == AInt64) {
			return nil, fmt.Errorf("element %d: negative value %v for %s", k, v, loc.dt)
		}
		if ((bits<<fm.shift)&fm.mask&width)>>fm.shift != bits {
			return nil, fmt.Errorf("element %d: value %v does not fit BIT_MASK 0x%X", k, v, fm.mask)
		}
		old, err := mem.ReadBytes(loc.addr, size)
		if err != nil {
			return nil, err
		}
		u := loadUint(old, loc.order)
		u = u&^(fm.mask&width) | (bits<<fm.shift)&fm.mask&width
		out = append(out, pendingWrite{loc.addr, storeUint(u, int(size), loc.order)})
	}
	return out, nil
}

func checkLimits(what string, phys []float64, lo, hi float64, set bool, opt WriteOptions) error {
	if !set || opt.IgnoreLimits {
		return nil
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	tol := 1e-9 * math.Max(1, math.Max(math.Abs(lo), math.Abs(hi)))
	for k, p := range phys {
		if p < lo-tol || p > hi+tol {
			return fmt.Errorf("%s: element %d: %v is outside the limits [%v, %v]", what, k, p, lo, hi)
		}
	}
	return nil
}

// checkMonotony rejects axis points that do not have the monotony their
// axis asks for with MONOTONY. pts are the internal values of the points in
// the order of their index.
//
// The standard gives the seven kinds, says that they refer to the internal
// values and not to the physical ones, and leaves the check to the tool
// where the keyword is missing. Then, as for MONOTONOUS, the points must not
// change their direction, and equal neighbours are accepted. NOT_MON asks
// for no monotony at all.
//
// What the standard does not say in so many words is whether the monotony
// an axis declares is that of its points or that of the function values
// along it. It is taken as that of the axis points:
// OVERWRITE may only change it where the type describes an axis, and the
// demo file that comes with the standard declares two axes STRICT_INCREASE
// and STRICT_DECREASE whose points rise and fall, in the order of their
// index although they are stored with INDEX_DECR, while the function values
// of these curves do neither.
func checkMonotony(what string, pts []float64, want Monotony, opt WriteOptions) error {
	if opt.IgnoreMonotony {
		return nil
	}
	kind := monotonous
	if want.monotonySet {
		kind = want.monotony
	}
	var rising, falling, strict bool
	var rule string
	switch kind {
	case monIncrease:
		rising, rule = true, "increasing"
	case strictIncrease:
		rising, strict, rule = true, true, "strictly increasing"
	case monDecrease:
		falling, rule = true, "decreasing"
	case strictDecrease:
		falling, strict, rule = true, true, "strictly decreasing"
	case strictMon:
		strict, rule = true, "strictly monotonic"
	case monotonous:
		rule = "monotonic"
	default: // NOT_MON, or a value that is none
		return nil
	}
	if want.monotonySet {
		rule += " (MONOTONY " + string(kind) + ")"
	}
	dir := 0.0 // the direction of the points so far
	for i := 1; i < len(pts); i++ {
		d := pts[i] - pts[i-1]
		if d == 0 && !strict {
			continue
		}
		if d == 0 || rising && d < 0 || falling && d > 0 || dir != 0 && (d > 0) != (dir > 0) {
			return fmt.Errorf("%s: axis points are not %s at point %d (%v after %v)", what, rule, i, pts[i], pts[i-1])
		}
		dir = d
	}
	return nil
}

func apply(mem WritableMemory, w []pendingWrite) error {
	for _, x := range w {
		if err := mem.WriteBytes(x.addr, x.b); err != nil {
			return err
		}
	}
	return nil
}

// toRawAll converts physical values and, for limit checks, returns the
// physical values belonging to raw input.
func (m *Module) toRawAll(conversion string, vals []float64, isPhys bool) (raw, phys []float64, err error) {
	if !isPhys {
		phys = make([]float64, len(vals))
		for i, v := range vals {
			p, _, _, err := m.ConvertToPhys(conversion, v)
			if err != nil {
				return nil, nil, err
			}
			phys[i] = p
		}
		return vals, phys, nil
	}
	f, err := m.rawFunc(conversion)
	if err != nil {
		return nil, nil, err
	}
	raw = make([]float64, len(vals))
	for i, p := range vals {
		if raw[i], err = f(p); err != nil {
			return nil, nil, fmt.Errorf("element %d: %w", i, err)
		}
	}
	return raw, vals, nil
}

// WritePhys writes all values of a calibration object as physical values:
// the function values of a CHARACTERISTIC (VALUE, VAL_BLK, CURVE, MAP, ...)
// or the points of an AXIS_PTS object, in the order of CalibrationValues.Phys.
// The number of values must match the object as it is stored; the number of
// axis points cannot be changed. Nothing is written when a value fails.
func (m *Module) WritePhys(name string, mem WritableMemory, phys []float64, opt WriteOptions) error {
	return m.writeValues(name, mem, phys, true, opt)
}

// WriteRaw is WritePhys for ECU internal values.
func (m *Module) WriteRaw(name string, mem WritableMemory, raw []float64, opt WriteOptions) error {
	return m.writeValues(name, mem, raw, false, opt)
}

// WriteText writes the values of an object with a verbal conversion
// (TAB_VERB) by their texts.
func (m *Module) WriteText(name string, mem WritableMemory, texts []string, opt WriteOptions) error {
	c, ok := m.Characteristics[name]
	if !ok {
		return fmt.Errorf("CHARACTERISTIC %q not found", name)
	}
	raw := make([]float64, len(texts))
	for i, t := range texts {
		v, err := m.TextToRaw(c.conversion, t)
		if err != nil {
			return fmt.Errorf("CHARACTERISTIC %s: element %d: %w", name, i, err)
		}
		raw[i] = v
	}
	return m.writeValues(name, mem, raw, false, opt)
}

func (m *Module) writeValues(name string, mem WritableMemory, vals []float64, isPhys bool, opt WriteOptions) error {
	if _, ok := m.AxisPts[name]; ok {
		return m.writeAxisPts(name, mem, vals, isPhys, opt)
	}
	c, ok := m.Characteristics[name]
	if !ok {
		return fmt.Errorf("no CHARACTERISTIC or AXIS_PTS named %q", name)
	}
	obj := "CHARACTERISTIC " + name
	switch {
	case len(c.virtualCharacteristic) > 0 && c.virtualCharacteristic[0].formulaSet:
		return fmt.Errorf("%s: a VIRTUAL_CHARACTERISTIC is not stored in memory", obj)
	case c.Type == ASCII:
		return fmt.Errorf("%s: ASCII objects are written with WriteString", obj)
	case c.readOnly.valueSet && c.readOnly.value && !opt.IgnoreReadOnly:
		return fmt.Errorf("%s: object is READ_ONLY", obj)
	}
	var locs []valueLoc
	t, err := m.readCharacteristicT(name, mem, 0, &locs)
	if err != nil {
		return err
	}
	if len(vals) != len(t.Raw) {
		return fmt.Errorf("%s: %d values given, object has %d", obj, len(vals), len(t.Raw))
	}
	raw, phys, err := m.toRawAll(c.conversion, vals, isPhys)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	lo, hi, set := pickLimits(c.lowerLimit, c.upperLimit, c.lowerLimitSet && c.upperLimitSet, c.extendedLimits)
	if err := checkLimits(obj, phys, lo, hi, set, opt); err != nil {
		return err
	}
	fm, err := parseFieldMask(c.bitMask)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	w, err := encodeAt(mem, locs, t.Raw, raw, fm)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	return apply(mem, w)
}

// toDifference is the inverse of undoDifference (DEPOSIT DIFFERENCE).
func toDifference(abs []float64) []float64 {
	out := make([]float64, len(abs))
	for i, v := range abs {
		if i == 0 {
			out[i] = v
		} else {
			out[i] = v - abs[i-1]
		}
	}
	return out
}

func (m *Module) writeAxisPts(name string, mem WritableMemory, vals []float64, isPhys bool, opt WriteOptions) error {
	ap := m.AxisPts[name]
	obj := "AXIS_PTS " + name
	if ap.readOnly.valueSet && ap.readOnly.value && !opt.IgnoreReadOnly {
		return fmt.Errorf("%s: object is READ_ONLY", obj)
	}
	var locs []valueLoc
	t, err := m.readAxisPts(name, mem, &locs)
	if err != nil {
		return err
	}
	if len(vals) != len(t.Raw) {
		return fmt.Errorf("%s: %d values given, axis has %d points", obj, len(vals), len(t.Raw))
	}
	raw, phys, err := m.toRawAll(ap.conversion, vals, isPhys)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	lo, hi, set := pickLimits(ap.lowerLimit, ap.upperLimit, ap.lowerLimitSet && ap.upperLimitSet, ap.extendedLimits)
	if err := checkLimits(obj, phys, lo, hi, set, opt); err != nil {
		return err
	}
	if err := checkMonotony(obj, raw, ap.monotony, opt); err != nil {
		return err
	}
	if m.differenceDeposit(ap.deposit) {
		raw = toDifference(roundAll(raw))
	}
	w, err := encodeAt(mem, locs, t.Raw, raw, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	return apply(mem, w)
}

func roundAll(v []float64) []float64 {
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = math.Round(x)
	}
	return out
}

// WriteAxisPhys writes the points of a STD_AXIS of a CHARACTERISTIC as
// physical values; axis is 0 for X, 1 for Y, ... Common axes are written
// through their AXIS_PTS object with WritePhys, fixed axes are not stored.
func (m *Module) WriteAxisPhys(name string, axis int, mem WritableMemory, phys []float64, opt WriteOptions) error {
	return m.writeAxis(name, axis, mem, phys, true, opt)
}

// WriteAxisRaw is WriteAxisPhys for ECU internal values.
func (m *Module) WriteAxisRaw(name string, axis int, mem WritableMemory, raw []float64, opt WriteOptions) error {
	return m.writeAxis(name, axis, mem, raw, false, opt)
}

func (m *Module) writeAxis(name string, axis int, mem WritableMemory, vals []float64, isPhys bool, opt WriteOptions) error {
	c, ok := m.Characteristics[name]
	if !ok {
		return fmt.Errorf("CHARACTERISTIC %q not found", name)
	}
	if axis < 0 || axis >= dimsOf(c.Type) || axis >= len(c.axisDescr) {
		return fmt.Errorf("CHARACTERISTIC %s: no axis %d", name, axis)
	}
	obj := fmt.Sprintf("CHARACTERISTIC %s axis %s", name, axisSuffix[axis])
	ad := &c.axisDescr[axis]
	if ad.attribute != stdAxis {
		return fmt.Errorf("%s: only STD_AXIS points are stored in the object (this is %s)", obj, ad.attribute)
	}
	if c.readOnly.valueSet && c.readOnly.value && !opt.IgnoreReadOnly {
		return fmt.Errorf("%s: object is READ_ONLY", obj)
	}
	var locs []valueLoc
	t, err := m.readCharacteristicT(name, mem, 0, &locs)
	if err != nil {
		return err
	}
	idx := t.Axes[axis].Raw
	if len(vals) != len(idx) {
		return fmt.Errorf("%s: %d values given, axis has %d points", obj, len(vals), len(idx))
	}
	raw, phys, err := m.toRawAll(ad.conversion, vals, isPhys)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	if err := checkLimits(obj, phys, ad.lowerLimit, ad.upperLimit, ad.lowerLimitSet && ad.upperLimitSet, opt); err != nil {
		return err
	}
	if err := checkMonotony(obj, raw, ad.monotony, opt); err != nil {
		return err
	}
	if m.differenceDeposit(ad.deposit) {
		raw = toDifference(roundAll(raw))
	}
	w, err := encodeAt(mem, locs, idx, raw, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	return apply(mem, w)
}

// WriteString writes an ASCII CHARACTERISTIC. The text is encoded as the
// object declares (ENCODING; 8 bit characters without it), must fit the
// size of the object and is padded with zero bytes. Writing the text the
// object already holds changes nothing.
func (m *Module) WriteString(name string, mem WritableMemory, text string, opt WriteOptions) error {
	c, ok := m.Characteristics[name]
	if !ok {
		return fmt.Errorf("CHARACTERISTIC %q not found", name)
	}
	obj := "CHARACTERISTIC " + name
	if c.Type != ASCII {
		return fmt.Errorf("%s: not an ASCII object", obj)
	}
	if c.readOnly.valueSet && c.readOnly.value && !opt.IgnoreReadOnly {
		return fmt.Errorf("%s: object is READ_ONLY", obj)
	}
	cur, err := m.readCharacteristic(name, mem, 0)
	if err != nil {
		return err
	}
	if cur.String == text {
		return nil // nothing to change; bytes behind the terminator stay as they are
	}
	n := cur.Dims[0]
	addr, err := m.objectAddress(name, c.Address, mem)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	old, err := mem.ReadBytes(addr, uint32(n))
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	b, err := encodeString(text, c.encoding, old)
	if err != nil {
		return fmt.Errorf("%s: %w", obj, err)
	}
	if len(b) > n {
		return fmt.Errorf("%s: text needs %d bytes, object has %d", obj, len(b), n)
	}
	out := make([]byte, n)
	copy(out, b)
	return mem.WriteBytes(addr, out)
}

// encodeString is the inverse of decodeString. A byte order mark at the
// start of the existing data is kept and decides the byte order.
func encodeString(s string, enc encodingEnum, old []byte) ([]byte, error) {
	switch enc {
	case UTF8:
		return []byte(s), nil
	case UTF16:
		var out []byte
		order := MsbFirst
		if len(old) >= 2 && old[0] == 0xFF && old[1] == 0xFE {
			order, out = MsbLast, []byte{0xFF, 0xFE}
		} else if len(old) >= 2 && old[0] == 0xFE && old[1] == 0xFF {
			out = []byte{0xFE, 0xFF}
		}
		for _, u := range utf16.Encode([]rune(s)) {
			out = append(out, storeUint(uint64(u), 2, order)...)
		}
		return out, nil
	case UTF32:
		var out []byte
		order := MsbFirst
		if len(old) >= 4 && old[0] == 0xFF && old[1] == 0xFE && old[2] == 0 && old[3] == 0 {
			order, out = MsbLast, []byte{0xFF, 0xFE, 0, 0}
		} else if len(old) >= 4 && old[0] == 0 && old[1] == 0 && old[2] == 0xFE && old[3] == 0xFF {
			out = []byte{0, 0, 0xFE, 0xFF}
		}
		for _, r := range s {
			out = append(out, storeUint(uint64(r), 4, order)...)
		}
		return out, nil
	}
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if r > 0xFF {
			return nil, fmt.Errorf("character %q is not an 8 bit character; the object has no ENCODING", r)
		}
		out = append(out, byte(r))
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// dependent characteristics

// Dependents returns the DEPENDENT_CHARACTERISTICs that use the named
// object as input (sorted).
func (m *Module) Dependents(name string) []string {
	var out []string
	for n, c := range m.Characteristics {
		for _, dc := range c.dependentCharacteristic {
			for _, in := range dc.characteristic {
				if in == name {
					out = append(out, n)
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// CalcDependent evaluates the formula of a DEPENDENT_CHARACTERISTIC with the
// current values of its inputs and returns the physical result, one value
// per element of the object.
func (m *Module) CalcDependent(name string, mem Memory) ([]float64, error) {
	c, ok := m.Characteristics[name]
	if !ok || len(c.dependentCharacteristic) == 0 {
		return nil, fmt.Errorf("%q is not a DEPENDENT_CHARACTERISTIC", name)
	}
	dc := c.dependentCharacteristic[0]
	cur, err := m.readCharacteristic(name, mem, 0)
	if err != nil {
		return nil, err
	}
	env := &FormulaEnv{Vars: map[string][]float64{}}
	for i, ref := range dc.characteristic {
		in, err := m.readCharacteristic(ref, mem, 1)
		if err != nil {
			return nil, fmt.Errorf("DEPENDENT_CHARACTERISTIC %s: %w", name, err)
		}
		env.Vars["X"+strconv.Itoa(i+1)] = in.Phys
	}
	f, err := m.formula(dc.formula)
	if err != nil {
		return nil, fmt.Errorf("DEPENDENT_CHARACTERISTIC %s: %w", name, err)
	}
	out := make([]float64, len(cur.Phys))
	for k := range out {
		env.Index = k
		if out[k], err = f.Eval(env); err != nil {
			return nil, fmt.Errorf("DEPENDENT_CHARACTERISTIC %s: %w", name, err)
		}
	}
	return out, nil
}

// UpdateDependents recalculates the DEPENDENT_CHARACTERISTICs that depend on
// the changed objects, directly or through other dependent objects, and
// writes them. It returns the names of the objects it has written, in the
// order of their last calculation. Dependents of unchanged objects are left
// alone, even if their stored value does not match their formula.
func (m *Module) UpdateDependents(mem WritableMemory, changed []string, opt WriteOptions) ([]string, error) {
	// input → dependents
	users := map[string][]string{}
	total := 0
	for n, c := range m.Characteristics {
		for _, dc := range c.dependentCharacteristic {
			total++
			for _, in := range dc.characteristic {
				users[in] = append(users[in], n)
			}
		}
	}
	for _, u := range users {
		sort.Strings(u)
	}
	queue := append([]string(nil), changed...)
	var written []string
	budget := 8*total + 8 // a dependency cycle would never settle
	for len(queue) > 0 {
		src := queue[0]
		queue = queue[1:]
		for _, dep := range users[src] {
			if budget--; budget < 0 {
				return written, fmt.Errorf("DEPENDENT_CHARACTERISTIC %s: dependency cycle", dep)
			}
			phys, err := m.CalcDependent(dep, mem)
			if err != nil {
				return written, err
			}
			if err := m.WritePhys(dep, mem, phys, opt); err != nil {
				return written, err
			}
			for i, w := range written {
				if w == dep {
					written = append(written[:i], written[i+1:]...)
					break
				}
			}
			written = append(written, dep)
			queue = append(queue, dep)
		}
	}
	return written, nil
}
