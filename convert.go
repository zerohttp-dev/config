package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// errNotApplicable reports that a value form does not apply to a type, for
// example a comma-separated environment value for a slice of structs. Callers
// treat it as "no value" and fall through to the next source.
var errNotApplicable = errors.New("value form does not apply")

// convertTo converts raw to the type rt. Scalars are range-checked, slices and
// maps are converted element by element where the elements are scalar, and
// composite elements are returned for a later mapstructure decode.
func convertTo(rt reflect.Type, raw any) (any, error) {
	if raw == nil {
		return nil, nil
	}

	switch rt.Kind() {
	case reflect.Slice:
		return sliceItems(rt.Elem(), raw)
	case reflect.Map:
		if rt.Key().Kind() != reflect.String {
			return raw, nil
		}
		return mapItems(rt.Elem(), raw)
	case reflect.Array, reflect.Struct:
		if rt == timeType {
			return timeValue(raw)
		}
		return raw, nil
	default:
		value, err := convertScalarTo(rt, raw)
		if err != nil {
			return nil, err
		}
		return value.Interface(), nil
	}
}

// convertScalarTo converts raw to rt, which must be a scalar or duration type.
func convertScalarTo(rt reflect.Type, raw any) (reflect.Value, error) {
	out := reflect.New(rt).Elem()
	if rt == durationType {
		value, err := durationValue(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetInt(int64(value))
		return out, nil
	}

	switch rt.Kind() {
	case reflect.String:
		value, err := stringValue(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetString(value)
	case reflect.Bool:
		value, err := boolValue(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetBool(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value, err := intValue(raw, rt.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetInt(value)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value, err := uintValue(raw, rt.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetUint(value)
	case reflect.Float32, reflect.Float64:
		value, err := floatValue(raw, rt.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetFloat(value)
	default:
		return reflect.Value{}, fmt.Errorf("unsupported scalar type %s", rt)
	}
	return out, nil
}

func stringValue(raw any) (string, error) {
	switch value := raw.(type) {
	case string:
		return value, nil
	case []byte:
		return string(value), nil
	case json.Number:
		return value.String(), nil
	default:
		rv := reflect.ValueOf(raw)
		switch rv.Kind() {
		case reflect.String:
			return rv.String(), nil
		case reflect.Bool:
			return strconv.FormatBool(rv.Bool()), nil
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return strconv.FormatInt(rv.Int(), 10), nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return strconv.FormatUint(rv.Uint(), 10), nil
		case reflect.Float32, reflect.Float64:
			return strconv.FormatFloat(rv.Float(), 'g', -1, 64), nil
		}
		return "", fmt.Errorf("cannot convert %T to string", raw)
	}
}

func boolValue(raw any) (bool, error) {
	switch value := raw.(type) {
	case string:
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return false, fmt.Errorf("invalid boolean")
		}
		return parsed, nil
	case json.Number:
		return numberBool(value)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Bool:
		return rv.Bool(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() != 0, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint() != 0, nil
	case reflect.Float32, reflect.Float64:
		return rv.Float() != 0, nil
	}
	return false, fmt.Errorf("cannot convert %T to bool", raw)
}

func numberBool(value json.Number) (bool, error) {
	parsed, err := strconv.ParseFloat(value.String(), 64)
	if err != nil {
		return false, fmt.Errorf("invalid boolean")
	}
	return parsed != 0, nil
}

// numberBase returns the base and digits for an integer literal. A leading
// zero does not select octal: only an explicit 0x, 0b, or 0o prefix selects a
// base other than 10. Underscores are accepted as digit separators.
func numberBase(value string) (int, string) {
	base := 10
	sign := ""
	digits := value
	if len(digits) > 0 && (digits[0] == '+' || digits[0] == '-') {
		sign, digits = digits[:1], digits[1:]
	}
	if len(digits) > 2 && digits[0] == '0' {
		switch digits[1] {
		case 'x', 'X':
			base, digits = 16, digits[2:]
		case 'b', 'B':
			base, digits = 2, digits[2:]
		case 'o', 'O':
			base, digits = 8, digits[2:]
		}
	}
	return base, sign + strings.ReplaceAll(digits, "_", "")
}

// parseInt parses an integer without base-0 octal surprises. The error does
// not quote the input because the value may be a secret assigned to the wrong
// key.
func parseInt(value string, bits int) (int64, error) {
	base, digits := numberBase(value)
	parsed, err := strconv.ParseInt(digits, base, bits)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, fmt.Errorf("value out of range")
		}
		return 0, fmt.Errorf("invalid integer")
	}
	return parsed, nil
}

// parseUint is the unsigned counterpart of parseInt.
func parseUint(value string, bits int) (uint64, error) {
	base, digits := numberBase(value)
	parsed, err := strconv.ParseUint(digits, base, bits)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, fmt.Errorf("value out of range")
		}
		return 0, fmt.Errorf("invalid unsigned integer")
	}
	return parsed, nil
}

func intValue(raw any, bits int) (int64, error) {
	switch value := raw.(type) {
	case string:
		return parseInt(value, bits)
	case json.Number:
		return parseInt(value.String(), bits)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return checkIntBits(rv.Int(), bits)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value := rv.Uint()
		if value > math.MaxInt64 {
			return 0, fmt.Errorf("value overflows int64")
		}
		return checkIntBits(int64(value), bits)
	case reflect.Float32, reflect.Float64:
		value := rv.Float()
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) {
			return 0, fmt.Errorf("value is not an integer")
		}
		if value < -1<<63 || value >= 1<<63 {
			return 0, fmt.Errorf("value overflows int64")
		}
		return checkIntBits(int64(value), bits)
	}
	return 0, fmt.Errorf("cannot convert %T to integer", raw)
}

func checkIntBits(value int64, bits int) (int64, error) {
	if bits < 64 {
		min := -(int64(1) << (bits - 1))
		max := int64(1)<<(bits-1) - 1
		if value < min || value > max {
			return 0, fmt.Errorf("value overflows int%d", bits)
		}
	}
	return value, nil
}

func uintValue(raw any, bits int) (uint64, error) {
	switch value := raw.(type) {
	case string:
		return parseUint(value, bits)
	case json.Number:
		return parseUint(value.String(), bits)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value := rv.Int()
		if value < 0 {
			return 0, fmt.Errorf("value is negative")
		}
		return checkUintBits(uint64(value), bits)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return checkUintBits(rv.Uint(), bits)
	case reflect.Float32, reflect.Float64:
		value := rv.Float()
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) || value < 0 {
			return 0, fmt.Errorf("value is not an unsigned integer")
		}
		if value >= 1<<64 {
			return 0, fmt.Errorf("value overflows uint64")
		}
		return checkUintBits(uint64(value), bits)
	}
	return 0, fmt.Errorf("cannot convert %T to unsigned integer", raw)
}

func checkUintBits(value uint64, bits int) (uint64, error) {
	if bits < 64 {
		max := uint64(1)<<bits - 1
		if value > max {
			return 0, fmt.Errorf("value overflows uint%d", bits)
		}
	}
	return value, nil
}

func floatValue(raw any, bits int) (float64, error) {
	switch value := raw.(type) {
	case string:
		return parseFloat(value, bits)
	case json.Number:
		return parseFloat(value.String(), bits)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return intToFloat(rv.Int(), bits)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return uintToFloat(rv.Uint(), bits)
	case reflect.Float32, reflect.Float64:
		value := rv.Float()
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("value is not a finite float")
		}
		if bits == 32 {
			converted := float32(value)
			wide := float64(converted)
			if math.IsInf(wide, 0) {
				return 0, fmt.Errorf("value out of range")
			}
			if wide != value {
				return 0, fmt.Errorf("value cannot be represented exactly as float32")
			}
			return wide, nil
		}
		return value, nil
	}
	return 0, fmt.Errorf("cannot convert %T to float", raw)
}

