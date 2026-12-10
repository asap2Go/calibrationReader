package a2l

import (
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// This file gives a uniform view of everything a MODULE contains: a list of
// all objects, and each object as a tree of named properties in which the
// names of other objects are marked as references. It is made for programs
// that show or search a description file as a whole; decoding values does
// not use it.
//
// The properties are read from the keyword structs by reflection, so a new
// field of a struct appears here without further code. Only two things are
// kept in tables: which field of Module holds which kind of object
// (elementMaps) and which fields name another object (referenceTargets).

// Kinds of elements that are not a map of Module.
const (
	kindModPar         = "MOD_PAR"
	kindModCommon      = "MOD_COMMON"
	kindVariantCoding  = "VARIANT_CODING"
	kindFrame          = "FRAME"
	kindMemorySegment  = "MEMORY_SEGMENT"
	kindSystemConstant = "SYSTEM_CONSTANT"
	kindIfData         = "IF_DATA"
)

// elementMaps lists the fields of Module that hold objects by name.
var elementMaps = []struct{ kind, field string }{
	{"AXIS_PTS", "AxisPts"},
	{"BLOB", "blobs"},
	{"CHARACTERISTIC", "Characteristics"},
	{"COMPU_METHOD", "CompuMethods"},
	{"COMPU_TAB", "CompuTabs"},
	{"COMPU_VTAB", "CompuVTabs"},
	{"COMPU_VTAB_RANGE", "CompuVTabRanges"},
	{"FUNCTION", "Functions"},
	{"GROUP", "Groups"},
	{"INSTANCE", "instances"},
	{"MEASUREMENT", "Measurements"},
	{"RECORD_LAYOUT", "RecordLayouts"},
	{"TRANSFORMER", "transformers"},
	{"TYPEDEF_AXIS", "typeDefAxis"},
	{"TYPEDEF_BLOB", "typeDefBlobs"},
	{"TYPEDEF_CHARACTERISTIC", "typeDefCharacteristics"},
	{"TYPEDEF_MEASUREMENT", "typeDefMeasurements"},
	{"TYPEDEF_STRUCTURE", "typeDefStructures"},
	{"UNIT", "Units"},
	{"USER_RIGHTS", "userRights"},
}

var (
	calibrationKinds = []string{"CHARACTERISTIC", "AXIS_PTS", "BLOB", "INSTANCE"}
	measurementKinds = []string{"MEASUREMENT", "INSTANCE"}
	objectKinds      = []string{"CHARACTERISTIC", "AXIS_PTS", "BLOB", "MEASUREMENT", "INSTANCE"}
	typedefKinds     = []string{"TYPEDEF_STRUCTURE", "TYPEDEF_CHARACTERISTIC", "TYPEDEF_AXIS", "TYPEDEF_MEASUREMENT", "TYPEDEF_BLOB"}
	tableKinds       = []string{"COMPU_TAB", "COMPU_VTAB", "COMPU_VTAB_RANGE"}
)

// referenceTargets names, for the fields that hold the name of another
// object, the kinds of object the name may belong to. The key is the struct
// type and its field.
var referenceTargets = map[string][]string{
	"Characteristic.Deposit":                 {"RECORD_LAYOUT"},
	"Characteristic.conversion":              {"COMPU_METHOD"},
	"axisPts.inputQuantity":                  measurementKinds,
	"axisPts.depositIdent":                   {"RECORD_LAYOUT"},
	"axisPts.conversion":                     {"COMPU_METHOD"},
	"axisDescr.inputQuantity":                measurementKinds,
	"axisDescr.conversion":                   {"COMPU_METHOD"},
	"axisPtsRef.axisPoints":                  {"AXIS_PTS", "INSTANCE"},
	"curveAxisRef.curveAxis":                 {"CHARACTERISTIC", "INSTANCE"},
	"comparisonQuantity.name":                measurementKinds,
	"DependentCharacteristic.characteristic": calibrationKinds,
	"VirtualCharacteristic.characteristic":   calibrationKinds,
	"FunctionList.name":                      {"FUNCTION"},
	"MapList.name":                           {"CHARACTERISTIC", "INSTANCE"},
	"refMemorySegment.name":                  {kindMemorySegment},
	"memorySegment.name":                     {kindMemorySegment},
	"measurement.conversion":                 {"COMPU_METHOD"},
	"virtual.measuringChannel":               measurementKinds,
	"CompuTabRef.ConversionTable":            tableKinds,
	"StatusStringRef.ConversionTable":        {"COMPU_VTAB", "COMPU_VTAB_RANGE"},
	"refUnit.unit":                           {"UNIT"},
	"defCharacteristic.identifier":           calibrationKinds,
	"refCharacteristic.identifier":           calibrationKinds,
	"inMeasurement.identifier":               measurementKinds,
	"outMeasurement.identifier":              measurementKinds,
	"locMeasurement.identifier":              measurementKinds,
	"refMeasurement.identifier":              measurementKinds,
	"frameMeasurement.identifier":            measurementKinds,
	"subFunction.identifier":                 {"FUNCTION"},
	"subGroup.identifier":                    {"GROUP"},
	"refGroup.identifier":                    {"GROUP"},
	"arPrototypeOf.name":                     {"FUNCTION"},
	"instance.typeDefName":                   typedefKinds,
	"structureComponent.typeDefName":         typedefKinds,
	"typeDefAxis.inputQuantity":              measurementKinds,
	"typeDefAxis.recordLayout":               {"RECORD_LAYOUT"},
	"typeDefAxis.conversion":                 {"COMPU_METHOD"},
	"typeDefCharacteristic.recordLayout":     {"RECORD_LAYOUT"},
	"typeDefCharacteristic.conversion":       {"COMPU_METHOD"},
	"typeDefMeasurement.conversion":          {"COMPU_METHOD"},
	"overwrite.conversion":                   {"COMPU_METHOD"},
	"overwrite.inputQuantity":                measurementKinds,
	"transformer.inverseTransformer":         {"TRANSFORMER"},
	"transformerInObject.identifier":         objectKinds,
	"transformerOutObject.identifier":        objectKinds,
	"varCharacteristic.name":                 calibrationKinds,
	"varMeasurement.name":                    measurementKinds,
	"varSelectionCharacteristic.name":        calibrationKinds,
}

// hiddenFields are not properties of their own: values kept twice, and
// tables that are shown in another form.
var hiddenFields = map[string]bool{
	"Characteristic.AddressUint32":      true,
	"RecordLayout.Reserved":             true, // the last entry of ReservedList
	"modPar.SystemConstants":            true, // elements of their own
	"CompuTab.InVal":                    true, // shown as pairs, see tableValues
	"CompuTab.OutVal":                   true,
	"CompuTab.NumberValuePairs":         true,
	"CompuVTab.InVal":                   true,
	"CompuVTab.OutVal":                  true,
	"CompuVTab.NumberValuePairs":        true,
	"CompuVTabRange.InValMin":           true,
	"CompuVTabRange.InValMax":           true,
	"CompuVTabRange.OutVal":             true,
	"CompuVTabRange.NumberValueTriples": true,
}

// propertyNames holds the names of fields that are not named after their
// keyword.
var propertyNames = map[string]string{
	"RecordLayout.ReservedList": "RESERVED",
}

// ElementRef identifies an object of a module: Kind is its keyword
// (CHARACTERISTIC, COMPU_METHOD, MEMORY_SEGMENT, ...), Name its identifier.
// The objects a module has only once (MOD_PAR, MOD_COMMON, VARIANT_CODING)
// are named like their kind.
type ElementRef struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// ElementInfo is an entry of the list of all objects of a module.
type ElementInfo struct {
	ElementRef
	// Description is the long identifier of the object, where it has one.
	Description string `json:"description,omitempty"`
}

// Property is a parameter or an optional keyword of an object.
//
// Parameters carry the name they have in the struct of their keyword
// (Address, LowerLimit, ...). Keywords carry their own name (BIT_MASK,
// AXIS_DESCR, ...): one with a single parameter has it as Value, one with
// several has them as Children, and a list of names (REF_CHARACTERISTIC,
// ...) has the number of names as Value and one child per name.
type Property struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
	// Ref is set when Value is the name of an object of the module.
	Ref      *ElementRef `json:"ref,omitempty"`
	Children []Property  `json:"children,omitempty"`
}

