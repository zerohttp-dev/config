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

type namedFloat float64

func TestGenericDefaults(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	mustBind(t, l, "str", "str", "default", "")
	mustBind(t, l, "bool", "bool", true, "")
	mustBind(t, l, "int", "int", 1, "")
	mustBind(t, l, "int8", "int8", int8(2), "")
	mustBind(t, l, "int16", "int16", int16(3), "")
	mustBind(t, l, "int32", "int32", int32(4), "")
	mustBind(t, l, "int64", "int64", int64(5), "")
	mustBind(t, l, "uint", "uint", uint(6), "")
	mustBind(t, l, "uint8", "uint8", uint8(7), "")
	mustBind(t, l, "uint16", "uint16", uint16(8), "")
	mustBind(t, l, "uint32", "uint32", uint32(9), "")
	mustBind(t, l, "uint64", "uint64", uint64(10), "")
	mustBind(t, l, "float32", "float32", float32(1.5), "")
	mustBind(t, l, "float64", "float64", float64(2.5), "")
	mustBind(t, l, "duration", "duration", time.Second, "")
	mustBindSlice(t, l, "strings", "strings", []string{"a"}, "")
	mustBindSlice(t, l, "bools", "bools", []bool{true}, "")
	mustBindSlice(t, l, "ints", "ints", []int{1}, "")
	mustBindSlice(t, l, "int32s", "int32s", []int32{2}, "")
	mustBindSlice(t, l, "int64s", "int64s", []int64{3}, "")
	mustBindSlice(t, l, "uints", "uints", []uint{4}, "")
	mustBindSlice(t, l, "float32s", "float32s", []float32{1.5}, "")
	mustBindSlice(t, l, "float64s", "float64s", []float64{2.5}, "")
	mustBindSlice(t, l, "durations", "durations", []time.Duration{time.Minute}, "")
	mustBindMap(t, l, "labels", "labels", map[string]string{"a": "b"}, "")
	mustBindMap(t, l, "counts", "counts", map[string]int{"x": 1}, "")
	mustBindMap(t, l, "big", "big", map[string]int64{"y": 2}, "")
	mustBindMap(t, l, "waits", "waits", map[string]time.Duration{"fast": time.Second}, "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGet[string](t, l, "str"); got != "default" {
		t.Errorf("str = %q", got)
	}
	if got := mustGet[bool](t, l, "bool"); !got {
		t.Error("bool = false")
	}
	if got := mustGet[int](t, l, "int"); got != 1 {
		t.Errorf("int = %d", got)
	}
	if got := mustGet[int8](t, l, "int8"); got != 2 {
		t.Errorf("int8 = %d", got)
	}
	if got := mustGet[int16](t, l, "int16"); got != 3 {
		t.Errorf("int16 = %d", got)
	}
	if got := mustGet[int32](t, l, "int32"); got != 4 {
		t.Errorf("int32 = %d", got)
	}
	if got := mustGet[int64](t, l, "int64"); got != 5 {
		t.Errorf("int64 = %d", got)
	}
	if got := mustGet[uint](t, l, "uint"); got != 6 {
		t.Errorf("uint = %d", got)
	}
	if got := mustGet[uint8](t, l, "uint8"); got != 7 {
		t.Errorf("uint8 = %d", got)
	}
	if got := mustGet[uint16](t, l, "uint16"); got != 8 {
		t.Errorf("uint16 = %d", got)
	}
	if got := mustGet[uint32](t, l, "uint32"); got != 9 {
		t.Errorf("uint32 = %d", got)
	}
	if got := mustGet[uint64](t, l, "uint64"); got != 10 {
		t.Errorf("uint64 = %d", got)
	}
	if got := mustGet[float32](t, l, "float32"); got != 1.5 {
		t.Errorf("float32 = %v", got)
	}
	if got := mustGet[float64](t, l, "float64"); got != 2.5 {
		t.Errorf("float64 = %v", got)
	}
	if got := mustGet[time.Duration](t, l, "duration"); got != time.Second {
		t.Errorf("duration = %v", got)
	}

	if got := mustGetSlice[string](t, l, "strings"); len(got) != 1 || got[0] != "a" {
		t.Errorf("strings = %v", got)
	}
	if got := mustGetSlice[bool](t, l, "bools"); len(got) != 1 || !got[0] {
		t.Errorf("bools = %v", got)
	}
	if got := mustGetSlice[int](t, l, "ints"); len(got) != 1 || got[0] != 1 {
		t.Errorf("ints = %v", got)
	}
	if got := mustGetSlice[int32](t, l, "int32s"); len(got) != 1 || got[0] != 2 {
		t.Errorf("int32s = %v", got)
	}
	if got := mustGetSlice[int64](t, l, "int64s"); len(got) != 1 || got[0] != 3 {
		t.Errorf("int64s = %v", got)
	}
	if got := mustGetSlice[uint](t, l, "uints"); len(got) != 1 || got[0] != 4 {
		t.Errorf("uints = %v", got)
	}
	if got := mustGetSlice[float32](t, l, "float32s"); len(got) != 1 || got[0] != 1.5 {
		t.Errorf("float32s = %v", got)
	}
	if got := mustGetSlice[float64](t, l, "float64s"); len(got) != 1 || got[0] != 2.5 {
		t.Errorf("float64s = %v", got)
	}
	if got := mustGetSlice[time.Duration](t, l, "durations"); len(got) != 1 || got[0] != time.Minute {
		t.Errorf("durations = %v", got)
	}

	if got := mustGetStringMap[string](t, l, "labels"); got["a"] != "b" {
		t.Errorf("labels = %v", got)
	}
	if got := mustGetStringMap[int](t, l, "counts"); got["x"] != 1 {
		t.Errorf("counts = %v", got)
	}
	if got := mustGetStringMap[int64](t, l, "big"); got["y"] != 2 {
		t.Errorf("big = %v", got)
	}
	if got := mustGetStringMap[time.Duration](t, l, "waits"); got["fast"] != time.Second {
		t.Errorf("waits = %v", got)
	}
}

