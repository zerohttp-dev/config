package config

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type coverageInner struct {
	Value int
}

type coverageIgnoredField struct {
	Keep string
	Drop string `mapstructure:"-"`
}

type coverageSquashedInterface struct {
	Any any `mapstructure:",squash"`
}

type coverageUnexportedSquash struct {
	hidden *coverageInner `mapstructure:",squash"` //nolint:unused // inspected through reflect
}

type coverageSettingsChild struct {
	B int
}

type coverageSettingsSquashParent struct {
	coverageSettingsChild `mapstructure:",squash"`
}

type coverageSettingsNamedParent struct {
	Child coverageSettingsChild
}

func TestWeakSliceHookBranches(t *testing.T) {
	hook := stringToWeakSliceHookFunc(",").(func(reflect.Type, reflect.Type, any) (any, error))

	out, err := hook(reflect.TypeFor[int](), reflect.TypeFor[[]string](), 5)
	if err != nil || out != 5 {
		t.Fatalf("non-string source = %v, %v; want unchanged value", out, err)
	}
	out, err = hook(reflect.TypeFor[string](), reflect.TypeFor[string](), "a,b")
	if err != nil || out != "a,b" {
		t.Fatalf("non-slice target = %v, %v; want unchanged value", out, err)
	}
	out, err = hook(reflect.TypeFor[string](), reflect.TypeFor[[]string](), "")
	if err != nil {
		t.Fatalf("empty value error = %v", err)
	}
	if values, ok := out.([]string); !ok || len(values) != 0 {
		t.Fatalf("empty value = %#v, want empty []string", out)
	}
	out, err = hook(reflect.TypeFor[string](), reflect.TypeFor[[]string](), "a,b")
	if err != nil {
		t.Fatalf("split error = %v", err)
	}
	if values, ok := out.([]string); !ok || len(values) != 2 || values[0] != "a" || values[1] != "b" {
		t.Fatalf("split = %#v, want [a b]", out)
	}
}