// parseFloat parses a float without quoting the input in errors. Integer
// literals are converted through the integer path so values that cannot be
// represented exactly in the target precision are rejected instead of
// silently rounded. Decimal and exponent forms keep standard float parsing.
func parseFloat(value string, bits int) (float64, error) {
	base, digits := numberBase(value)
	if base != 10 || decimalInteger(digits) {
		return parseFloatInteger(base, digits, bits)
	}
	parsed, err := strconv.ParseFloat(value, bits)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, fmt.Errorf("value out of range")
		}
		return 0, fmt.Errorf("invalid float")
	}
	if math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, fmt.Errorf("value is not a finite float")
	}
	return parsed, nil
}

// decimalInteger reports whether value is an optionally signed run of decimal
// digits. Underscores and base prefixes have already been removed.
func decimalInteger(value string) bool {
	if value == "" {
		return false
	}
	if value[0] == '+' || value[0] == '-' {
		value = value[1:]
	}
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

// parseFloatInteger converts an integer literal without losing precision.
func parseFloatInteger(base int, digits string, bits int) (float64, error) {
	if strings.HasPrefix(digits, "+") || strings.HasPrefix(digits, "-") {
		parsed, err := strconv.ParseInt(digits, base, 64)
		if err != nil {
			return 0, integerFloatError(err)
		}
		return intToFloat(parsed, bits)
	}

	parsed, err := strconv.ParseInt(digits, base, 64)
	if err == nil {
		return intToFloat(parsed, bits)
	}
	if !errors.Is(err, strconv.ErrRange) {
		return 0, integerFloatError(err)
	}
	unsigned, unsignedErr := strconv.ParseUint(digits, base, 64)
	if unsignedErr != nil {
		return 0, integerFloatError(unsignedErr)
	}
	return uintToFloat(unsigned, bits)
}

func integerFloatError(err error) error {
	if errors.Is(err, strconv.ErrRange) {
		return fmt.Errorf("value out of range")
	}
	return fmt.Errorf("invalid float")
}

// intToFloat converts an integer without losing precision. Values that cannot
// be represented exactly are rejected instead of silently rounded.
func intToFloat(value int64, bits int) (float64, error) {
	if bits == 32 {
		converted := float32(value)
		wide := float64(converted)
		if wide >= 1<<63 || wide < -1<<63 || int64(converted) != value {
			return 0, fmt.Errorf("value cannot be represented exactly as float32")
		}
		return wide, nil
	}
	converted := float64(value)
	if converted >= 1<<63 || converted < -1<<63 || int64(converted) != value {
		return 0, fmt.Errorf("value cannot be represented exactly as float64")
	}
	return converted, nil
}

// uintToFloat is the unsigned counterpart of intToFloat.
func uintToFloat(value uint64, bits int) (float64, error) {
	if bits == 32 {
		converted := float32(value)
		wide := float64(converted)
		if wide >= 1<<64 || uint64(converted) != value {
			return 0, fmt.Errorf("value cannot be represented exactly as float32")
		}
		return wide, nil
	}
	converted := float64(value)
	if converted >= 1<<64 || uint64(converted) != value {
		return 0, fmt.Errorf("value cannot be represented exactly as float64")
	}
	return converted, nil
}

func durationValue(raw any) (time.Duration, error) {
	switch value := raw.(type) {
	case string:
		parsed, err := time.ParseDuration(value)
		if err != nil {
			return 0, fmt.Errorf("invalid duration")
		}
		return parsed, nil
	case json.Number:
		return parseDurationNumber(value.String())
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return time.Duration(rv.Int()), nil
	case reflect.Float32, reflect.Float64:
		value := rv.Float()
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) {
			return 0, fmt.Errorf("value is not a whole number of nanoseconds")
		}
		if value < -1<<63 || value >= 1<<63 {
			return 0, fmt.Errorf("value out of range")
		}
		return time.Duration(int64(value)), nil
	}
	return 0, fmt.Errorf("cannot convert %T to duration", raw)
}

