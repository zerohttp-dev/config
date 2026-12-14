package config

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestStringValueConversions(t *testing.T) {
	cases := []struct {
		raw  any
		want string
	}{
		{raw: "text", want: "text"},
		{raw: []byte("bytes"), want: "bytes"},
		{raw: json.Number("1.25"), want: "1.25"},
		{raw: true, want: "true"},
		{raw: int8(-3), want: "-3"},
		{raw: uint16(4), want: "4"},
		{raw: float64(1.5), want: "1.5"},
	}
	for _, tt := range cases {
		got, err := stringValue(tt.raw)
		if err != nil || got != tt.want {
			t.Fatalf("stringValue(%T) = %q, %v, want %q", tt.raw, got, err, tt.want)
		}
	}
	if _, err := stringValue(struct{}{}); err == nil {
		t.Fatal("stringValue accepted an unsupported type")
	}
}

func TestBoolValueConversions(t *testing.T) {
	trueCases := []any{"true", json.Number("1"), true, int64(2), uint64(1), float64(1.5)}
	for _, raw := range trueCases {
		got, err := boolValue(raw)
		if err != nil || !got {
			t.Fatalf("boolValue(%T) = %v, %v, want true", raw, got, err)
		}
	}
	falseCases := []any{"false", json.Number("0"), false, int64(0), uint64(0), float64(0)}
	for _, raw := range falseCases {
		got, err := boolValue(raw)
		if err != nil || got {
			t.Fatalf("boolValue(%T) = %v, %v, want false", raw, got, err)
		}
	}
	for _, raw := range []any{"bogus", json.Number("bad"), struct{}{}} {
		if _, err := boolValue(raw); err == nil {
			t.Fatalf("boolValue(%T) accepted an invalid value", raw)
		}
	}
}

func TestIntegerParsingBasesAndRanges(t *testing.T) {
	cases := []struct {
		value string
		want  int64
	}{
		{value: "0x10", want: 16},
		{value: "0X10", want: 16},
		{value: "0b11", want: 3},
		{value: "0o17", want: 15},
		{value: "1_000", want: 1000},
		{value: "+42", want: 42},
		{value: "-42", want: -42},
	}
	for _, tt := range cases {
		got, err := parseInt(tt.value, 64)
		if err != nil || got != tt.want {
			t.Fatalf("parseInt(%q) = %d, %v, want %d", tt.value, got, err, tt.want)
		}
	}
	if _, err := parseInt("999999999999999999999999999", 64); err == nil ||
		!strings.Contains(err.Error(), "out of range") {
		t.Fatalf("parseInt overflow error = %v, want out of range", err)
	}
	if _, err := parseInt("abc", 64); err == nil || !strings.Contains(err.Error(), "invalid integer") {
		t.Fatalf("parseInt invalid error = %v, want invalid integer", err)
	}

	unsigned := []struct {
		value string
		want  uint64
	}{
		{value: "0x10", want: 16},
		{value: "0b11", want: 3},
		{value: "0o17", want: 15},
		{value: "1_000", want: 1000},
	}
	for _, tt := range unsigned {
		got, err := parseUint(tt.value, 64)
		if err != nil || got != tt.want {
			t.Fatalf("parseUint(%q) = %d, %v, want %d", tt.value, got, err, tt.want)
		}
	}
	if _, err := parseUint("999999999999999999999999999", 64); err == nil ||
		!strings.Contains(err.Error(), "out of range") {
		t.Fatalf("parseUint overflow error = %v, want out of range", err)
	}
	if _, err := parseUint("abc", 64); err == nil {
		t.Fatal("parseUint accepted an invalid value")
	}
}

func TestIntValueConversions(t *testing.T) {
	cases := []struct {
		raw  any
		want int64
	}{
		{raw: "5", want: 5},
		{raw: json.Number("6"), want: 6},
		{raw: int64(7), want: 7},
		{raw: uint64(8), want: 8},
		{raw: float64(9), want: 9},
	}
	for _, tt := range cases {
		got, err := intValue(tt.raw, 64)
		if err != nil || got != tt.want {
			t.Fatalf("intValue(%T) = %d, %v, want %d", tt.raw, got, err, tt.want)
		}
	}
	errorCases := []any{
		uint64(math.MaxUint64),
		float64(1.5),
		math.NaN(),
		math.Inf(1),
		float64(1e300),
		struct{}{},
	}
	for _, raw := range errorCases {
		if _, err := intValue(raw, 64); err == nil {
			t.Fatalf("intValue(%T) accepted an invalid value", raw)
		}
	}
	if _, err := intValue(int64(200), 8); err == nil {
		t.Fatal("intValue accepted a value that overflows int8")
	}
}

