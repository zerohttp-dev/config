package config

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
)

// Integer and float flags use the same conversion rules as environment and
// file values. pflag's built-in numeric values parse integers with base 0, so
// a leading zero selects octal, and they accept float values that cannot be
// represented exactly. The values below keep flag behavior consistent with
// the rest of the loader.

type signedInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type unsignedInteger interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type strictFloat interface {
	~float32 | ~float64
}

// flagValueGetter exposes the decoded value of a custom slice or map flag so
// the loader can resolve it with the same rules as other sources.
type flagValueGetter interface {
	Get() any
}

// sliceFlagValue is a pflag.Value for slice flags. Each element is parsed with
// convertElement, so integer bases and float precision match the environment
// and config file. The first Set replaces the default and later Sets append,
// matching pflag's slice flags.
type sliceFlagValue struct {
	value   reflect.Value
	elem    reflect.Type
	kind    string
	changed bool
}

func newSliceFlagValue(def any, elem reflect.Type, kind string) *sliceFlagValue {
	return &sliceFlagValue{value: reflect.ValueOf(def), elem: elem, kind: kind}
}

func (v *sliceFlagValue) Set(s string) error {
	parts, err := sliceFlagParts(v.elem, s)
	if err != nil {
		return err
	}
	parsed := reflect.MakeSlice(v.value.Type(), len(parts), len(parts))
	for i, part := range parts {
		converted, err := convertElement(v.elem, part)
		if err != nil {
			return fmt.Errorf("element %d: %w", i, err)
		}
		parsed.Index(i).Set(reflect.ValueOf(converted))
	}
	if v.changed {
		v.value = reflect.AppendSlice(v.value, parsed)
	} else {
		v.value = parsed
	}
	v.changed = true
	return nil
}

