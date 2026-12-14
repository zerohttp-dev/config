package config

import (
	"strings"
	"testing"
	"time"
)

type (
	namedInt    int
	namedString string
)

func TestSliceFlagsAndGet(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs(
		"--strings", "a,b",
		"--bools", "true,false",
		"--ints", "1,2",
		"--int32s", "3,4",
		"--int64s", "5,6",
		"--uints", "7,8",
		"--float32s", "1.5,2.5",
		"--float64s", "3.5,4.5",
		"--durations", "1s,2m",
	))
	mustBindSlice(t, l, "strings", "strings", []string(nil), "")
	mustBindSlice(t, l, "bools", "bools", []bool(nil), "")
	mustBindSlice(t, l, "ints", "ints", []int(nil), "")
	mustBindSlice(t, l, "int32s", "int32s", []int32(nil), "")
	mustBindSlice(t, l, "int64s", "int64s", []int64(nil), "")
	mustBindSlice(t, l, "uints", "uints", []uint(nil), "")
	mustBindSlice(t, l, "float32s", "float32s", []float32(nil), "")
	mustBindSlice(t, l, "float64s", "float64s", []float64(nil), "")
	mustBindSlice(t, l, "durations", "durations", []time.Duration(nil), "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGetSlice[string](t, l, "strings"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("strings = %v", got)
	}
	if got := mustGetSlice[bool](t, l, "bools"); len(got) != 2 || !got[0] || got[1] {
		t.Errorf("bools = %v", got)
	}
	if got := mustGetSlice[int](t, l, "ints"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("ints = %v", got)
	}
	if got := mustGetSlice[int32](t, l, "int32s"); len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Errorf("int32s = %v", got)
	}
	if got := mustGetSlice[int64](t, l, "int64s"); len(got) != 2 || got[0] != 5 || got[1] != 6 {
		t.Errorf("int64s = %v", got)
	}
	if got := mustGetSlice[uint](t, l, "uints"); len(got) != 2 || got[0] != 7 || got[1] != 8 {
		t.Errorf("uints = %v", got)
	}
	if got := mustGetSlice[float32](t, l, "float32s"); len(got) != 2 || got[0] != 1.5 || got[1] != 2.5 {
		t.Errorf("float32s = %v", got)
	}
	if got := mustGetSlice[float64](t, l, "float64s"); len(got) != 2 || got[0] != 3.5 || got[1] != 4.5 {
		t.Errorf("float64s = %v", got)
	}
	if got := mustGetSlice[time.Duration](t, l, "durations"); len(got) != 2 ||
		got[0] != time.Second || got[1] != 2*time.Minute {
		t.Errorf("durations = %v", got)
	}
}

func TestSliceNamedTypes(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	mustBindSlice(t, l, "named-ints", "named.ints", []namedInt{1, 2}, "")
	mustBindSlice(t, l, "named-strings", "named.strings", []namedString{"a", "b"}, "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGetSlice[namedInt](t, l, "named.ints"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("named.ints = %v", got)
	}
	if got := mustGetSlice[namedString](t, l, "named.strings"); len(got) != 2 ||
		got[0] != "a" || got[1] != "b" {
		t.Errorf("named.strings = %v", got)
	}
}

func TestSliceFlagNumberBase(t *testing.T) {
	t.Run("int32 leading zero is decimal", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--i32s", "010"))
		mustBindSlice(t, l, "i32s", "i32s", []int32(nil), "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetSlice[int32](t, l, "i32s"); len(got) != 1 || got[0] != 10 {
			t.Fatalf("i32s = %v, want [10]", got)
		}
	})

	t.Run("int64 leading zero is decimal", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--i64s", "010"))
		mustBindSlice(t, l, "i64s", "i64s", []int64(nil), "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetSlice[int64](t, l, "i64s"); len(got) != 1 || got[0] != 10 {
			t.Fatalf("i64s = %v, want [10]", got)
		}
	})

	t.Run("uint leading zero is decimal", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--u", "010"))
		mustBindSlice(t, l, "u", "u", []uint(nil), "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetSlice[uint](t, l, "u"); len(got) != 1 || got[0] != 10 {
			t.Fatalf("u = %v, want [10]", got)
		}
	})

	t.Run("explicit radix is accepted", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("--ints", "0x10,0b101,0o17"))
		mustBindSlice(t, l, "ints", "ints", []int(nil), "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		got := mustGetSlice[int](t, l, "ints")
		if len(got) != 3 || got[0] != 16 || got[1] != 5 || got[2] != 15 {
			t.Fatalf("ints = %v, want [16 5 15]", got)
		}
	})
}