// Element is an object of a module with everything the description file
// says about it.
type Element struct {
	ElementInfo
	Properties []Property `json:"properties,omitempty"`
}

// Elements lists all objects of the module, sorted by kind and name.
func (m *Module) Elements() []ElementInfo {
	mv := reflect.ValueOf(m).Elem()
	var out []ElementInfo
	for _, src := range elementMaps {
		objects := mv.FieldByName(src.field)
		descr := infoOf(objects.Type().Elem()).description
		for it := objects.MapRange(); it.Next(); {
			e := ElementInfo{ElementRef: ElementRef{Kind: src.kind, Name: it.Key().String()}}
			if descr >= 0 {
				e.Description = unquote(it.Value().Field(descr).String())
			}
			out = append(out, e)
		}
	}
	d := describer{m: m}
	for _, s := range []struct {
		kind string
		v    reflect.Value
	}{{kindModPar, mv.FieldByName("ModPar")}, {kindModCommon, mv.FieldByName("ModCommon")}, {kindVariantCoding, mv.FieldByName("variantCoding")}} {
		if len(d.parameters(s.v, false)) > 0 {
			out = append(out, ElementInfo{ElementRef: ElementRef{Kind: s.kind, Name: s.kind}})
		}
	}
	if m.frame.nameSet {
		out = append(out, ElementInfo{ElementRef{kindFrame, m.frame.name}, unquote(m.frame.longIdentifier)})
	}
	for i := range m.ModPar.memorySegment {
		s := &m.ModPar.memorySegment[i]
		out = append(out, ElementInfo{ElementRef{kindMemorySegment, s.name}, unquote(s.longIdentifier)})
	}
	for name := range m.ModPar.SystemConstants {
		out = append(out, ElementInfo{ElementRef: ElementRef{Kind: kindSystemConstant, Name: name}})
	}
	for name := range m.ifData {
		out = append(out, ElementInfo{ElementRef: ElementRef{Kind: kindIfData, Name: name}})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Properties returns what a description file says outside the objects of
// its modules: the versions of the format, the project with its HEADER,
// and the names of the modules.
func (a *A2L) Properties() []Property {
	var out []Property
	number := func(name string, major, minor uint16, set bool) {
		if set {
			out = append(out, Property{Name: name, Value: strconv.Itoa(int(major)) + "." + strconv.Itoa(int(minor))})
		}
	}
	number("ASAP2_VERSION", a.Asap2Version.versionNo, a.Asap2Version.upgradeNo, a.Asap2Version.versionNoSet)
	number("A2ML_VERSION", a.A2mlVersion.VersionNo, a.A2mlVersion.UpgradeNo, a.A2mlVersion.versionNoSet)
	text := func(to []Property, name, value string) []Property {
		if value = unquote(value); value != "" {
			to = append(to, Property{Name: name, Value: value})
		}
		return to
	}
	project := Property{Name: "PROJECT", Value: a.Project.Name}
	project.Children = text(project.Children, "LongIdentifier", a.Project.longIdentifier)
	h := a.Project.header
	header := Property{Name: "HEADER"}
	header.Children = text(header.Children, "Comment", h.comment)
	header.Children = text(header.Children, "VERSION", h.version.versionIdentifier)
	header.Children = text(header.Children, "PROJECT_NO", h.projectNo.projectNumber)
	if len(header.Children) > 0 {
		project.Children = append(project.Children, header)
	}
	for i := range a.Project.Modules {
		m := Property{Name: "MODULE", Value: a.Project.Modules[i].Name}
		m.Children = text(m.Children, "LongIdentifier", a.Project.Modules[i].longIdentifier)
		project.Children = append(project.Children, m)
	}
	return append(out, project)
}

// Element returns the object of the given kind and name with its
// properties. IF_DATA blocks inside it are structured along the A2ML block
// of the module where that is possible.
func (m *Module) Element(kind, name string) (Element, bool) {
	return m.element(kind, name, true)
}

func (m *Module) element(kind, name string, decodeIfData bool) (Element, bool) {
	e := Element{ElementInfo: ElementInfo{ElementRef: ElementRef{Kind: kind, Name: name}}}
	d := describer{m: m, decodeIfData: decodeIfData}
	mv := reflect.ValueOf(m).Elem()
	var v reflect.Value
	switch kind {
	case kindModPar, kindModCommon, kindVariantCoding:
		if name != kind {
			return e, false
		}
		field := map[string]string{kindModPar: "ModPar", kindModCommon: "ModCommon", kindVariantCoding: "variantCoding"}[kind]
		e.Properties = d.parameters(mv.FieldByName(field), false)
		return e, len(e.Properties) > 0
	case kindFrame:
		if !m.frame.nameSet || m.frame.name != name {
			return e, false
		}
		v = mv.FieldByName("frame")
	case kindMemorySegment:
		for i := range m.ModPar.memorySegment {
			if m.ModPar.memorySegment[i].name == name {
				v = reflect.ValueOf(m.ModPar.memorySegment[i])
				break
			}
		}
	case kindSystemConstant:
		sc, ok := m.ModPar.SystemConstants[name]
		if ok {
			e.Properties = []Property{{Name: "Value", Value: unquote(sc.Value)}}
		}
		return e, ok
	case kindIfData:
		id, ok := m.ifData[name]
		if ok {
			e.Properties = d.ifData(id).Children
		}
		return e, ok
	default:
		for _, src := range elementMaps {
			if src.kind == kind {
				v = mv.FieldByName(src.field).MapIndex(reflect.ValueOf(name))
				break
			}
		}
	}
	if !v.IsValid() {
		return e, false
	}
	if descr := infoOf(v.Type()).description; descr >= 0 {
		e.Description = unquote(v.Field(descr).String())
	}
	e.Properties = d.parameters(v, true)
	switch kind {
	case "RECORD_LAYOUT":
		// in the order of the positions in memory, the rest behind them
		position := func(p Property) int {
			if len(p.Children) > 0 && p.Children[0].Name == "Position" {
				n, _ := strconv.Atoi(p.Children[0].Value)
				return n
			}
			return 1 << 30
		}
		sort.SliceStable(e.Properties, func(i, j int) bool { return position(e.Properties[i]) < position(e.Properties[j]) })
	case "COMPU_TAB":
		t := m.CompuTabs[name]
		e.Properties = append(e.Properties, tableValues(len(t.InVal), func(i int) (string, string) {
			return formatNumber(t.InVal[i]), formatNumber(at(t.OutVal, i))
		}))
	case "COMPU_VTAB":
		t := m.CompuVTabs[name]
		e.Properties = append(e.Properties, tableValues(len(t.InVal), func(i int) (string, string) {
			return formatNumber(t.InVal[i]), unquote(atText(t.OutVal, i))
		}))
	case "COMPU_VTAB_RANGE":
		t := m.CompuVTabRanges[name]
		e.Properties = append(e.Properties, tableValues(len(t.InValMin), func(i int) (string, string) {
			return formatNumber(t.InValMin[i]) + " ... " + formatNumber(at(t.InValMax, i)), unquote(atText(t.OutVal, i))
		}))
	}
	return e, true
}

func at(v []float64, i int) float64 {
	if i < len(v) {
		return v[i]
	}
	return 0
}

func atText(v []string, i int) string {
	if i < len(v) {
		return v[i]
	}
	return ""
}

// tableValues shows a conversion table as one child per entry: the input
// value as its name, the result as its value.
func tableValues(n int, entry func(i int) (in, out string)) Property {
	p := Property{Name: "Values", Value: strconv.Itoa(n), Children: make([]Property, n)}
	for i := range p.Children {
		p.Children[i].Name, p.Children[i].Value = entry(i)
	}
	return p
}

// References returns, for every object of the module that other objects
// name, the objects that name it, sorted by kind and name. It looks at every
// object of the module, so call it once and keep the result.
func (m *Module) References() map[ElementRef][]ElementRef {
	out := map[ElementRef][]ElementRef{}
	var collect func(from ElementRef, props []Property)
	collect = func(from ElementRef, props []Property) {
		for i := range props {
			if r := props[i].Ref; r != nil && *r != from {
				if l := out[*r]; len(l) == 0 || l[len(l)-1] != from {
					out[*r] = append(l, from)
				}
			}
			collect(from, props[i].Children)
		}
	}
	// Elements is sorted, so every list comes out sorted as well
	for _, info := range m.Elements() {
		if e, ok := m.element(info.Kind, info.Name, false); ok {
			collect(info.ElementRef, e.Properties)
		}
	}
	return out
}

// hasElement reports whether the module has an object of that kind and name.
func (m *Module) hasElement(kind, name string) bool {
	var ok bool
	switch kind {
	case "AXIS_PTS":
		_, ok = m.AxisPts[name]
	case "BLOB":
		_, ok = m.blobs[name]
	case "CHARACTERISTIC":
		_, ok = m.Characteristics[name]
	case "COMPU_METHOD":
		_, ok = m.CompuMethods[name]
	case "COMPU_TAB":
		_, ok = m.CompuTabs[name]
	case "COMPU_VTAB":
		_, ok = m.CompuVTabs[name]
	case "COMPU_VTAB_RANGE":
		_, ok = m.CompuVTabRanges[name]
	case "FUNCTION":
		_, ok = m.Functions[name]
	case "GROUP":
		_, ok = m.Groups[name]
	case "INSTANCE":
		_, ok = m.instances[name]
	case "MEASUREMENT":
		_, ok = m.Measurements[name]
	case "RECORD_LAYOUT":
		_, ok = m.RecordLayouts[name]
	case "TRANSFORMER":
		_, ok = m.transformers[name]
	case "TYPEDEF_AXIS":
		_, ok = m.typeDefAxis[name]
	case "TYPEDEF_BLOB":
		_, ok = m.typeDefBlobs[name]
	case "TYPEDEF_CHARACTERISTIC":
		_, ok = m.typeDefCharacteristics[name]
	case "TYPEDEF_MEASUREMENT":
		_, ok = m.typeDefMeasurements[name]
	case "TYPEDEF_STRUCTURE":
		_, ok = m.typeDefStructures[name]
	case "UNIT":
		_, ok = m.Units[name]
	case "USER_RIGHTS":
		_, ok = m.userRights[name]
	case kindMemorySegment:
		for i := range m.ModPar.memorySegment {
			if m.ModPar.memorySegment[i].name == name {
				return true
			}
		}
	}
	return ok
}

// resolve returns the object a name refers to, or nil when the module has
// none of the possible kinds under that name. A name of an element of an
// instance (Structure.Component, Array[3]) leads to the instance.
func (m *Module) resolve(kinds []string, name string) *ElementRef {
	if len(kinds) == 0 || name == "" {
		return nil
	}
	for _, k := range kinds {
		if m.hasElement(k, name) {
			return &ElementRef{Kind: k, Name: name}
		}
	}
	if i := strings.IndexAny(name, ".["); i > 0 {
		for _, k := range kinds {
			if k == "INSTANCE" && m.hasElement(k, name[:i]) {
				return &ElementRef{Kind: k, Name: name[:i]}
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// reading the keyword structs

// fieldInfo describes a field of a keyword struct that is shown.
type fieldInfo struct {
	index   int
	name    string   // name of the property
	set     int      // index of the field that says whether it was given, or -1
	targets []string // kinds of object the value may name
}

// typeInfo describes a keyword struct.
type typeInfo struct {
	fields      []fieldInfo
	description int  // index of the long identifier, or -1
	nameField   int  // index into fields of the name of the object, or -1
	flag        bool // a keyword without parameters
}

var typeInfos sync.Map // reflect.Type -> *typeInfo

var (
	ifDataType         = reflect.TypeOf(IfData{})
	annotationTextType = reflect.TypeOf(annotationText{})
)

func infoOf(t reflect.Type) *typeInfo {
	if ti, ok := typeInfos.Load(t); ok {
		return ti.(*typeInfo)
	}
	ti := &typeInfo{description: -1, nameField: -1}
	index := map[string]int{}
	for i := 0; i < t.NumField(); i++ {
		index[strings.ToLower(t.Field(i).Name)] = i
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		lower := strings.ToLower(f.Name)
		if f.Type.Kind() == reflect.Bool && strings.HasSuffix(f.Name, "Set") {
			continue
		}
		if lower == "longidentifier" || lower == "grouplongidentifier" {
			ti.description = i
		}
		if hiddenFields[t.Name()+"."+f.Name] {
			continue
		}
		fi := fieldInfo{index: i, set: -1, targets: referenceTargets[t.Name()+"."+f.Name]}
		if s, ok := index[lower+"set"]; ok {
			fi.set = s
		}
		switch elem := structType(f.Type); {
		case elem == ifDataType:
			fi.name = kindIfData
		case elem != nil:
			fi.name = keywordName(f.Name)
		default:
			fi.name = strings.ToUpper(f.Name[:1]) + f.Name[1:]
			// an optional keyword that is kept as a plain value
			if kw, ok := knownKeyword(f.Name); ok && fi.set < 0 && !f.IsExported() {
				fi.name = kw
			}
		}
		if name, ok := propertyNames[t.Name()+"."+f.Name]; ok {
			fi.name = name
		}
		if lower == "name" || lower == "groupname" || lower == "userlevelid" {
			ti.nameField = len(ti.fields)
		}
		ti.fields = append(ti.fields, fi)
	}
	if len(ti.fields) == 1 && t.Field(ti.fields[0].index).Type.Kind() == reflect.Bool {
		ti.flag = true
	}
	typeInfos.Store(t, ti)
	return ti
}

// structType returns the struct type of a field that holds a keyword or a
// list of keywords, and nil for a field that holds values.
func structType(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
		t = t.Elem()
	}
	if t.Kind() == reflect.Struct {
		return t
	}
	return nil
}

var (
	keywordIndexOnce sync.Once
	keywordIndex     map[string]string // keyword without underscores, lower case -> keyword
)

// knownKeyword finds the keyword a field is named after: bitMask and
// BIT_MASK, fixNoAxisPts4 and FIX_NO_AXIS_PTS_4.
func knownKeyword(field string) (string, bool) {
	keywordIndexOnce.Do(func() {
		keywordIndex = make(map[string]string, len(keywordMap))
		for kw := range keywordMap {
			keywordIndex[strings.ToLower(strings.ReplaceAll(kw, "_", ""))] = kw
		}
	})
	kw, ok := keywordIndex[strings.ToLower(field)]
	return kw, ok
}

// keywordName returns the keyword a field holds. Keywords without
// parameters are not in the keyword table; their name is derived from the
// name of the field (readOnly: READ_ONLY).
func keywordName(field string) string {
	if kw, ok := knownKeyword(field); ok {
		return kw
	}
	var b strings.Builder
	for i, r := range field {
		if i > 0 && unicode.IsUpper(r) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToUpper(r))
	}
	return b.String()
}

func formatNumber(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// describer turns keyword structs into properties.
type describer struct {
	m            *Module
	decodeIfData bool
}

// parameters returns the properties of a keyword struct. For an object
// itself (top) the name and the long identifier are left out, they are part
// of the Element.
func (d *describer) parameters(v reflect.Value, top bool) []Property {
	ti := infoOf(v.Type())
	var out []Property
	for n, fi := range ti.fields {
		if top && (n == ti.nameField || fi.index == ti.description) {
			continue
		}
		if fi.set >= 0 && !v.Field(fi.set).Bool() {
			continue
		}
		out = d.appendField(out, fi, v.Field(fi.index))
	}
	return out
}

func (d *describer) appendField(out []Property, fi fieldInfo, v reflect.Value) []Property {
	given := fi.set >= 0
	switch v.Kind() {
	case reflect.String:
		if s := v.String(); s != "" || given {
			out = append(out, Property{Name: fi.name, Value: unquote(s), Ref: d.m.resolve(fi.targets, s)})
		}
	case reflect.Bool:
		if v.Bool() {
			out = append(out, Property{Name: fi.name, Value: "true"})
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if i := v.Int(); i != 0 || given {
			out = append(out, Property{Name: fi.name, Value: strconv.FormatInt(i, 10)})
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if u := v.Uint(); u != 0 || given {
			out = append(out, Property{Name: fi.name, Value: strconv.FormatUint(u, 10)})
		}
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); f != 0 || given {
			out = append(out, Property{Name: fi.name, Value: formatNumber(f)})
		}
	case reflect.Struct:
		out = d.appendKeyword(out, fi, v)
	case reflect.Slice, reflect.Array:
		if v.Len() == 0 {
			break
		}
		if v.Type().Elem().Kind() == reflect.Struct {
			for i := 0; i < v.Len(); i++ {
				out = d.appendKeyword(out, fi, v.Index(i))
			}
			break
		}
		// a list of values: one line, or one child per name of another
		// object; every item of the list was given, hence set
		item := fieldInfo{set: 0, targets: fi.targets}
		var items []Property
		for i := 0; i < v.Len(); i++ {
			items = d.appendField(items, item, v.Index(i))
		}
		if fi.targets != nil {
			out = append(out, Property{Name: fi.name, Value: strconv.Itoa(len(items)), Children: items})
			break
		}
		words := make([]string, len(items))
		for i := range items {
			words[i] = items[i].Value
		}
		out = append(out, Property{Name: fi.name, Value: strings.Join(words, " ")})
	}
	return out
}

// appendKeyword adds a keyword that is written inside another one.
func (d *describer) appendKeyword(out []Property, fi fieldInfo, v reflect.Value) []Property {
	if v.Type() == annotationTextType {
		// several strings, each a line of the text
		lines := unquoteAll(v.FieldByName("annotationText").String())
		if len(lines) == 0 {
			return out
		}
		for i := range lines[:len(lines)-1] {
			if !strings.HasSuffix(lines[i], "\n") {
				lines[i] += "\n"
			}
		}
		return append(out, Property{Name: fi.name, Value: strings.Join(lines, "")})
	}
	if v.Type() == ifDataType {
		id := IfData{name: v.FieldByName("name").String()}
		words := v.FieldByName("data")
		for i := 0; i < words.Len(); i++ {
			id.data = append(id.data, words.Index(i).String())
		}
		return append(out, d.ifData(id))
	}
	ti := infoOf(v.Type())
	props := d.parameters(v, false)
	switch {
	case len(props) == 0:
		return out
	case ti.flag:
		return append(out, Property{Name: fi.name})
	case len(ti.fields) == 1:
		// a keyword with one parameter is shown as that parameter
		props[0].Name = fi.name
		return append(out, props[0])
	}
	p := Property{Name: fi.name, Children: props}
	if ti.nameField >= 0 && len(props) > 0 && props[0].Name == ti.fields[ti.nameField].name {
		// a named part of an object (MEMORY_SEGMENT, STRUCTURE_COMPONENT, ...)
		p.Value, p.Ref, p.Children = props[0].Value, props[0].Ref, props[1:]
	}
	return append(out, p)
}

// ifData shows an IF_DATA block: structured along the A2ML block where that
// works, and as its words otherwise.
func (d *describer) ifData(id IfData) Property {
	p := Property{Name: kindIfData, Value: id.name}
	if !d.decodeIfData {
		return p
	}
	node, err := d.m.DecodeIfData(id)
	if node != nil {
		p.Children = ifDataProperties(node.Children)
	}
	if err != nil {
		p.Children = append(p.Children,
			Property{Name: "Not structured", Value: err.Error()},
			Property{Name: "Words", Value: strings.Join(id.data, " ")})
	}
	return p
}

// ifDataProperties shows the children of a group of an IF_DATA block. A
// group that only holds values gets them as its value.
func ifDataProperties(nodes []*IfDataNode) []Property {
	out := make([]Property, 0, len(nodes))
	for _, n := range nodes {
		if n.Kind != IfDataTag && n.Kind != IfDataBlock {
			out = append(out, Property{Value: n.Text})
			continue
		}
		p := Property{Name: n.Tag}
		var words []string
		for _, c := range n.Children {
			if c.Kind == IfDataTag || c.Kind == IfDataBlock {
				words = nil
				p.Children = ifDataProperties(n.Children)
				break
			}
			words = append(words, c.Text)
		}
		p.Value = strings.Join(words, " ")
		out = append(out, p)
	}
	return out
}
