package a2l

import (
	"reflect"
	"strings"
	"testing"

	"github.com/x448/float16"
)

// enums are the lists of values a parameter may have: the name the
// errors use for the list, its parser, and every value of the list as
// the standard writes it. All parsers but one read the token they
// stand on; steps marks the one that steps on to its value itself.
var enums = []struct {
	name   string
	parse  func(*tokenGenerator) (string, error)
	values []string
	steps  bool
}{
	{"encoding", func(t *tokenGenerator) (string, error) { v, err := parseEncodingEnum(t); return string(v), err }, []string{"UTF8", "UTF16", "UTF32"}, false},
	{"datatype", func(t *tokenGenerator) (string, error) { v, err := parseDataTypeEnum(t); return string(v), err },
		[]string{"UBYTE", "SBYTE", "UWORD", "SWORD", "ULONG", "SLONG", "A_UINT64", "A_INT64", "FLOAT16_IEEE", "FLOAT32_IEEE", "FLOAT64_IEEE"}, false},
	{"datasize", func(t *tokenGenerator) (string, error) { v, err := parseDataSizeEnum(t); return string(v), err }, []string{"BYTE", "WORD", "LONG"}, false},
	{"addrtype", func(t *tokenGenerator) (string, error) { v, err := parseAddrTypeEnum(t); return string(v), err }, []string{"PBYTE", "PWORD", "PLONG", "PLONGLONG", "DIRECT"}, false},
	{"byteorder", func(t *tokenGenerator) (string, error) { v, err := parseByteOrderEnum(t); return string(v), err },
		[]string{"LITTLE_ENDIAN", "BIG_ENDIAN", "MSB_LAST", "MSB_FIRST", "MSB_FIRST_MSW_LAST", "MSB_LAST_MSW_FIRST"}, false},
	{"indexorder", func(t *tokenGenerator) (string, error) { v, err := parseIndexOrderEnum(t); return string(v), err }, []string{"INDEX_INCR", "INDEX_DECR"}, false},
	{"attribute", func(t *tokenGenerator) (string, error) { v, err := parseAttributeEnum(t); return string(v), err },
		[]string{"CURVE_AXIS", "COM_AXIS", "FIX_AXIS", "RES_AXIS", "STD_AXIS", "INTERN", "EXTERN"}, false},
	{"calibrationAccess", func(t *tokenGenerator) (string, error) {
		v, err := parseCalibrationAccessEnum(t)
		return string(v), err
	},
		[]string{"CALIBRATION", "NO_CALIBRATION", "NOT_IN_MCD_SYSTEM", "OFFLINE_CALIBRATION"}, true},
	{"type", func(t *tokenGenerator) (string, error) { v, err := parseTypeEnum(t); return string(v), err },
		[]string{"ASCII", "CURVE", "MAP", "CUBOID", "CUBE_4", "CUBE_5", "VAL_BLK", "VALUE"}, false},
	{"conversionType", func(t *tokenGenerator) (string, error) { v, err := parseConversionTypeEnum(t); return string(v), err },
		[]string{"IDENTICAL", "FORM", "LINEAR", "RAT_FUNC", "TAB_INTP", "TAB_NOINTP", "TAB_VERB"}, false},
	{"indexMode", func(t *tokenGenerator) (string, error) { v, err := parseIndexModeEnum(t); return string(v), err },
		[]string{"ALTERNATE_CURVES", "ALTERNATE_WITH_X", "ALTERNATE_WITH_Y", "COLUMN_DIR", "ROW_DIR"}, false},
	{"mode", func(t *tokenGenerator) (string, error) { v, err := parseModeEnum(t); return string(v), err }, []string{"ABSOLUTE", "DIFFERENCE"}, false},
	{"prgType", func(t *tokenGenerator) (string, error) { v, err := parsePrgTypeEnum(t); return string(v), err },
		[]string{"PRG_CODE", "PRG_DATA", "PRG_RESERVED", "CALIBRATION_VARIABLES", "CODE", "DATA", "EXCLUDE_FROM_FLASH", "OFFLINE_DATA", "RESERVED", "SERAM", "VARIABLES"}, false},
	{"memoryType", func(t *tokenGenerator) (string, error) { v, err := parseMemoryTypeEnum(t); return string(v), err },
		[]string{"EEPROM", "EPROM", "FLASH", "RAM", "ROM", "REGISTER", "NOT_IN_ECU"}, false},
	{"monotonyType", func(t *tokenGenerator) (string, error) { v, err := parseMonotonyTypeEnum(t); return string(v), err },
		[]string{"MON_DECREASE", "MON_INCREASE", "STRICT_DECREASE", "STRICT_INCREASE", "MONOTONOUS", "STRICT_MON", "NOT_MON"}, false},
	{"tag", func(t *tokenGenerator) (string, error) { v, err := parseTagEnum(t); return string(v), err }, []string{"NUMERIC"}, false},
	{"trigger", func(t *tokenGenerator) (string, error) { v, err := parseTriggerEnum(t); return string(v), err }, []string{"ON_CHANGE", "ON_USER_REQUEST"}, false},
}