func TestTypedUintMethods(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	mustBind(t, l, "uint", "uint", 3, "")
	mustBind(t, l, "uint64", "uint64", 4, "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGet[uint](t, l, "uint"); got != 3 {
		t.Errorf("GetUint = %d", got)
	}
	if got := mustGet[uint64](t, l, "uint64"); got != 4 {
		t.Errorf("GetUint64 = %d", got)
	}
}

func TestBindAndGet(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV_INT", "42")

	l := New("app", WithArgs(
		"--str", "flag-str",
		"--bool", "true",
		"--int", "-1",
		"--int8", "-2",
		"--int16", "-3",
		"--int32", "-4",
		"--int64", "-5",
		"--uint", "1",
		"--uint8", "2",
		"--uint16", "3",
		"--uint32", "4",
		"--uint64", "5",
		"--float32", "1.5",
		"--float64", "2.5",
		"--duration", "1s",
	))
	mustBind(t, l, "str", "str", "def", "")
	mustBind(t, l, "bool", "bool", false, "")
	mustBind(t, l, "int", "int", 0, "")
	mustBind(t, l, "int8", "int8", int8(0), "")
	mustBind(t, l, "int16", "int16", int16(0), "")
	mustBind(t, l, "int32", "int32", int32(0), "")
	mustBind(t, l, "int64", "int64", int64(0), "")
	mustBind(t, l, "uint", "uint", uint(0), "")
	mustBind(t, l, "uint8", "uint8", uint8(0), "")
	mustBind(t, l, "uint16", "uint16", uint16(0), "")
	mustBind(t, l, "uint32", "uint32", uint32(0), "")
	mustBind(t, l, "uint64", "uint64", uint64(0), "")
	mustBind(t, l, "float32", "float32", float32(0), "")
	mustBind(t, l, "float64", "float64", float64(0), "")
	mustBind(t, l, "duration", "duration", time.Duration(0), "")
	mustBind(t, l, "env-int", "env.int", 0, "")
	mustBind(t, l, "named-float", "named.float", namedFloat(0), "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGet[string](t, l, "str"); got != "flag-str" {
		t.Errorf("str = %q", got)
	}
	if got := mustGet[bool](t, l, "bool"); !got {
		t.Error("bool = false")
	}
	if got := mustGet[int](t, l, "int"); got != -1 {
		t.Errorf("int = %d", got)
	}
	if got := mustGet[int8](t, l, "int8"); got != -2 {
		t.Errorf("int8 = %d", got)
	}
	if got := mustGet[int16](t, l, "int16"); got != -3 {
		t.Errorf("int16 = %d", got)
	}
	if got := mustGet[int32](t, l, "int32"); got != -4 {
		t.Errorf("int32 = %d", got)
	}
	if got := mustGet[int64](t, l, "int64"); got != -5 {
		t.Errorf("int64 = %d", got)
	}
	if got := mustGet[uint](t, l, "uint"); got != 1 {
		t.Errorf("uint = %d", got)
	}
	if got := mustGet[uint8](t, l, "uint8"); got != 2 {
		t.Errorf("uint8 = %d", got)
	}
	if got := mustGet[uint16](t, l, "uint16"); got != 3 {
		t.Errorf("uint16 = %d", got)
	}
	if got := mustGet[uint32](t, l, "uint32"); got != 4 {
		t.Errorf("uint32 = %d", got)
	}
	if got := mustGet[uint64](t, l, "uint64"); got != 5 {
		t.Errorf("uint64 = %d", got)
	}
	if got := mustGet[float32](t, l, "float32"); got != 1.5 {
		t.Errorf("float32 = %v", got)
	}
	if got := mustGet[float64](t, l, "float64"); got != 2.5 {
		t.Errorf("float64 = %v", got)
	}
	if got := mustGet[time.Duration](t, l, "duration"); got != time.Second {
		t.Errorf("duration = %v", got)
	}
	if got := mustGet[int](t, l, "env.int"); got != 42 {
		t.Errorf("env.int = %d", got)
	}
	if got := mustGet[namedFloat](t, l, "named.float"); got != 0 {
		t.Errorf("named.float = %v", got)
	}
}

