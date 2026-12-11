package config

import "testing"

func mustGet[T Scalar](t *testing.T, l *Loader, key string) T {
	t.Helper()
	value, err := l.Get[T](key)
	if err != nil {
		t.Fatalf("Get[%T](%q): %v", value, key, err)
	}
	return value
}

func mustGetSlice[T SliceElement](t *testing.T, l *Loader, key string) []T {
	t.Helper()
	values, err := l.GetSlice[T](key)
	if err != nil {
		t.Fatalf("GetSlice[%T](%q): %v", values, key, err)
	}
	return values
}

func mustGetStringMap[T MapElement](t *testing.T, l *Loader, key string) map[string]T {
	t.Helper()
	values, err := l.GetStringMap[T](key)
	if err != nil {
		t.Fatalf("GetStringMap[%T](%q): %v", values, key, err)
	}
	return values
}

func mustBind[T Scalar](t *testing.T, l *Loader, flag, key string, def T, usage string) {
	t.Helper()
	if err := l.Bind(flag, key, def, usage); err != nil {
		t.Fatalf("Bind(%q, %q): %v", flag, key, err)
	}
}

func mustBindSlice[T SliceElement](t *testing.T, l *Loader, flag, key string, def []T, usage string) {
	t.Helper()
	if err := l.BindSlice(flag, key, def, usage); err != nil {
		t.Fatalf("BindSlice(%q, %q): %v", flag, key, err)
	}
}

func mustBindMap[T MapElement](t *testing.T, l *Loader, flag, key string, def map[string]T, usage string) {
	t.Helper()
	if err := l.BindMap(flag, key, def, usage); err != nil {
		t.Fatalf("BindMap(%q, %q): %v", flag, key, err)
	}
}