// parseDurationNumber parses an integer number of nanoseconds.
func parseDurationNumber(value string) (time.Duration, error) {
	base, digits := numberBase(value)
	parsed, err := strconv.ParseInt(digits, base, 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, fmt.Errorf("duration out of range")
		}
		return 0, fmt.Errorf("invalid duration")
	}
	return time.Duration(parsed), nil
}

func timeValue(raw any) (time.Time, error) {
	switch value := raw.(type) {
	case time.Time:
		return value, nil
	case string:
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid time")
		}
		return parsed, nil
	}
	return time.Time{}, fmt.Errorf("cannot convert %T to time", raw)
}

// sliceItems normalizes raw into a slice of element values. Comma-separated
// strings and JSON arrays are accepted for scalar elements; other composite
// elements are passed through for mapstructure.
func sliceItems(elem reflect.Type, raw any) ([]any, error) {
	if value, ok := raw.(string); ok {
		trimmed := strings.TrimSpace(value)
		if strings.HasPrefix(trimmed, "[") {
			var values []any
			if err := decodeJSON(trimmed, &values); err != nil {
				return nil, fmt.Errorf("invalid JSON array")
			}
			return values, nil
		}
		if !isConvertibleElement(elem) {
			return nil, errNotApplicable
		}
		parts, err := sliceFlagParts(elem, value)
		if err != nil {
			return nil, fmt.Errorf("invalid list")
		}
		values := make([]any, len(parts))
		for i, part := range parts {
			converted, err := convertElement(elem, part)
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", i, err)
			}
			values[i] = converted
		}
		return values, nil
	}

	rv := reflect.ValueOf(raw)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, fmt.Errorf("expected a list, got %T", raw)
	}
	values := make([]any, rv.Len())
	for i := range values {
		values[i] = rv.Index(i).Interface()
		if isConvertibleElement(elem) {
			converted, err := convertElement(elem, values[i])
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", i, err)
			}
			values[i] = converted
		}
	}
	return values, nil
}