func TestDecimalIntegerBranches(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		{"", false},
		{"+", false},
		{"-", false},
		{"123", true},
		{"+123", true},
		{"-123", true},
		{"12a", false},
	}
	for _, tt := range cases {
		if got := decimalInteger(tt.value); got != tt.want {
			t.Fatalf("decimalInteger(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestUintToFloatBranches(t *testing.T) {
	if got, err := uintToFloat(1, 32); err != nil || got != 1 {
		t.Fatalf("uintToFloat(1, 32) = %v, %v", got, err)
	}
	if _, err := uintToFloat(math.MaxUint64, 32); err == nil {
		t.Fatal("uintToFloat accepted MaxUint64 as float32")
	}
	if _, err := uintToFloat(math.MaxUint64, 64); err == nil {
		t.Fatal("uintToFloat accepted MaxUint64 as float64")
	}
}

func TestConvertElementTime(t *testing.T) {
	want := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	got, err := convertElement(timeType, want.Format(time.RFC3339))
	if err != nil {
		t.Fatalf("convertElement(time) error = %v", err)
	}
	if !got.(time.Time).Equal(want) {
		t.Fatalf("convertElement(time) = %v, want %v", got, want)
	}
	if _, err := convertElement(timeType, "bad"); err == nil {
		t.Fatal("convertElement accepted an invalid time")
	}
}

func TestConversionErrorBranches(t *testing.T) {
	if got, err := convertTo(reflect.TypeFor[string](), nil); err != nil || got != nil {
		t.Fatalf("convertTo(nil) = %v, %v", got, err)
	}
	if _, err := convertScalarTo(reflect.TypeFor[struct{}](), 1); err == nil {
		t.Fatal("convertScalarTo accepted a struct type")
	}
	if _, err := sliceItems(reflect.TypeFor[string](), "\"unterminated"); err == nil {
		t.Fatal("sliceItems accepted malformed CSV")
	}
	if _, err := sliceItems(reflect.TypeFor[int](), "[1,"); err == nil {
		t.Fatal("sliceItems accepted malformed JSON")
	}
}

func TestParseMapPairsBranches(t *testing.T) {
	got, err := parseMapPairs("a=1,,b=2")
	if err != nil || got["a"] != "1" || got["b"] != "2" {
		t.Fatalf("parseMapPairs(empty pair) = %v, %v", got, err)
	}
	if _, err := parseMapPairs(" , "); err == nil {
		t.Fatal("parseMapPairs accepted only empty pairs")
	}
	if _, err := parseMapPairs("noequals"); err == nil {
		t.Fatal("parseMapPairs accepted a pair without =")
	}
}

func TestFlagValueSetBranches(t *testing.T) {
	slice := newSliceFlagValue([]string{}, reflect.TypeFor[string](), "stringSlice")
	if err := slice.Set("\"unterminated"); err == nil {
		t.Fatal("slice Set accepted malformed CSV")
	}
	intSlice := newSliceFlagValue([]int{}, reflect.TypeFor[int](), "intSlice")
	if err := intSlice.Set("bad"); err == nil {
		t.Fatal("slice Set accepted an invalid element")
	}

	m := newMapFlagValue(map[string]int{}, reflect.TypeFor[int](), "stringToInt")
	if err := m.Set("missing"); err == nil {
		t.Fatal("map Set accepted a value without =")
	}
	if err := m.Set("a=bad"); err == nil {
		t.Fatal("map Set accepted an invalid value")
	}
	if err := m.Set(`"a=1,b=2`); err == nil {
		t.Fatal("map Set accepted malformed CSV")
	}
	if err := m.Set("x=1"); err != nil {
		t.Fatalf("map Set(x=1) error = %v", err)
	}
	if err := m.Set("y=2"); err != nil {
		t.Fatalf("map Set(y=2) error = %v", err)
	}
	if got := m.Get().(map[string]int); got["x"] != 1 || got["y"] != 2 {
		t.Fatalf("map Get = %v", got)
	}

	if parts, err := sliceFlagParts(reflect.TypeFor[bool](), ""); err != nil || parts != nil {
		t.Fatalf("sliceFlagParts(bool, empty) = %v, %v", parts, err)
	}
	if parts, err := mapFlagParts(`"a=1,b=2`); err == nil || parts != nil {
		t.Fatalf("mapFlagParts(malformed CSV) = %v, %v", parts, err)
	}
}

func TestFlagValueBuiltinKinds(t *testing.T) {
	l := New("app")
	l.fs.StringSlice("string-slice", nil, "")
	l.fs.BoolSlice("bool-slice", nil, "")
	l.fs.IntSlice("int-slice", nil, "")
	l.fs.Int32Slice("int32-slice", nil, "")
	l.fs.Int64Slice("int64-slice", nil, "")
	l.fs.UintSlice("uint-slice", nil, "")
	l.fs.Float32Slice("float32-slice", nil, "")
	l.fs.Float64Slice("float64-slice", nil, "")
	l.fs.DurationSlice("duration-slice", nil, "")
	l.fs.StringToString("string-map", nil, "")
	l.fs.StringToInt("int-map", nil, "")
	l.fs.StringToInt64("int64-map", nil, "")

	cases := []struct {
		flag string
		typ  reflect.Type
	}{
		{"string-slice", reflect.TypeFor[[]string]()},
		{"bool-slice", reflect.TypeFor[[]bool]()},
		{"int-slice", reflect.TypeFor[[]int]()},
		{"int32-slice", reflect.TypeFor[[]int32]()},
		{"int64-slice", reflect.TypeFor[[]int64]()},
		{"uint-slice", reflect.TypeFor[[]uint]()},
		{"float32-slice", reflect.TypeFor[[]float32]()},
		{"float64-slice", reflect.TypeFor[[]float64]()},
		{"duration-slice", reflect.TypeFor[[]time.Duration]()},
		{"string-map", reflect.TypeFor[map[string]string]()},
		{"int-map", reflect.TypeFor[map[string]int]()},
		{"int64-map", reflect.TypeFor[map[string]int64]()},
	}
	for _, tt := range cases {
		if _, err := l.flagValue(keySpec{flag: tt.flag, typ: tt.typ}); err != nil {
			t.Fatalf("flagValue(%s) error = %v", tt.flag, err)
		}
	}
	if _, err := l.flagValue(keySpec{flag: "struct-flag", typ: reflect.TypeFor[struct{}]()}); err == nil {
		t.Fatal("flagValue accepted an unsupported type")
	}
}

func TestRegisterHelperBranches(t *testing.T) {
	l := New("app")
	if err := l.registerScalar("unsupported", "unsupported", nil, "", reflect.TypeFor[struct{}](), true); err == nil {
		t.Fatal("registerScalar accepted a struct type")
	}

	l.fs.String("dup-slice", "", "")
	if err := l.registerSlice("dup-slice", "dup-slice", []string{}, "", reflect.TypeFor[[]string](), true); err == nil {
		t.Fatal("registerSlice accepted a duplicate flag")
	}
	l.shorthands["short-slice"] = "ab"
	if err := l.registerSlice("short-slice", "short-slice", []string{}, "", reflect.TypeFor[[]string](), true); err == nil {
		t.Fatal("registerSlice accepted an invalid shorthand")
	}
	if err := l.registerSlice("bad-slice", "bad-slice", []struct{}{}, "", reflect.TypeFor[[]struct{}](), true); err == nil {
		t.Fatal("registerSlice accepted an unsupported element")
	}

	durationMap := reflect.TypeFor[map[string]time.Duration]()
	if err := l.registerMap("duration-map-1", "duration-map", map[string]time.Duration{}, "", durationMap, true); err != nil {
		t.Fatalf("first registerMap(duration) error = %v", err)
	}
	if err := l.registerMap("duration-map-2", "duration-map", map[string]time.Duration{}, "", durationMap, true); err == nil {
		t.Fatal("registerMap accepted a duplicate duration map key")
	}
	l.fs.String("dup-map", "", "")
	if err := l.registerMap("dup-map", "dup-map-key", map[string]string{}, "", reflect.TypeFor[map[string]string](), true); err == nil {
		t.Fatal("registerMap accepted a duplicate flag")
	}
	l.shorthands["short-map"] = "ab"
	if err := l.registerMap("short-map", "short-map", map[string]string{}, "", reflect.TypeFor[map[string]string](), true); err == nil {
		t.Fatal("registerMap accepted an invalid shorthand")
	}
	if err := l.registerMap("bad-map", "bad-map", map[string]float64{}, "", reflect.TypeFor[map[string]float64](), true); err == nil {
		t.Fatal("registerMap accepted an unsupported value type")
	}
	if err := l.bind("missing-flag", "missing-flag", reflect.TypeFor[string](), "", true); err == nil {
		t.Fatal("bind accepted an unregistered flag")
	}
}

func TestLookupCollectionErrors(t *testing.T) {
	l := New("app")
	l.v.Set("list", "\"unterminated")
	if _, err := l.GetSlice[string]("list"); err == nil {
		t.Fatal("GetSlice accepted a malformed list")
	}
	l.v.Set("map", "noequals")
	if _, err := l.GetStringMap[int]("map"); err == nil {
		t.Fatal("GetStringMap accepted a malformed map")
	}
}

func TestIsRegisteredKeyUnderMapSpec(t *testing.T) {
	l := New("app")
	l.specs["parent-map"] = keySpec{typ: reflect.TypeFor[map[string]string]()}
	if !l.isRegisteredKey("parent-map.child") {
		t.Fatal("isRegisteredKey did not accept a child of a map spec")
	}
}

func TestRegisterSkipsIgnoredField(t *testing.T) {
	l := New("app")
	if err := l.Register(&coverageIgnoredField{}); err != nil {
		t.Fatalf("Register error = %v", err)
	}
	if l.fs.Lookup("drop") != nil {
		t.Fatal("Register created a flag for an ignored field")
	}
}

func TestDerefTypeValueNilPointer(t *testing.T) {
	typ := reflect.TypeFor[*coverageInner]()
	gotType, gotValue := derefTypeValue(typ, reflect.Zero(typ))
	if gotType != reflect.TypeFor[coverageInner]() {
		t.Fatalf("derefTypeValue type = %v", gotType)
	}
	if !gotValue.IsValid() || gotValue.Type() != reflect.TypeFor[coverageInner]() || !gotValue.IsZero() {
		t.Fatal("derefTypeValue did not return a zero struct value")
	}
}

func TestFieldFlagEmptyTag(t *testing.T) {
	field := reflect.StructField{Name: "Value", Tag: `flag:""`}
	name, usage, skip := fieldFlag(field, "db.password")
	if skip || name != "db-password" || usage != "" {
		t.Fatalf("fieldFlag = %q, %q, %v", name, usage, skip)
	}
}

func TestUnmarshalHelperBranches(t *testing.T) {
	if err := checkUnmarshalTargetType(reflect.TypeFor[map[coverageSquashedInterface]string](), map[reflect.Type]bool{}, false); err == nil {
		t.Fatal("checkUnmarshalTargetType accepted a squashed interface in a map key")
	}
	if err := checkUnmarshalTargetType(reflect.TypeFor[coverageUnexportedSquash](), map[reflect.Type]bool{}, false); err == nil {
		t.Fatal("checkUnmarshalTargetType accepted an unexported squashed pointer")
	}
}

func TestFieldValueAndDerefBranches(t *testing.T) {
	target := struct {
		Inner coverageInner
		Ptr   *coverageInner
		Num   int
	}{Inner: coverageInner{Value: 7}}

	if value := fieldValue(reflect.Value{}, []int{0}); value.IsValid() {
		t.Fatal("fieldValue(invalid) returned a valid value")
	}
	if value := fieldValue(reflect.ValueOf(target), []int{0, 0}); !value.IsValid() || value.Int() != 7 {
		t.Fatalf("fieldValue(inner) = %v", value)
	}
	if value := fieldValue(reflect.ValueOf(target), []int{1, 0}); value.IsValid() {
		t.Fatal("fieldValue(nil pointer) returned a valid value")
	}
	if value := fieldValue(reflect.ValueOf(target), []int{2, 0}); value.IsValid() {
		t.Fatal("fieldValue(int field) returned a valid value")
	}

	if value := derefValue(reflect.Value{}, reflect.TypeFor[coverageInner]()); value.Interface() != (coverageInner{}) {
		t.Fatalf("derefValue(invalid) = %v", value)
	}
	if value := derefValue(reflect.ValueOf((*coverageInner)(nil)), reflect.TypeFor[coverageInner]()); value.Interface() != (coverageInner{}) {
		t.Fatalf("derefValue(nil) = %v", value)
	}
	if value := derefValue(reflect.ValueOf(&coverageInner{Value: 3}), reflect.TypeFor[coverageInner]()); value.Interface().(coverageInner).Value != 3 {
		t.Fatalf("derefValue(pointer) = %v", value)
	}

	if hasValue(reflect.Value{}) {
		t.Fatal("hasValue(invalid) = true")
	}
	if hasValue(reflect.ValueOf((*coverageInner)(nil))) {
		t.Fatal("hasValue(nil pointer) = true")
	}
	if hasValue(reflect.Zero(reflect.TypeFor[any]())) {
		t.Fatal("hasValue(nil interface) = true")
	}
	if hasValue(reflect.ValueOf(coverageInner{})) {
		t.Fatal("hasValue(zero struct) = true")
	}
	if !hasValue(reflect.ValueOf(coverageInner{Value: 1})) {
		t.Fatal("hasValue(non-zero struct) = false")
	}
}

func TestStructHasSettingsBranches(t *testing.T) {
	path := map[reflect.Type]bool{}
	if structHasSettings(reflect.TypeFor[int](), map[string]any{"B": 1}, path) {
		t.Fatal("structHasSettings(int) = true")
	}
	if structHasSettings(timeType, map[string]any{}, path) {
		t.Fatal("structHasSettings(time.Time) = true")
	}
	path[timeType] = true
	if structHasSettings(timeType, map[string]any{}, path) {
		t.Fatal("structHasSettings(visited) = true")
	}
	delete(path, timeType)

	if structHasSettings(reflect.TypeFor[coverageSettingsSquashParent](), map[string]any{}, path) {
		t.Fatal("structHasSettings(empty squashed) = true")
	}
	if structHasSettings(reflect.TypeFor[coverageSettingsNamedParent](), map[string]any{}, path) {
		t.Fatal("structHasSettings(empty named) = true")
	}
	if !structHasSettings(reflect.TypeFor[coverageSettingsNamedParent](), map[string]any{"Child": map[string]any{"B": 1}}, path) {
		t.Fatal("structHasSettings(named child) = false")
	}
	if !structHasSettings(reflect.TypeFor[coverageSettingsChild](), map[string]any{"B": 1}, path) {
		t.Fatal("structHasSettings(flat field) = false")
	}
}

func TestAllocateSquashedEmbedsBranches(t *testing.T) {
	path := map[reflect.Type]bool{}
	allocateSquashedEmbeds(reflect.ValueOf((*coverageSettingsSquashParent)(nil)), nil, path)
	allocateSquashedEmbeds(reflect.ValueOf(time.Time{}), nil, path)
	target := struct{ N *int }{}
	allocateSquashedEmbeds(reflect.ValueOf(target), map[string]any{"N": map[string]any{"x": 1}}, path)
}

func TestCheckConfigFilePermissionsDirectoryAndStatError(t *testing.T) {
	if err := checkConfigFilePermissions(t.TempDir()); err != nil {
		t.Fatalf("directory check error = %v", err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows stat does not report ENOTDIR for files")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("data"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := checkConfigFilePermissions(filepath.Join(file, "child")); err == nil {
		t.Fatal("stat error was not reported")
	}
}