func TestGettersHonorEnvironmentForms(t *testing.T) {
	isolate(t)
	t.Setenv("APP_TAGS", "a,b")
	t.Setenv("APP_INTS", "1, 2")
	t.Setenv("APP_LABELS", "env=prod, tier=web")
	t.Setenv("APP_JSON_TAGS", `["x","y"]`)
	t.Setenv("APP_JSON_INTS", `[3,4]`)
	t.Setenv("APP_JSON_LABELS", `{"note":"a,b","n":2}`)

	l := New("app", WithArgs())
	mustBindSlice(t, l, "tags", "tags", []string(nil), "")
	mustBindSlice(t, l, "ints", "ints", []int(nil), "")
	mustBindMap(t, l, "labels", "labels", map[string]string(nil), "")
	mustBindSlice(t, l, "json-tags", "json_tags", []string(nil), "")
	mustBindSlice(t, l, "json-ints", "json_ints", []int(nil), "")
	mustBindMap(t, l, "json-labels", "json_labels", map[string]string(nil), "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	assertLists := func(t *testing.T, l *Loader) {
		t.Helper()
		if got := mustGetSlice[string](t, l, "tags"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("tags = %v", got)
		}
		if got := mustGetSlice[int](t, l, "ints"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
			t.Errorf("ints = %v", got)
		}
		if got := mustGetStringMap[string](t, l, "labels"); got["env"] != "prod" || got["tier"] != "web" {
			t.Errorf("labels = %v", got)
		}
		if got := mustGetSlice[string](t, l, "json_tags"); len(got) != 2 || got[0] != "x" || got[1] != "y" {
			t.Errorf("json_tags = %v", got)
		}
		if got := mustGetSlice[int](t, l, "json_ints"); len(got) != 2 || got[0] != 3 || got[1] != 4 {
			t.Errorf("json_ints = %v", got)
		}
		got := mustGetStringMap[string](t, l, "json_labels")
		if got["note"] != "a,b" || got["n"] != "2" {
			t.Errorf("json_labels = %v", got)
		}
	}

	assertLists(t, l)

	// Decoding a target must not change what the getters resolve.
	var cfg struct {
		Tags   []string          `mapstructure:"tags"`
		Ints   []int             `mapstructure:"ints"`
		Labels map[string]string `mapstructure:"labels"`
	}
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Tags) != 2 || cfg.Tags[0] != "a" || cfg.Tags[1] != "b" {
		t.Errorf("cfg.Tags = %v", cfg.Tags)
	}
	if len(cfg.Ints) != 2 || cfg.Ints[0] != 1 || cfg.Ints[1] != 2 {
		t.Errorf("cfg.Ints = %v", cfg.Ints)
	}
	if cfg.Labels["env"] != "prod" || cfg.Labels["tier"] != "web" {
		t.Errorf("cfg.Labels = %v", cfg.Labels)
	}
	assertLists(t, l)
}