// mapItems normalizes raw into a string-keyed map of value elements.
func mapItems(elem reflect.Type, raw any) (map[string]any, error) {
	if value, ok := raw.(string); ok {
		trimmed := strings.TrimSpace(value)
		if strings.HasPrefix(trimmed, "{") {
			var values map[string]any
			if err := decodeJSON(trimmed, &values); err != nil {
				return nil, fmt.Errorf("invalid JSON object")
			}
			return convertMapValues(elem, values)
		}
		if !isConvertibleElement(elem) {
			return nil, errNotApplicable
		}
		values, err := parseMapPairs(value)
		if err != nil {
			return nil, err
		}
		return convertMapValues(elem, values)
	}

	rv := reflect.ValueOf(raw)
	if rv.Kind() != reflect.Map {
		return nil, fmt.Errorf("expected a map, got %T", raw)
	}
	values := make(map[string]any, rv.Len())
	for _, key := range rv.MapKeys() {
		name, err := mapKeyString(key)
		if err != nil {
			return nil, err
		}
		values[name] = rv.MapIndex(key).Interface()
	}
	return convertMapValues(elem, values)
}

func convertMapValues(elem reflect.Type, values map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
		if isConvertibleElement(elem) {
			converted, err := convertElement(elem, value)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key, err)
			}
			out[key] = converted
		}
	}
	return out, nil
}

func convertElement(elem reflect.Type, raw any) (any, error) {
	if elem == timeType {
		return timeValue(raw)
	}
	value, err := convertScalarTo(elem, raw)
	if err != nil {
		return nil, err
	}
	return value.Interface(), nil
}

func isConvertibleElement(typ reflect.Type) bool {
	if typ == timeType || typ == durationType {
		return true
	}
	switch typ.Kind() {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func mapKeyString(key reflect.Value) (string, error) {
	if key.Kind() == reflect.String {
		return key.String(), nil
	}
	if key.CanInterface() {
		return fmt.Sprint(key.Interface()), nil
	}
	return "", fmt.Errorf("unsupported map key type %s", key.Type())
}

func parseMapPairs(value string) (map[string]any, error) {
	out := make(map[string]any)
	for pair := range strings.SplitSeq(value, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		key, val, ok := strings.Cut(pair, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, fmt.Errorf("expected key=value pairs or a JSON object")
		}
		out[key] = strings.TrimSpace(val)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("expected key=value pairs or a JSON object")
	}
	return out, nil
}

func decodeJSON(value string, out any) error {
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	if err := decoder.Decode(out); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return fmt.Errorf("trailing data after JSON value")
	}
	return nil
}