func TestMapFlagNumberBase(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs("--counts", "x=0x10", "--big-counts", "y=0o17"))
	mustBindMap(t, l, "counts", "counts", map[string]int(nil), "")
	mustBindMap(t, l, "big-counts", "big_counts", map[string]int64(nil), "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGetStringMap[int](t, l, "counts"); got["x"] != 16 {
		t.Fatalf("counts = %v, want x=16", got)
	}
	if got := mustGetStringMap[int64](t, l, "big_counts"); got["y"] != 15 {
		t.Fatalf("big_counts = %v, want y=15", got)
	}
}

func TestSliceFlagFloat32Precision(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs("--ratios", "16777217"))
	mustBindSlice(t, l, "ratios", "ratios", []float32(nil), "")

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float32") {
		t.Fatalf("Load error = %v, want float32 precision error", err)
	}
}

func TestSliceFlagFloat64Precision(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs("--ratios", "9007199254740993"))
	mustBindSlice(t, l, "ratios", "ratios", []float64(nil), "")

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "cannot be represented exactly as float64") {
		t.Fatalf("Load error = %v, want float64 precision error", err)
	}
}

func TestCollectionFlagRepeatedSet(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs(
		"--ints", "1,2",
		"--ints", "3",
		"--counts", "x=1",
		"--counts", "y=2",
	))
	mustBindSlice(t, l, "ints", "ints", []int{9}, "")
	mustBindMap(t, l, "counts", "counts", map[string]int{"def": 9}, "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGetSlice[int](t, l, "ints"); len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("ints = %v, want [1 2 3]", got)
	}
	got := mustGetStringMap[int](t, l, "counts")
	if len(got) != 2 || got["x"] != 1 || got["y"] != 2 {
		t.Errorf("counts = %v, want x=1 and y=2", got)
	}
	if _, ok := got["def"]; ok {
		t.Errorf("counts = %v, want the default replaced on the first set", got)
	}
}

func TestCollectionFlagDefaultsInHelp(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())
	mustBindSlice(t, l, "ints", "ints", []int{1, 2}, "")
	mustBindMap(t, l, "counts", "counts", map[string]int{"x": 1}, "")

	usages := l.FlagSet().FlagUsages()
	if !strings.Contains(usages, "default [1,2]") {
		t.Errorf("help does not show the slice default:\n%s", usages)
	}
	if !strings.Contains(usages, "default [x=1]") {
		t.Errorf("help does not show the map default:\n%s", usages)
	}
}

func TestStringMapFlagsAndGet(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs(
		"--labels", "a=b,c=d",
		"--counts", "x=1,y=2",
		"--big-counts", "z=3",
	))
	mustBindMap(t, l, "labels", "labels", map[string]string{"def": "value"}, "")
	mustBindMap(t, l, "counts", "counts", map[string]int{"def": 1}, "")
	mustBindMap(t, l, "big-counts", "big_counts", map[string]int64{"def": 1}, "")
	mustBindMap(t, l, "waits", "waits", map[string]time.Duration{"def": time.Second}, "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGetStringMap[string](t, l, "labels"); got["a"] != "b" || got["c"] != "d" {
		t.Errorf("labels = %v", got)
	}
	if got := mustGetStringMap[int](t, l, "counts"); got["x"] != 1 || got["y"] != 2 {
		t.Errorf("counts = %v", got)
	}
	if got := mustGetStringMap[int64](t, l, "big_counts"); got["z"] != 3 {
		t.Errorf("big_counts = %v", got)
	}
	if got := mustGetStringMap[time.Duration](t, l, "waits"); got["def"] != time.Second {
		t.Errorf("waits = %v", got)
	}
	if l.FlagSet().Lookup("waits") != nil {
		t.Error("flag --waits registered for a duration map")
	}
}