func TestJSONTrailingDataRejected(t *testing.T) {
	t.Run("array", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_TAGS", `["trusted"] ["attacker"]`)
		l := New("app", WithArgs())
		mustBindSlice(t, l, "tags", "tags", []string(nil), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "invalid JSON array") {
			t.Fatalf("Load error = %v, want trailing data rejection", err)
		}
	})

	t.Run("object", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_LABELS", `{"a":"one"} {"a":"two"} trailing`)
		l := New("app", WithArgs())
		mustBindMap(t, l, "labels", "labels", map[string]string(nil), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "invalid JSON object") {
			t.Fatalf("Load error = %v, want trailing data rejection", err)
		}
	})

	t.Run("trailing whitespace", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_TAGS", " [\"a\", \"b\"] \n")
		l := New("app", WithArgs())
		mustBindSlice(t, l, "tags", "tags", []string(nil), "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetSlice[string](t, l, "tags"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("tags = %v, want [a b]", got)
		}
	})
}

func TestSliceSyntaxConsistent(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  []string
	}{
		{"empty element", "a,,b", []string{"a", "", "b"}},
		{"spaces", "a, b", []string{"a", "b"}},
		{"quoted comma", `"a,b",c`, []string{"a,b", "c"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("APP_TAGS", tc.value)

			envLoader := New("app", WithArgs())
			mustBindSlice(t, envLoader, "tags", "tags", []string(nil), "")
			if err := envLoader.Load(); err != nil {
				t.Fatalf("environment Load: %v", err)
			}
			envValue := mustGetSlice[string](t, envLoader, "tags")

			flagLoader := New("app", WithArgs("--tags", tc.value))
			mustBindSlice(t, flagLoader, "tags", "tags", []string(nil), "")
			if err := flagLoader.Load(); err != nil {
				t.Fatalf("flag Load: %v", err)
			}
			flagValue := mustGetSlice[string](t, flagLoader, "tags")

			if !reflect.DeepEqual(envValue, tc.want) {
				t.Errorf("environment value = %q, want %q", envValue, tc.want)
			}
			if !reflect.DeepEqual(flagValue, tc.want) {
				t.Errorf("flag value = %q, want %q", flagValue, tc.want)
			}
			if !reflect.DeepEqual(envValue, flagValue) {
				t.Errorf("environment value %q and flag value %q differ", envValue, flagValue)
			}
		})
	}
}

