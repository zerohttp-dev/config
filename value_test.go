package config

import (
	"errors"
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