func TestUintValueConversions(t *testing.T) {
	cases := []struct {
		raw  any
		want uint64
	}{
		{raw: "5", want: 5},
		{raw: json.Number("6"), want: 6},
		{raw: int64(7), want: 7},
		{raw: uint64(8), want: 8},
		{raw: float64(9), want: 9},
	}
	for _, tt := range cases {
		got, err := uintValue(tt.raw, 64)
		if err != nil || got != tt.want {
			t.Fatalf("uintValue(%T) = %d, %v, want %d", tt.raw, got, err, tt.want)
		}
	}
	errorCases := []any{
		"-1",
		int64(-1),
		float64(1.5),
		float64(-1),
		float64(1e30),
		struct{}{},
	}
	for _, raw := range errorCases {
		if _, err := uintValue(raw, 64); err == nil {
			t.Fatalf("uintValue(%T) accepted an invalid value", raw)
		}
	}
	if _, err := uintValue(uint64(300), 8); err == nil {
		t.Fatal("uintValue accepted a value that overflows uint8")
	}
}

func TestFloatValueConversions(t *testing.T) {
	cases := []struct {
		raw  any
		want float64
	}{
		{raw: "1.5", want: 1.5},
		{raw: "0x10", want: 16},
		{raw: "1e3", want: 1000},
		{raw: int64(3), want: 3},
		{raw: uint64(4), want: 4},
		{raw: float64(5.5), want: 5.5},
	}
	for _, tt := range cases {
		got, err := floatValue(tt.raw, 64)
		if err != nil || got != tt.want {
			t.Fatalf("floatValue(%T) = %v, %v, want %v", tt.raw, got, err, tt.want)
		}
	}
	errorCases := []any{
		"NaN",
		"Inf",
		"1e999",
		math.NaN(),
		math.Inf(1),
		struct{}{},
		int64(9007199254740993),
		uint64(1<<63 + 1),
	}
	for _, raw := range errorCases {
		if _, err := floatValue(raw, 64); err == nil {
			t.Fatalf("floatValue(%T) accepted a value that cannot round-trip", raw)
		}
	}
	if _, err := floatValue(1.1, 32); err == nil {
		t.Fatal("floatValue accepted a value that is not exact in float32")
	}
	if got, err := floatValue(float32(1.5), 32); err != nil || got != 1.5 {
		t.Fatalf("floatValue(float32) = %v, %v, want 1.5", got, err)
	}
}

func TestParseFloatIntegerBranches(t *testing.T) {
	if got, err := parseFloat("-0x10", 64); err != nil || got != -16 {
		t.Fatalf("parseFloat(-0x10) = %v, %v, want -16", got, err)
	}
	if got, err := parseFloat("+0b11", 64); err != nil || got != 3 {
		t.Fatalf("parseFloat(+0b11) = %v, %v, want 3", got, err)
	}
	if _, err := parseFloat("0xFFFFFFFFFFFFFFFF", 64); err == nil {
		t.Fatal("parseFloat accepted an unsigned integer that cannot be exact")
	}
	if _, err := parseFloat("abc", 64); err == nil {
		t.Fatal("parseFloat accepted a non-numeric value")
	}
	if _, err := parseFloatInteger(10, "999999999999999999999999999", 64); err == nil {
		t.Fatal("parseFloatInteger accepted an out-of-range integer")
	}
	if _, err := parseFloatInteger(10, "abc", 64); err == nil {
		t.Fatal("parseFloatInteger accepted invalid digits")
	}
}

func TestDurationValueConversions(t *testing.T) {
	if got, err := durationValue("1h"); err != nil || got != time.Hour {
		t.Fatalf("durationValue(1h) = %v, %v", got, err)
	}
	if got, err := durationValue(json.Number("1000000000")); err != nil || got != time.Second {
		t.Fatalf("durationValue(json) = %v, %v", got, err)
	}
	if got, err := durationValue(int64(5)); err != nil || got != 5 {
		t.Fatalf("durationValue(int) = %v, %v", got, err)
	}
	if got, err := durationValue(float64(2)); err != nil || got != 2 {
		t.Fatalf("durationValue(float) = %v, %v", got, err)
	}
	for _, raw := range []any{"bad", float64(1.5), math.Inf(1), float64(1e30), struct{}{}} {
		if _, err := durationValue(raw); err == nil {
			t.Fatalf("durationValue(%T) accepted an invalid value", raw)
		}
	}
	if got, err := parseDurationNumber("0x10"); err != nil || got != 16 {
		t.Fatalf("parseDurationNumber(0x10) = %v, %v", got, err)
	}
	if _, err := parseDurationNumber("999999999999999999999999999"); err == nil {
		t.Fatal("parseDurationNumber accepted an out-of-range value")
	}
	if _, err := parseDurationNumber("bad"); err == nil {
		t.Fatal("parseDurationNumber accepted invalid input")
	}
}

func TestTimeValueConversions(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	if got, err := timeValue(now); err != nil || !got.Equal(now) {
		t.Fatalf("timeValue(time.Time) = %v, %v", got, err)
	}
	if got, err := timeValue(now.Format(time.RFC3339)); err != nil || !got.Equal(now) {
		t.Fatalf("timeValue(string) = %v, %v", got, err)
	}
	if _, err := timeValue("not-a-time"); err == nil {
		t.Fatal("timeValue accepted an invalid time")
	}
	if _, err := timeValue(42); err == nil {
		t.Fatal("timeValue accepted a non-time value")
	}
}