func TestNumericOverflow(t *testing.T) {
	t.Run("environment", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_SMALL", "300")
		l := New("app", WithArgs())
		mustBind(t, l, "small", "small", int8(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "small") ||
			!strings.Contains(err.Error(), "out of range") {
			t.Fatalf("Load error = %v, want int8 range error", err)
		}
	})

	t.Run("unsigned environment", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_SMALL", "256")
		l := New("app", WithArgs())
		mustBind(t, l, "small", "small", uint8(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "out of range") {
			t.Fatalf("Load error = %v, want uint8 range error", err)
		}
	})

	t.Run("flag", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--small", "300"))
		mustBind(t, l, "small", "small", int8(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "small") ||
			!strings.Contains(err.Error(), "invalid argument") {
			t.Fatalf("Load error = %v, want int8 flag rejection", err)
		}
	})

	t.Run("unsigned flag", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--small", "256"))
		mustBind(t, l, "small", "small", uint8(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "small") ||
			!strings.Contains(err.Error(), "invalid argument") {
			t.Fatalf("Load error = %v, want uint8 flag rejection", err)
		}
	})

	t.Run("file", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "small = 300\n")
		l := New("app", WithArgs())
		mustBind(t, l, "small", "small", int8(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "overflows int8") {
			t.Fatalf("Load error = %v, want int8 overflow error", err)
		}
	})

	t.Run("getter", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_BIG", "300")
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		if _, err := l.Get[int8]("big"); err == nil ||
			!strings.Contains(err.Error(), "out of range") {
			t.Fatalf("Get error = %v, want int8 range error", err)
		}
	})

	t.Run("slice element", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_SMALLS", "1,3000000000")
		l := New("app", WithArgs())
		mustBindSlice(t, l, "smalls", "smalls", []int32(nil), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "element 1") {
			t.Fatalf("Load error = %v, want slice element overflow", err)
		}
	})
}

func TestGetAndRawUnset(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())

	if _, err := l.Get[string]("missing"); !errors.Is(err, ErrNotSet) {
		t.Fatalf("Get error = %v, want ErrNotSet", err)
	}
	if _, err := l.GetSlice[string]("missing"); !errors.Is(err, ErrNotSet) {
		t.Fatalf("GetSlice error = %v, want ErrNotSet", err)
	}
	if _, err := l.GetStringMap[string]("missing"); !errors.Is(err, ErrNotSet) {
		t.Fatalf("GetStringMap error = %v, want ErrNotSet", err)
	}
	if raw, ok := l.Raw("missing"); ok || raw != nil {
		t.Fatalf("Raw = (%v, %v), want (nil, false)", raw, ok)
	}
}

type redactConfig struct {
	Attempts int           `mapstructure:"attempts"`
	Timeout  time.Duration `mapstructure:"timeout"`
	Enabled  bool          `mapstructure:"enabled"`
}

func TestConversionErrorsRedactValues(t *testing.T) {
	const secret = "postgres://admin:hunter2@db/prod" //nolint:gosec // test fixture, not a real credential

	t.Run("integer", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_ATTEMPTS", secret)
		l := New("app", WithArgs())
		if err := l.Register(&redactConfig{}); err != nil {
			t.Fatalf("Register: %v", err)
		}

		err := l.Load()
		if err == nil {
			t.Fatal("Load succeeded, want a conversion error")
		}
		if !strings.Contains(err.Error(), "attempts") || !strings.Contains(err.Error(), "invalid integer") {
			t.Fatalf("Load error = %v, want key and error class", err)
		}
		if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "hunter2") {
			t.Fatalf("Load error leaks the value: %v", err)
		}
	})

	t.Run("duration", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_TIMEOUT", secret)
		l := New("app", WithArgs())
		if err := l.Register(&redactConfig{}); err != nil {
			t.Fatalf("Register: %v", err)
		}

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "invalid duration") {
			t.Fatalf("Load error = %v, want invalid duration", err)
		}
		if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "hunter2") {
			t.Fatalf("Load error leaks the value: %v", err)
		}
	})

	t.Run("boolean", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_ENABLED", secret)
		l := New("app", WithArgs())
		if err := l.Register(&redactConfig{}); err != nil {
			t.Fatalf("Register: %v", err)
		}

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "invalid boolean") {
			t.Fatalf("Load error = %v, want invalid boolean", err)
		}
		if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "hunter2") {
			t.Fatalf("Load error leaks the value: %v", err)
		}
	})

	t.Run("time", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_WHEN", secret)
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var cfg struct {
			When time.Time `mapstructure:"when"`
		}
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "invalid time") {
			t.Fatalf("Unmarshal error = %v, want invalid time", err)
		}
		if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "hunter2") {
			t.Fatalf("Unmarshal error leaks the value: %v", err)
		}
	})

	t.Run("file value", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "attempts = \"hunter2\"\n")
		l := New("app", WithArgs())
		if err := l.Register(&redactConfig{}); err != nil {
			t.Fatalf("Register: %v", err)
		}

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "invalid integer") {
			t.Fatalf("Load error = %v, want invalid integer", err)
		}
		if strings.Contains(err.Error(), "hunter2") {
			t.Fatalf("Load error leaks the file value: %v", err)
		}
	})
}

