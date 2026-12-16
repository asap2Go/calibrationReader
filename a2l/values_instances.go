package a2l

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Instances (ASAM MCD-2 MC: INSTANCE, TYPEDEF_AXIS, TYPEDEF_BLOB,
// TYPEDEF_CHARACTERISTIC, TYPEDEF_MEASUREMENT, TYPEDEF_STRUCTURE,
// STRUCTURE_COMPONENT, OVERWRITE) are expanded after parsing into the
// objects they define. The objects get their full identifiers built by the
// rules of the standard (components separated by '.', array indices in
// decimal in '[' ']', starting at 0) and are added to the module maps, so
// ReadValues, CalibrationObjectNames and references (e.g. COM_AXIS to an
// instance axis) work for them like for ordinary objects.
//
// Addresses: the instance address plus component offsets plus index times
// element size. An element's size is the TYPEDEF_STRUCTURE size, the BLOB
// size, the MEASUREMENT data type size times its MATRIX_DIM, or for
// characteristics and axes the size of the record at the maximum number of
// axis points. ADDRESS_TYPE (at INSTANCE, STRUCTURE_COMPONENT or a TYPEDEF)
// makes the address a pointer that is read from the memory image when the
// values are read; an element whose type is a pointer occupies the pointer
// size in arrays. MATRIX_DIM of INSTANCE and component is applied before the
// type's own MATRIX_DIM (which stays part of the object, e.g. a VAL_BLK);
// LAYOUT COLUMN_DIR makes the first index the fastest.

// addrOp is one step of an address computation: first dereference (if
// deref is an indirect address type), then add.
type addrOp struct {
	deref AddrTypeEnum
	add   uint32
}

type addrPath []addrOp

func (p addrPath) with(op addrOp) addrPath {
	q := make(addrPath, len(p), len(p)+1)
	copy(q, p)
	return append(q, op)
}

func isIndirect(at AddrTypeEnum) bool {
	return at == PBYTE || at == PWORD || at == PLONG || at == PLONGLONG
}

// static returns the address when no pointer has to be read.
func (p addrPath) static() (uint32, bool) {
	var a uint32
	for _, op := range p {
		if isIndirect(op.deref) {
			return 0, false
		}
		a += op.add
	}
	return a, true
}

func (m *Module) resolvePath(p addrPath, mem Memory) (uint32, error) {
	var a uint32
	align := m.alignments(nil)
	for _, op := range p {
		if isIndirect(op.deref) {
			r := &memReader{mem: mem, align: &align, order: m.byteOrder(ByteOrder{}), pos: a}
			v, err := r.readPointer(op.deref)
			if err != nil {
				return 0, fmt.Errorf("pointer at 0x%X: %w", a, err)
			}
			a = v
		}
		a += op.add
	}
	return a, nil
}

// objectAddress returns the address of a calibration object including
// ECU_CALIBRATION_OFFSET; objects of instances with pointers in their path
// are resolved through mem.
func (m *Module) objectAddress(name, addr string, mem Memory) (uint32, error) {
	var a uint32
	var err error
	if p, ok := m.instancePaths[name]; ok {
		a, err = m.resolvePath(p, mem)
	} else {
		a, err = parseAddress(addr)
	}
	return a + m.calibrationOffset(), err
}

// InstanceOf returns the INSTANCE an object was created from.
func (m *Module) InstanceOf(name string) (string, bool) {
	in, ok := m.instanceObjects[name]
	return in, ok
}

// InstanceErrors returns the problems found while expanding the instances
// (missing type definitions, name collisions, ...).
func (m *Module) InstanceErrors() []error {
	return m.instanceErrors
}

func matrixDims(md MatrixDim) []int {
	var d []int
	for _, x := range []struct {
		v   uint16
		set bool
	}{{md.DimX, md.DimXSet}, {md.DimY, md.DimYSet}, {md.DimZ, md.DimZSet}, {md.Dim4, md.Dim4Set}, {md.Dim5, md.Dim5Set}} {
		if x.set && x.v > 0 {
			d = append(d, int(x.v))
		}
	}
	return d
}

type expander struct {
	m        *Module
	inst     *instance
	instName string
}

func (m *Module) expandInstances() {
	m.instancePaths = map[string]addrPath{}
	m.instanceObjects = map[string]string{}
	m.instanceErrors = nil
	names := make([]string, 0, len(m.instances))
	for n := range m.instances {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		in := m.instances[name]
		addr, err := parseAddress(in.address)
		if err != nil {
			m.instanceErrors = append(m.instanceErrors, objectError("INSTANCE", name, err))
			continue
		}
		path := addrPath{{add: addr}}
		if isIndirect(in.addressType) {
			path = path.with(addrOp{deref: in.addressType})
		}
		x := &expander{m: m, inst: &in, instName: name}
		x.node(name, "", in.typeDefName, path, matrixDims(in.matrixDim), in.layout, 0)
	}
}

func (x *expander) fail(format string, a ...interface{}) {
	x.failWith(fmt.Errorf(format, a...))
}

// failWith notes an error of the instance being expanded.
func (x *expander) failWith(err error) {
	x.m.instanceErrors = append(x.m.instanceErrors, objectError("INSTANCE", x.instName, err))
}

type typedefRef struct {
	char      *typeDefCharacteristic
	axis      *typeDefAxis
	blob      *typeDefBlob
	meas      *typeDefMeasurement
	structure *typeDefStructure
}

func (m *Module) typedef(name string) (typedefRef, bool) {
	if t, ok := m.typeDefCharacteristics[name]; ok {
		return typedefRef{char: &t}, true
	}
	if t, ok := m.typeDefAxis[name]; ok {
		return typedefRef{axis: &t}, true
	}
	if t, ok := m.typeDefBlobs[name]; ok {
		return typedefRef{blob: &t}, true
	}
	if t, ok := m.typeDefMeasurements[name]; ok {
		return typedefRef{meas: &t}, true
	}
	if t, ok := m.typeDefStructures[name]; ok {
		return typedefRef{structure: &t}, true
	}
	return typedefRef{}, false
}

func pointerSize(at AddrTypeEnum) uint32 {
	switch at {
	case PBYTE:
		return 1
	case PWORD:
		return 2
	case PLONG:
		return 4
	case PLONGLONG:
		return 8
	}
	return 0
}

// stride is the memory size of one element of the type in an array.
func (m *Module) stride(td typedefRef) (uint32, error) {
	switch {
	case td.structure != nil:
		if isIndirect(td.structure.addressType) {
			return pointerSize(td.structure.addressType), nil
		}
		return td.structure.size, nil
	case td.blob != nil:
		if isIndirect(td.blob.addressType) {
			return pointerSize(td.blob.addressType), nil
		}
		return td.blob.size, nil
	case td.meas != nil:
		if isIndirect(td.meas.addressType) {
			return pointerSize(td.meas.addressType), nil
		}
		size, _ := dataTypeInfo(td.meas.datatype)
		for _, d := range matrixDims(td.meas.matrixDim) {
			size *= uint32(d)
		}
		return size, nil
	case td.char != nil:
		c := m.characteristicFromTypedef("", td.char)
		return m.characteristicSize(&c)
	case td.axis != nil:
		li, ok := m.layout(td.axis.recordLayout)
		if !ok {
			return 0, because(ErrNotFound, "record layout %q not found", td.axis.recordLayout)
		}
		return recordSize(li, 0, [5]int{int(td.axis.maxAxisPoints)}, nil), nil
	}
	return 0, fmt.Errorf("unknown type")
}

// parent is the name of the enclosing structure instance ("" at the top);
// it replaces THIS in axis references of components.
func (x *expander) node(name, parent, typeName string, path addrPath, dims []int, lay layout, depth int) {
	if depth > 32 {
		x.fail("%s: type definitions nested too deeply (circular?)", name)
		return
	}
	td, ok := x.m.typedef(typeName)
	if !ok {
		x.failWith(because(ErrNotFound, "%s: type definition %q not found", name, typeName))
		return
	}
	if len(dims) > 0 {
		stride, err := x.m.stride(td)
		if err != nil {
			x.fail("%s: element size of %q: %v", name, typeName, err)
			return
		}
		n := 1
		for _, d := range dims {
			n *= d
		}
		idx := make([]int, len(dims))
		columnDir := lay.indexModeSet && lay.indexMode == ColumnDir
		for k := 0; k < n; k++ {
			lin := 0
			if columnDir {
				for i := len(dims) - 1; i >= 0; i-- {
					lin = lin*dims[i] + idx[i]
				}
			} else {
				for i := range dims {
					lin = lin*dims[i] + idx[i]
				}
			}
			var sb strings.Builder
			sb.WriteString(name)
			for _, i := range idx {
				sb.WriteString("[" + strconv.Itoa(i) + "]")
			}
			x.node(sb.String(), parent, typeName, path.with(addrOp{add: uint32(lin) * stride}), nil, layout{}, depth+1)
			for i := len(idx) - 1; i >= 0; i-- {
				if idx[i]++; idx[i] < dims[i] {
					break
				}
				idx[i] = 0
			}
		}
		return
	}
	switch {
	case td.structure != nil:
		p := path
		if isIndirect(td.structure.addressType) {
			p = p.with(addrOp{deref: td.structure.addressType})
		}
		for i := range td.structure.structureComponent {
			sc := &td.structure.structureComponent[i]
			off, err := parseAddress(sc.addressOffset)
			if err != nil {
				x.fail("%s.%s: address offset: %v", name, sc.name, err)
				continue
			}
			cp := p.with(addrOp{add: off})
			if isIndirect(sc.addressType) {
				cp = cp.with(addrOp{deref: sc.addressType})
			}
			x.node(name+"."+sc.name, name, sc.typeDefName, cp, matrixDims(sc.matrixDim), sc.layout, depth+1)
		}
	case td.char != nil:
		c := x.m.characteristicFromTypedef(name, td.char)
		for d := range c.axisDescr {
			ad := &c.axisDescr[d]
			ad.axisPtsRef.axisPoints = resolveThis(ad.axisPtsRef.axisPoints, parent)
			ad.curveAxisRef.curveAxis = resolveThis(ad.curveAxisRef.curveAxis, parent)
		}
		x.instanceProperties(&c.LongIdentifier, &c.displayIdentifier, &c.ecuAddressExtension, &c.symbolLink, &c.modelLink, &c.calibrationAccess, &c.maxRefresh, name)
		x.overwriteCharacteristic(name, &c)
		x.place(name, path, func(addr string) {
			c.Address = addr
			if a, err := parseAddress(addr); err == nil {
				c.AddressUint32 = a
			}
			x.m.Characteristics[name] = c
		}, x.m.Characteristics)
	case td.axis != nil:
		ap := axisPtsFromTypedef(name, td.axis)
		x.instanceProperties(&ap.longIdentifier, &ap.displayIdentifier, &ap.ecuAddressExtension, &ap.symbolLink, &ap.modelLink, &ap.calibrationAccess, &ap.maxRefresh, name)
		x.overwriteAxisPts(name, &ap)
		x.place(name, path, func(addr string) {
			ap.address = addr
			x.m.AxisPts[name] = ap
		}, x.m.AxisPts)
	case td.blob != nil:
		p := path
		if isIndirect(td.blob.addressType) {
			p = p.with(addrOp{deref: td.blob.addressType})
		}
		b := blob{name: name, nameSet: true, longIdentifier: td.blob.longIdentifier, longIdentifierSet: true,
			size: td.blob.size, sizeSet: true, addressType: DIRECT}
		x.instanceProperties(&b.longIdentifier, &b.displayIdentifier, &b.ecuAddressExtension, &b.symbolLink, &b.modelLink, &b.calibrationAccess, &b.maxRefresh, name)
		x.place(name, p, func(addr string) {
			b.address, b.addressSet = addr, true
			x.m.blobs[name] = b
		}, x.m.blobs)
	case td.meas != nil:
		p := path
		if isIndirect(td.meas.addressType) {
			p = p.with(addrOp{deref: td.meas.addressType})
		}
		ms := measurementFromTypedef(name, td.meas)
		x.instanceProperties(&ms.longIdentifier, &ms.displayIdentifier, &ms.ecuAddressExtension, &ms.symbolLink, &ms.modelLink, nil, &ms.maxRefresh, name)
		x.overwriteMeasurement(name, &ms)
		x.place(name, p, func(addr string) {
			ms.ecuAddress = ecuAddress{address: addr, addressSet: true}
			x.m.Measurements[name] = ms
		}, x.m.Measurements)
	}
}

// place stores an expanded object under name unless the name is taken.
func place[T any](x *expander, name string, path addrPath, store func(addr string), existing map[string]T) {
	if _, taken := existing[name]; taken {
		x.fail("%s: name already used by another object", name)
		return
	}
	x.m.instanceObjects[name] = x.instName
	if a, ok := path.static(); ok {
		store("0x" + strconv.FormatUint(uint64(a), 16))
		return
	}
	x.m.instancePaths[name] = path
	store("0x0")
}

func (x *expander) place(name string, path addrPath, store func(addr string), existing interface{}) {
	switch e := existing.(type) {
	case map[string]Characteristic:
		place(x, name, path, store, e)
	case map[string]axisPts:
		place(x, name, path, store, e)
	case map[string]blob:
		place(x, name, path, store, e)
	case map[string]measurement:
		place(x, name, path, store, e)
	}
}

// instanceProperties applies the properties given at the INSTANCE to the
// object it defines directly (not to structure components).
func (x *expander) instanceProperties(longID *string, di *DisplayIdentifier, ext *ecuAddressExtension, sl *symbolLink,
	ml *modelLink, ca *calibrationAccessEnum, mr *MaxRefresh, name string) {
	in := x.inst
	if name != x.instName && !strings.HasPrefix(name, x.instName+"[") {
		return
	}
	if s := strings.Trim(in.LongIdentifier, "\""); s != "" {
		*longID = in.LongIdentifier
	}
	if in.displayIdentifier.displayNameSet {
		*di = in.displayIdentifier
	}
	if in.ecuAddressExtension.extensionSet {
		*ext = in.ecuAddressExtension
	}
	if in.symbolLink.symbolNameSet {
		*sl = in.symbolLink
	}
	if in.modelLink.modelNameSet {
		*ml = in.modelLink
	}
	if ca != nil && in.calibrationAccess != "" {
		*ca = in.calibrationAccess
	}
	if in.maxRefresh.rateSet {
		*mr = in.maxRefresh
	}
}

// overwrites returns the OVERWRITE blocks of the instance for the object
// with the given full name: THIS for the instance itself, the component path
// ("MyMap", "Sub.MyMap") for structure components and THIS[i]... for array
// elements.
func (x *expander) overwrites(name string) []*overwrite {
	rel := strings.TrimPrefix(name, x.instName)
	switch {
	case rel == "":
		rel = "THIS"
	case strings.HasPrefix(rel, "."):
		rel = rel[1:]
	default:
		rel = "THIS" + rel
	}
	var out []*overwrite
	for i := range x.inst.overwrite {
		ow := &x.inst.overwrite[i]
		n := ow.name
		if n == rel || "THIS."+rel == n || strings.TrimPrefix(n, "THIS.") == rel {
			out = append(out, ow)
		}
	}
	return out
}

func (x *expander) overwriteCharacteristic(name string, c *Characteristic) {
	for _, ow := range x.overwrites(name) {
		if ow.axisNumer == 0 {
			if ow.conversion != "" {
				c.conversion, c.conversionSet = ow.conversion, true
			}
			if ow.limits.lowerLimitSet {
				c.lowerLimit, c.upperLimit = ow.limits.lowerLimit, ow.limits.upperLimit
			}
			if ow.extendedLimits.lowerLimitSet {
				c.extendedLimits = ow.extendedLimits
			}
			if ow.format.formatStringSet {
				c.format = ow.format
			}
			if ow.physUnit.unitSet {
				c.physUnit = ow.physUnit
			}
			continue
		}
		i := int(ow.axisNumer) - 1
		if i >= len(c.axisDescr) {
			x.fail("%s: OVERWRITE for axis %d, the type has %d", name, ow.axisNumer, len(c.axisDescr))
			continue
		}
		ad := &c.axisDescr[i]
		if ow.conversion != "" {
			ad.conversion, ad.conversionSet = ow.conversion, true
		}
		if ow.inputQuantity != "" {
			ad.inputQuantity, ad.inputQuantitySet = ow.inputQuantity, true
		}
		if ow.limits.lowerLimitSet {
			ad.lowerLimit, ad.upperLimit = ow.limits.lowerLimit, ow.limits.upperLimit
		}
		if ow.extendedLimits.lowerLimitSet {
			ad.extendedLimits = ow.extendedLimits
		}
		if ow.format.formatStringSet {
			ad.format = ow.format
		}
		if ow.monotony.monotonySet {
			ad.monotony = ow.monotony
		}
		if ow.physUnit.unitSet {
			ad.physUnit = ow.physUnit
		}
	}
}

func (x *expander) overwriteAxisPts(name string, ap *axisPts) {
	for _, ow := range x.overwrites(name) {
		if ow.axisNumer != 0 {
			x.fail("%s: OVERWRITE with axis number %d for an axis", name, ow.axisNumer)
			continue
		}
		if ow.conversion != "" {
			ap.conversion, ap.conversionSet = ow.conversion, true
		}
		if ow.inputQuantity != "" {
			ap.inputQuantity, ap.inputQuantitySet = ow.inputQuantity, true
		}
		if ow.limits.lowerLimitSet {
			ap.lowerLimit, ap.upperLimit = ow.limits.lowerLimit, ow.limits.upperLimit
		}
		if ow.extendedLimits.lowerLimitSet {
			ap.extendedLimits = ow.extendedLimits
		}
		if ow.format.formatStringSet {
			ap.format = ow.format
		}
		if ow.monotony.monotonySet {
			ap.monotony = ow.monotony
		}
		if ow.physUnit.unitSet {
			ap.physUnit = ow.physUnit
		}
	}
}

func (x *expander) overwriteMeasurement(name string, ms *measurement) {
	for _, ow := range x.overwrites(name) {
		if ow.conversion != "" {
			ms.conversion, ms.conversionSet = ow.conversion, true
		}
		if ow.limits.lowerLimitSet {
			ms.lowerLimit, ms.upperLimit = ow.limits.lowerLimit, ow.limits.upperLimit
		}
		if ow.format.formatStringSet {
			ms.format = ow.format
		}
		if ow.physUnit.unitSet {
			ms.physUnit = ow.physUnit
		}
	}
}

func (m *Module) characteristicFromTypedef(name string, t *typeDefCharacteristic) Characteristic {
	return Characteristic{
		Name: name, nameSet: true,
		LongIdentifier: t.LongIdentifier, longIdentifierSet: true,
		Type: t.Type, TypeSet: true,
		addressSet: true,
		Deposit:    t.recordLayout, DepositSet: true,
		maxDiff: t.maxDiff, maxDiffSet: true,
		conversion: t.conversion, conversionSet: true,
		lowerLimit: t.lowerLimit, lowerLimitSet: true,
		upperLimit: t.upperLimit, upperLimitSet: true,
		axisDescr:      append([]axisDescr(nil), t.axisDescr...),
		bitMask:        t.bitMask,
		byteOrder:      t.byteOrder,
		discrete:       t.discrete,
		encoding:       t.encoding,
		extendedLimits: t.extendedLimits,
		format:         t.format,
		MatrixDim:      t.matrixDim,
		number:         t.number,
		physUnit:       t.physUnit,
		stepSize:       t.stepSize,
	}
}

func axisPtsFromTypedef(name string, t *typeDefAxis) axisPts {
	return axisPts{
		name: name, nameSet: true,
		longIdentifier: t.LongIdentifier, longIdentifierSet: true,
		addressSet:    true,
		inputQuantity: t.inputQuantity, inputQuantitySet: true,
		depositIdent: t.recordLayout, depositIdentSet: true,
		maxDiff: t.maxDiff, maxDiffSet: true,
		conversion: t.conversion, conversionSet: true,
		maxAxisPoints: t.maxAxisPoints, maxAxisPointsSet: true,
		lowerLimit: t.lowerLimit, lowerLimitSet: true,
		upperLimit: t.upperLimit, upperLimitSet: true,
		byteOrder:      t.byteOrder,
		deposit:        t.deposit,
		extendedLimits: t.extendedLimits,
		format:         t.format,
		monotony:       t.monotony,
		physUnit:       t.physUnit,
		stepSize:       t.stepSize,
	}
}

func measurementFromTypedef(name string, t *typeDefMeasurement) measurement {
	return measurement{
		name: name, nameSet: true,
		longIdentifier: t.longIdentifier, longIdentifierSet: true,
		datatype: t.datatype, datatypeSet: true,
		conversion: t.conversion, conversionSet: true,
		resolution: t.resolution, resolutionSet: true,
		accuracy: t.accuracy, accuracySet: true,
		lowerLimit: t.lowerLimit, lowerLimitSet: true,
		upperLimit: t.upperLimit, upperLimitSet: true,
		bitMask:      t.bitMask,
		bitOperation: t.bitOperation,
		byteOrder:    t.byteOrder,
		discrete:     t.discrete,
		errorMask:    t.errorMask,
		format:       t.format,
		layout:       t.layout,
		matrixDim:    t.matrixDim,
		physUnit:     t.physUnit,
	}
}

// characteristicSize is the size of a characteristic's record with the
// maximum number of axis points.
func (m *Module) characteristicSize(c *Characteristic) (uint32, error) {
	li, ok := m.layout(c.Deposit)
	if !ok {
		return 0, because(ErrNotFound, "record layout %q not found", c.Deposit)
	}
	if c.Type == ASCII {
		n := int(c.number.number)
		if d := matrixDims(c.MatrixDim); len(d) > 0 {
			n = 1
			for _, x := range d {
				n *= x
			}
		}
		return uint32(n), nil
	}
	ndims := dimsOf(c.Type)
	var maxPts [5]int
	for d := 0; d < ndims && d < len(c.axisDescr); d++ {
		maxPts[d] = int(c.axisDescr[d].maxAxisPoints)
	}
	var valBlk []int
	switch c.Type {
	case Value:
		valBlk = []int{1}
	case ValBlk:
		valBlk = matrixDims(c.MatrixDim)
		if len(valBlk) == 0 && c.number.numberSet {
			valBlk = []int{int(c.number.number)}
		}
	}
	return recordSize(li, ndims, maxPts, valBlk), nil
}

// recordSize is the room one record with the given (maximum) dimensions
// takes in an array of such records: the distance from one record to the
// next.
//
// The values are placed as the reader places them, each one on the alignment
// border of its data type, which leaves gaps between values and, where the
// border is larger than the value, between the values of one block. The end
// is moved up to the largest border in use, as a compiler does for the
// elements of an array: only then does the next record start on a border
// where its values get the same gaps, and no value of one record lies in the
// room of the next. The array itself is taken to start on that border.
func recordSize(li *layoutInfo, ndims int, maxPts [5]int, valBlk []int) uint32 {
	var pos uint32
	border := uint32(1)
	values := func(dt DataTypeEnum, n int) {
		size, class := dataTypeInfo(dt)
		if n <= 0 || size == 0 {
			return
		}
		step := size
		if a := li.align[class]; a > 1 {
			if a > border {
				border = a
			}
			if pos%a != 0 {
				pos += a - pos%a
			}
			if step%a != 0 {
				step += a - step%a // every value on its border, not only the first
			}
		}
		pos += uint32(n-1)*step + size
	}
	block := func(dt DataTypeEnum, n int, at AddrTypeEnum) {
		switch at {
		case PBYTE:
			values(UBYTE, 1)
		case PWORD:
			values(UWORD, 1)
		case PLONG:
			values(ULONG, 1)
		case PLONGLONG:
			values(AUint64, 1)
		default:
			values(dt, n)
		}
	}
	pts := func(d int) int {
		if n, ok := li.rl.fixNoAxisPts(d); ok {
			return n
		}
		return maxPts[d]
	}
	// the axis whose points lie between the function values, see readAlternate
	alternate := -1
	if valBlk == nil && ndims <= 2 {
		switch li.rl.FncValues.IndexMode {
		case AlternateWithX:
			alternate = 0
		case AlternateWithY:
			alternate = 1
		}
		if alternate >= ndims {
			alternate = -1
		}
	}
	for _, e := range li.el {
		switch e.kind {
		case rlAxisPts:
			if e.dim != alternate {
				block(e.datatype, pts(e.dim), e.addr)
			}
		case rlAxisRescale:
			block(e.datatype, 2*e.maxPairs, e.addr)
		case rlReserved:
			pos += e.size
		case rlFncValues:
			if alternate >= 0 {
				axisType, axisPosition, inner := li.rl.AxisPtsX.Datatype, li.rl.AxisPtsX.Position, 1
				if alternate == 1 {
					axisType, axisPosition = li.rl.AxisPtsY.Datatype, li.rl.AxisPtsY.Position
				}
				if ndims == 2 {
					inner = pts(1 - alternate)
				}
				axisFirst := axisPosition < li.rl.FncValues.Position
				for i := pts(alternate); i > 0; i-- {
					if axisFirst {
						values(axisType, 1)
					}
					values(e.datatype, inner)
					if !axisFirst {
						values(axisType, 1)
					}
				}
				continue
			}
			n := 1
			if valBlk != nil {
				for _, d := range valBlk {
					n *= d
				}
			} else {
				for d := 0; d < ndims; d++ {
					n *= pts(d)
				}
			}
			block(e.datatype, n, e.addr)
		default:
			values(e.datatype, 1)
		}
	}
	if pos%border != 0 {
		pos += border - pos%border
	}
	return pos
}