func TestSliceAndMapConversionHelpers(t *testing.T) {
	values, err := sliceItems(reflect.TypeFor[string](), "a,b")
	if err != nil || len(values) != 2 || values[0] != "a" {
		t.Fatalf("sliceItems(string) = %v, %v", values, err)
	}
	values, err = sliceItems(reflect.TypeFor[int](), "[1,2]")
	if err != nil || len(values) != 2 {
		t.Fatalf("sliceItems(JSON) = %v, %v", values, err)
	}
	if _, err := sliceItems(reflect.TypeFor[struct{}](), "a,b"); !errors.Is(err, errNotApplicable) {
		t.Fatalf("sliceItems composite string error = %v, want errNotApplicable", err)
	}
	if _, err := sliceItems(reflect.TypeFor[string](), 5); err == nil {
		t.Fatal("sliceItems accepted a non-list")
	}

	got, err := mapItems(reflect.TypeFor[int](), "a=1,b=2")
	if err != nil || got["a"] != 1 {
		t.Fatalf("mapItems(pairs) = %v, %v", got, err)
	}
	got, err = mapItems(reflect.TypeFor[int](), `{"a":"1"}`)
	if err != nil || got["a"] != 1 {
		t.Fatalf("mapItems(JSON) = %v, %v", got, err)
	}
	if _, err := mapItems(reflect.TypeFor[struct{}](), "a=1"); !errors.Is(err, errNotApplicable) {
		t.Fatalf("mapItems composite string error = %v, want errNotApplicable", err)
	}
	if _, err := mapItems(reflect.TypeFor[int](), 5); err == nil {
		t.Fatal("mapItems accepted a non-map")
	}
	got, err = mapItems(reflect.TypeFor[string](), map[int]string{1: "one"})
	if err != nil || got["1"] != "one" {
		t.Fatalf("mapItems(int-keyed map) = %v, %v", got, err)
	}
	if _, err := convertMapValues(reflect.TypeFor[int](), map[string]any{"a": "bad"}); err == nil {
		t.Fatal("convertMapValues accepted an invalid element")
	}
}

func TestFlagPartHelpers(t *testing.T) {
	if parts, err := sliceFlagParts(reflect.TypeFor[string](), ""); err != nil || len(parts) != 0 {
		t.Fatalf("sliceFlagParts(empty string) = %v, %v", parts, err)
	}
	parts, err := sliceFlagParts(reflect.TypeFor[bool](), `"true", 'false'`)
	if err != nil || len(parts) != 2 || parts[0] != "true" || parts[1] != "false" {
		t.Fatalf("sliceFlagParts(bool) = %v, %v", parts, err)
	}
	parts, err = sliceFlagParts(reflect.TypeFor[int](), "1, 2 ,3")
	if err != nil || len(parts) != 3 || parts[1] != "2" {
		t.Fatalf("sliceFlagParts(int) = %v, %v", parts, err)
	}

	if _, err := mapFlagParts("missing"); err == nil {
		t.Fatal("mapFlagParts accepted a pair without =")
	}
	parts, err = mapFlagParts(`"a=1"`)
	if err != nil || len(parts) != 1 || parts[0] != "a=1" {
		t.Fatalf("mapFlagParts(single) = %v, %v", parts, err)
	}
	parts, err = mapFlagParts(`"a=1","b=2"`)
	if err != nil || len(parts) != 2 {
		t.Fatalf("mapFlagParts(CSV) = %v, %v", parts, err)
	}

	if got := flagElementString(reflect.ValueOf(struct{ A int }{A: 1})); got != "{1}" {
		t.Fatalf("flagElementString(struct) = %q, want {1}", got)
	}
}

func TestConfigHelperBranches(t *testing.T) {
	if isTableValue(nil) {
		t.Fatal("isTableValue(nil) = true")
	}
	if !isTableValue(map[string]any{}) {
		t.Fatal("isTableValue(map) = false")
	}
	if isTableValue(struct{}{}) {
		t.Fatal("isTableValue(struct) = true")
	}

	if got := normalizeConfigType("  YML  "); got != "yaml" {
		t.Fatalf("normalizeConfigType(YML) = %q", got)
	}
	if got := normalizeConfigType("JSON"); got != "json" {
		t.Fatalf("normalizeConfigType(JSON) = %q", got)
	}

	l := New("app", WithArgs(), WithConfigFilePermissionCheck())
	if !l.checkConfigPermissions {
		t.Fatal("WithConfigFilePermissionCheck did not enable the check")
	}

	original := errors.New("original")
	wrapped := &redactedError{err: original, message: "redacted"}
	if !errors.Is(wrapped, original) {
		t.Fatal("redactedError does not unwrap to the original error")
	}
}