func TestConversionNumericStrictness(t *testing.T) {
	cases := []struct {
		name    string
		typ     reflect.Type
		raw     any
		want    any
		wantErr string
	}{
		{name: "leading zero is decimal", typ: reflect.TypeFor[int](), raw: "0100", want: 100},
		{name: "leading zero with sign", typ: reflect.TypeFor[int](), raw: "-0100", want: -100},
		{name: "explicit hex", typ: reflect.TypeFor[int](), raw: "0x10", want: 16},
		{name: "explicit binary", typ: reflect.TypeFor[int](), raw: "0b101", want: 5},
		{name: "explicit octal", typ: reflect.TypeFor[int](), raw: "0o17", want: 15},
		{name: "underscores", typ: reflect.TypeFor[int](), raw: "1_000", want: 1000},
		{name: "uint64 overflow from number", typ: reflect.TypeFor[uint64](), raw: json.Number("18446744073709551616"), wantErr: "out of range"},
		{name: "uint64 two to the sixty-four", typ: reflect.TypeFor[uint64](), raw: math.Pow(2, 64), wantErr: "overflows uint64"},
		{name: "uint64 max", typ: reflect.TypeFor[uint64](), raw: json.Number("18446744073709551615"), want: uint64(math.MaxUint64)},
		{name: "int64 to float64 precision", typ: reflect.TypeFor[float64](), raw: int64(9007199254740993), wantErr: "represented exactly"},
		{name: "int32 to float32 precision", typ: reflect.TypeFor[float32](), raw: int32(16777217), wantErr: "represented exactly"},
		{name: "large int64 to float32 precision", typ: reflect.TypeFor[float32](), raw: int64(1<<53 + 1), wantErr: "represented exactly"},
		{name: "float32 native overflow", typ: reflect.TypeFor[float32](), raw: 3.5e38, wantErr: "out of range"},
		{name: "float32 native inexact", typ: reflect.TypeFor[float32](), raw: 16777217.0, wantErr: "represented exactly"},
		{name: "float32 native exact", typ: reflect.TypeFor[float32](), raw: 1.5, want: float32(1.5)},
		{name: "exact power of two to float64", typ: reflect.TypeFor[float64](), raw: int64(1 << 53), want: float64(1 << 53)},
		{name: "fractional duration", typ: reflect.TypeFor[time.Duration](), raw: 1.9, wantErr: "whole number"},
		{name: "integral duration", typ: reflect.TypeFor[time.Duration](), raw: 2.0, want: 2 * time.Nanosecond},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertTo(tt.typ, tt.raw)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("convertTo = %v, %v; want error containing %q", got, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("convertTo: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("convertTo = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestFlagNumberBase(t *testing.T) {
	t.Run("leading zero is decimal", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--port", "0100"))
		mustBind(t, l, "port", "port", 0, "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[int](t, l, "port"); got != 100 {
			t.Fatalf("port = %d, want 100", got)
		}
	})

	t.Run("shorthand leading zero is decimal", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("-p0100"), WithShorthand("port", "p"))
		mustBind(t, l, "port", "port", 0, "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[int](t, l, "port"); got != 100 {
			t.Fatalf("port = %d, want 100", got)
		}
	})

	t.Run("explicit octal prefix", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--mode", "0o100"))
		mustBind(t, l, "mode", "mode", 0, "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[int](t, l, "mode"); got != 64 {
			t.Fatalf("mode = %d, want 64", got)
		}
	})

	t.Run("unsigned leading zero is decimal", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--count", "0100"))
		mustBind(t, l, "count", "count", uint16(0), "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[uint16](t, l, "count"); got != 100 {
			t.Fatalf("count = %d, want 100", got)
		}
	})

	t.Run("flag set getter keeps working", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--port", "0100"))
		mustBind(t, l, "port", "port", 0, "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		got, err := l.FlagSet().GetInt("port")
		if err != nil {
			t.Fatalf("GetInt: %v", err)
		}
		if got != 100 {
			t.Fatalf("GetInt = %d, want 100", got)
		}
	})
}