func (v *sliceFlagValue) String() string {
	if !v.value.IsValid() || v.value.Len() == 0 {
		return ""
	}
	parts := make([]string, v.value.Len())
	for i := range parts {
		parts[i] = flagElementString(v.value.Index(i))
	}
	if v.elem.Kind() == reflect.String {
		return "[" + strings.TrimSuffix(writeCSVList(parts), "\n") + "]"
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func (v *sliceFlagValue) Type() string { return v.kind }

// Get returns the current slice value.
func (v *sliceFlagValue) Get() any { return v.value.Interface() }

// mapFlagValue is a pflag.Value for string-keyed map flags. Each value is
// parsed with convertElement. The first Set replaces the default and later
// Sets merge into the existing map, matching pflag's map flags.
type mapFlagValue struct {
	value   reflect.Value
	elem    reflect.Type
	kind    string
	changed bool
}

func newMapFlagValue(def any, elem reflect.Type, kind string) *mapFlagValue {
	return &mapFlagValue{value: reflect.ValueOf(def), elem: elem, kind: kind}
}

func (v *mapFlagValue) Set(s string) error {
	parts, err := mapFlagParts(s)
	if err != nil {
		return err
	}
	out := reflect.MakeMap(v.value.Type())
	keyType := v.value.Type().Key()
	for _, pair := range parts {
		key, raw, ok := strings.Cut(pair, "=")
		if !ok {
			return fmt.Errorf("%s must be formatted as key=value", pair)
		}
		converted, err := convertElement(v.elem, raw)
		if err != nil {
			return fmt.Errorf("key %q: %w", key, err)
		}
		out.SetMapIndex(reflect.ValueOf(key).Convert(keyType), reflect.ValueOf(converted))
	}
	if v.changed {
		for _, key := range out.MapKeys() {
			v.value.SetMapIndex(key, out.MapIndex(key))
		}
	} else {
		v.value = out
	}
	v.changed = true
	return nil
}

func (v *mapFlagValue) String() string {
	if !v.value.IsValid() || v.value.Len() == 0 {
		return ""
	}
	records := make([]string, 0, v.value.Len())
	for _, key := range v.value.MapKeys() {
		records = append(records, key.String()+"="+flagElementString(v.value.MapIndex(key)))
	}
	sort.Strings(records)
	return "[" + strings.TrimSuffix(writeCSVList(records), "\n") + "]"
}

func (v *mapFlagValue) Type() string { return v.kind }

// Get returns the current map value.
func (v *mapFlagValue) Get() any { return v.value.Interface() }

// sliceFlagParts splits a slice flag value the way pflag does: string
// elements are CSV records, boolean elements drop quotes and trim spaces, and
// other elements are plain comma-separated fields.
func sliceFlagParts(elem reflect.Type, value string) ([]string, error) {
	switch elem.Kind() {
	case reflect.String:
		if value == "" {
			return nil, nil
		}
		return readCSVList(value)
	case reflect.Bool:
		if value == "" {
			return nil, nil
		}
		cleaned := strings.NewReplacer(`"`, "", `'`, "", "`", "").Replace(value)
		parts, err := readCSVList(cleaned)
		if err != nil {
			return nil, err
		}
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		return parts, nil
	default:
		parts := strings.Split(value, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		return parts, nil
	}
}

// mapFlagParts splits a map flag value into key=value records. A value with
// one "=" is used as-is; otherwise it is read as a single CSV record, matching
// pflag's stringToString parsing.
func mapFlagParts(value string) ([]string, error) {
	switch strings.Count(value, "=") {
	case 0:
		return nil, fmt.Errorf("%s must be formatted as key=value", value)
	case 1:
		return []string{strings.Trim(value, `"`)}, nil
	default:
		return readCSVList(value)
	}
}

func readCSVList(value string) ([]string, error) {
	reader := csv.NewReader(strings.NewReader(value))
	reader.TrimLeadingSpace = true
	return reader.Read()
}

func writeCSVList(values []string) string {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	_ = writer.Write(values)
	writer.Flush()
	return buf.String()
}

// flagElementString formats one flag element. Floats use the shortest form
// that round-trips at their precision.
func flagElementString(value reflect.Value) string {
	switch value.Kind() {
	case reflect.String:
		return value.String()
	case reflect.Bool:
		return strconv.FormatBool(value.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(value.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(value.Float(), 'g', -1, value.Type().Bits())
	}
	return fmt.Sprint(value.Interface())
}

// base10SignedValue is a pflag.Value for signed integer flags.
type base10SignedValue[T signedInteger] struct {
	value *T
	bits  int
	kind  string
}

func (v *base10SignedValue[T]) Set(s string) error {
	parsed, err := parseInt(s, v.bits)
	if err != nil {
		return err
	}
	*v.value = T(parsed)
	return nil
}

func (v *base10SignedValue[T]) String() string {
	return strconv.FormatInt(int64(*v.value), 10)
}

func (v *base10SignedValue[T]) Type() string { return v.kind }

// base10UnsignedValue is a pflag.Value for unsigned integer flags.
type base10UnsignedValue[T unsignedInteger] struct {
	value *T
	bits  int
	kind  string
}

func (v *base10UnsignedValue[T]) Set(s string) error {
	parsed, err := parseUint(s, v.bits)
	if err != nil {
		return err
	}
	*v.value = T(parsed)
	return nil
}

func (v *base10UnsignedValue[T]) String() string {
	return strconv.FormatUint(uint64(*v.value), 10)
}

func (v *base10UnsignedValue[T]) Type() string { return v.kind }

// strictFloatValue is a pflag.Value for float flags. It rejects values that
// cannot be represented exactly in the flag's precision.
type strictFloatValue[T strictFloat] struct {
	value *T
	bits  int
	kind  string
}

func (v *strictFloatValue[T]) Set(s string) error {
	parsed, err := parseFloat(s, v.bits)
	if err != nil {
		return err
	}
	*v.value = T(parsed)
	return nil
}

func (v *strictFloatValue[T]) String() string {
	return strconv.FormatFloat(float64(*v.value), 'g', -1, v.bits)
}

func (v *strictFloatValue[T]) Type() string { return v.kind }

func signedFlag[T signedInteger](def T, bits int, kind string) pflag.Value {
	return &base10SignedValue[T]{value: &def, bits: bits, kind: kind}
}

func unsignedFlag[T unsignedInteger](def T, bits int, kind string) pflag.Value {
	return &base10UnsignedValue[T]{value: &def, bits: bits, kind: kind}
}

func floatFlag[T strictFloat](def T, bits int, kind string) pflag.Value {
	return &strictFloatValue[T]{value: &def, bits: bits, kind: kind}
}