// Every value of every list is read as itself; a word that is in no
// list, the value of another list and no word at all are refused with
// the word and the name of the list in the error.
func TestEnumValues(t *testing.T) {
	t.Cleanup(func() { tokenList = nil })
	parse := func(f func(*tokenGenerator) (string, error), steps bool, token string) (string, error) {
		tokenList = []string{token}
		if steps {
			tokenList = []string{"CALIBRATION_ACCESS", token}
		}
		tok := newTokenGenerator()
		return f(&tok)
	}
	for _, e := range enums {
		for _, v := range e.values {
			if got, err := parse(e.parse, e.steps, v); err != nil || got != v {
				t.Errorf("%s %s: %q, %v", e.name, v, got, err)
			}
		}
		for _, bad := range []string{"NO_SUCH_VALUE", strings.ToLower(e.values[0]), ""} {
			got, err := parse(e.parse, e.steps, bad)
			if err == nil || got != "" || !strings.Contains(err.Error(), "incorrect value "+bad+" for enum "+e.name) {
				t.Errorf("%s %q: %q, %v", e.name, bad, got, err)
			}
		}
	}
}

// The sizes and Go types of the data types, and how they and the byte
// orders are written.
func TestEnumSizesAndNames(t *testing.T) {
	for _, c := range []struct {
		datatype DataTypeEnum
		name     string
		bits     uint16
		value    interface{}
	}{
		{UBYTE, "UBYTE", 8, uint8(0)}, {SBYTE, "SBYTE", 8, int8(0)}, {UWORD, "UWORD", 16, uint16(0)}, {SWORD, "SWORD", 16, int16(0)}, {ULONG, "ULONG", 32, uint32(0)}, {SLONG, "SLONG", 32, int32(0)},
		{AUint64, "A_UINT64", 64, uint64(0)}, {AInt64, "A_INT64", 64, int64(0)}, {Float16Ieee, "FLOAT16_IEEE", 16, float16.Float16(0)}, {Float32Ieee, "FLOAT32_IEEE", 32, float32(0)},
		{Float64Ieee, "FLOAT64_IEEE", 64, float64(0)}, {undefinedDatatype, "", 0, nil}, {DataTypeEnum("OTHER"), "", 0, nil},
	} {
		d := c.datatype
		if d.String() != c.name || d.GetDatatypeLength() != c.bits || !reflect.DeepEqual(d.GetType(), c.value) {
			t.Errorf("%q: written %q, %d bits, a %T; want %q, %d bits, a %T", string(c.datatype), d.String(), d.GetDatatypeLength(), d.GetType(), c.name, c.bits, c.value)
		}
		// the Go type has the size the data type has
		if c.value != nil && reflect.TypeOf(d.GetType()).Bits() != int(c.bits) {
			t.Errorf("%s: its Go type %T has %d bits", c.name, d.GetType(), reflect.TypeOf(d.GetType()).Bits())
		}
	}
	for size, bits := range map[DataSizeEnum]uint16{BYTE: 8, WORD: 16, LONG: 32, undefinedDatasize: 0, DataSizeEnum("OTHER"): 0} {
		if got := size.GetDataSizeLength(); got != bits {
			t.Errorf("the size %q has %d bits, want %d", string(size), got, bits)
		}
	}
	for order, name := range map[ByteOrderEnum]string{LittleEndian: "LITTLE_ENDIAN", BigEndian: "BIG_ENDIAN", MsbLast: "MSB_LAST", MsbFirst: "MSB_FIRST", MsbFirstMswLast: "MSB_FIRST_MSW_LAST",
		MsbLastMswFirst: "MSB_LAST_MSW_FIRST", undefinedByteorder: "", ByteOrderEnum("OTHER"): ""} {
		if got := order.String(); got != name {
			t.Errorf("the byte order %q is written %q", string(order), got)
		}
	}
}