func TestFloatPrecision(t *testing.T) {
	t.Run("environment float64 rejects inexact integer", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_BIGF", "9007199254740993")
		l := New("app", WithArgs())
		mustBind(t, l, "bigf", "bigf", float64(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float64") {
			t.Fatalf("Load error = %v, want float64 precision error", err)
		}
	})

	t.Run("environment float32 rejects inexact integer", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_SMALLF", "16777217")
		l := New("app", WithArgs())
		mustBind(t, l, "smallf", "smallf", float32(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float32") {
			t.Fatalf("Load error = %v, want float32 precision error", err)
		}
	})

	t.Run("flag float64 rejects inexact integer", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--bigf", "9007199254740993"))
		mustBind(t, l, "bigf", "bigf", float64(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float64") {
			t.Fatalf("Load error = %v, want float64 precision error", err)
		}
	})

	t.Run("flag float32 rejects inexact integer", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--smallf", "16777217"))
		mustBind(t, l, "smallf", "smallf", float32(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float32") {
			t.Fatalf("Load error = %v, want float32 precision error", err)
		}
	})

	t.Run("exact integers are accepted", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_BIGF", "9007199254740992")
		t.Setenv("APP_SMALLF", "16777216")
		l := New("app", WithArgs())
		mustBind(t, l, "bigf", "bigf", float64(0), "")
		mustBind(t, l, "smallf", "smallf", float32(0), "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[float64](t, l, "bigf"); got != 1<<53 {
			t.Fatalf("bigf = %v, want %v", got, float64(1<<53))
		}
		if got := mustGet[float32](t, l, "smallf"); got != 1<<24 {
			t.Fatalf("smallf = %v, want %v", got, float32(1<<24))
		}
	})

	t.Run("explicit radix integers are checked", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_HEXF", "0x20000000000001")
		l := New("app", WithArgs())
		mustBind(t, l, "hexf", "hexf", float64(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float64") {
			t.Fatalf("Load error = %v, want float64 precision error", err)
		}
	})

	t.Run("fractional values keep standard parsing", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_RATIO", "0.1")
		l := New("app", WithArgs())
		mustBind(t, l, "ratio", "ratio", float64(0), "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[float64](t, l, "ratio"); got != 0.1 {
			t.Fatalf("ratio = %v, want 0.1", got)
		}
	})

	t.Run("getter rejects inexact integer", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_BIGF", "9007199254740993")
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		_, err := l.Get[float64]("bigf")
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float64") {
			t.Fatalf("Get error = %v, want float64 precision error", err)
		}
	})
}

func TestFloat32NarrowingFromFile(t *testing.T) {
	t.Run("load rejects out of range", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "ratio = 3.5e38\n")
		l := New("app", WithArgs())
		mustBind(t, l, "ratio", "ratio", float32(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "out of range") {
			t.Fatalf("Load error = %v, want float32 range error", err)
		}
	})

	t.Run("load rejects inexact", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "ratio = 16777217.0\n")
		l := New("app", WithArgs())
		mustBind(t, l, "ratio", "ratio", float32(0), "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float32") {
			t.Fatalf("Load error = %v, want float32 precision error", err)
		}
	})

	t.Run("getter rejects inexact", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "ratio = 16777217.0\n")
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		_, err := l.Get[float32]("ratio")
		if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float32") {
			t.Fatalf("Get error = %v, want float32 precision error", err)
		}
	})

	t.Run("exact value is accepted", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "ratio = 1.5\n")
		l := New("app", WithArgs())
		mustBind(t, l, "ratio", "ratio", float32(0), "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[float32](t, l, "ratio"); got != 1.5 {
			t.Fatalf("ratio = %v, want 1.5", got)
		}
	})
}
