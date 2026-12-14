package config

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEmptyAppName(t *testing.T) {
	l := New("", WithArgs())
	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "application name must not be empty") {
		t.Fatalf("Load error = %v, want empty application name error", err)
	}
}

func TestEmptyEnvPrefix(t *testing.T) {
	isolate(t)
	t.Setenv("SERVER_ADDR", "env-addr")

	l := New("app", WithArgs(), WithEnvPrefix(""))
	mustBind(t, l, "addr", "server.addr", "", "listen address")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := l.EnvName("server.addr"); got != "SERVER_ADDR" {
		t.Errorf("EnvName = %q, want SERVER_ADDR", got)
	}
	if got := mustGet[string](t, l, "server.addr"); got != "env-addr" {
		t.Errorf("server.addr = %q, want env-addr", got)
	}
}

func TestRepeatedLoad(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs("--addr", "first"))
	mustBind(t, l, "addr", "server.addr", ":8080", "listen address")

	for i := range 2 {
		if err := l.Load(); err != nil {
			t.Fatalf("Load %d: %v", i, err)
		}
		if got := mustGet[string](t, l, "server.addr"); got != "first" {
			t.Fatalf("Load %d: server.addr = %q, want first", i, got)
		}
	}
}

func TestStrictConfigKeys(t *testing.T) {
	t.Run("unknown key", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "[server]\naddr = \":9090\"\nextra = true\n")

		l := New("app", WithArgs(), WithStrict())
		mustBind(t, l, "addr", "server.addr", ":8080", "listen address")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "server.extra") {
			t.Fatalf("Load error = %v, want unknown key error", err)
		}
	})

	t.Run("map entries", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "[labels]\nenv = \"prod\"\n")

		l := New("app", WithArgs(), WithStrict())
		mustBindMap(t, l, "labels", "labels", map[string]string{}, "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetStringMap[string](t, l, "labels"); got["env"] != "prod" {
			t.Errorf("labels = %v, want env=prod", got)
		}
	})

	t.Run("known keys", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "[server]\naddr = \":9090\"\n")

		l := New("app", WithArgs(), WithStrict())
		mustBind(t, l, "addr", "server.addr", ":8080", "listen address")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[string](t, l, "server.addr"); got != ":9090" {
			t.Errorf("server.addr = %q, want :9090", got)
		}
	})
}

func TestStrictAcceptsRegisteredFieldsWithoutFlags(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "password = \"file-password\"\napi_key = \"file-key\"\nno_flag = \"file-value\"\nname = \"ok\"\n\n[nested]\nvalue = \"file-nested\"\n")

	type cfg struct {
		Password string `mapstructure:"password" flag:"-"`
		APIKey   string `mapstructure:"api_key"`
		NoFlag   string `mapstructure:"no_flag" flag:"-"`
		Name     string `mapstructure:"name"`
		Nested   struct {
			Value string `mapstructure:"value"`
		} `mapstructure:"nested" flag:"-"`
	}
	c := cfg{
		Password: "default-password",
		APIKey:   "default-key",
		NoFlag:   "default-value",
		Name:     "default-name",
	}

	l := New("app", WithArgs(), WithStrict())
	if err := l.Register(&c); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for key, want := range map[string]string{
		"password":     "file-password",
		"api_key":      "file-key",
		"no_flag":      "file-value",
		"name":         "ok",
		"nested.value": "file-nested",
	} {
		if got := mustGet[string](t, l, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestStrictRejectsScalarShadow(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[server]\ntimeout = 30\n")

	type inner struct {
		Seconds int `mapstructure:"seconds"`
	}
	type cfg struct {
		Server struct {
			Timeout inner `mapstructure:"timeout"`
		} `mapstructure:"server"`
	}
	defaults := cfg{}
	defaults.Server.Timeout.Seconds = 5

	l := New("app", WithArgs(), WithStrict())
	if err := l.Register(&defaults); err != nil {
		t.Fatalf("Register: %v", err)
	}
	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "server.timeout") {
		t.Fatalf("Load error = %v, want scalar shadow rejection", err)
	}

	writeConfig(t, dir, "config.toml", "[server.timeout]\nseconds = 30\n")
	l = New("app", WithArgs(), WithStrict())
	if err := l.Register(&defaults); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load with table: %v", err)
	}
	if got := mustGet[int](t, l, "server.timeout.seconds"); got != 30 {
		t.Errorf("seconds = %d, want the config file value 30", got)
	}
}

func TestRequireConfigFile(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs(), WithRequireConfigFile())

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "no config file") {
			t.Fatalf("Load error = %v, want missing config file error", err)
		}
	})

	t.Run("present", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "# empty\n")

		l := New("app", WithArgs(), WithRequireConfigFile())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
	})
}

func TestWithConfigFile(t *testing.T) {
	t.Run("uses the explicit file", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "custom.toml", "[server]\naddr = \":7070\"\n")

		l := New("app", WithArgs(), WithConfigFile(path))
		mustBind(t, l, "addr", "server.addr", ":8080", "listen address")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[string](t, l, "server.addr"); got != ":7070" {
			t.Errorf("server.addr = %q, want :7070", got)
		}
		if got := l.ConfigPath(); got != path {
			t.Errorf("ConfigPath = %q, want %q", got, path)
		}
	})

	t.Run("flag wins", func(t *testing.T) {
		dir := isolate(t)
		optionPath := writeConfig(t, dir, "option.toml", "[server]\naddr = \":7070\"\n")
		flagPath := writeConfig(t, dir, "flag.toml", "[server]\naddr = \":9090\"\n")

		l := New("app", WithArgs("--config", flagPath), WithConfigFile(optionPath))
		mustBind(t, l, "addr", "server.addr", "", "")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[string](t, l, "server.addr"); got != ":9090" {
			t.Errorf("server.addr = %q, want :9090", got)
		}
	})
}

func TestConfigFilePermissionCheck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are synthesized on Windows")
	}

	t.Run("enabled by default", func(t *testing.T) {
		dir := isolate(t)
		// The invalid content proves the check runs before the file is read.
		path := writeConfig(t, dir, "config.toml", "addr = [\n")
		if err := os.Chmod(path, 0o644); err != nil { //nolint:gosec // deliberately insecure, the test asserts rejection
			t.Fatalf("chmod: %v", err)
		}

		l := New("app", WithArgs())
		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "group and other") {
			t.Fatalf("Load error = %v, want permission error checked before reading", err)
		}
		if strings.Contains(err.Error(), "read config file") {
			t.Fatalf("Load read the insecure file before checking it: %v", err)
		}
	})

	t.Run("secure", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "# empty\n")

		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
	})

	t.Run("explicitly disabled", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "config.toml", "[server]\naddr = \":9090\"\n")
		if err := os.Chmod(path, 0o644); err != nil { //nolint:gosec // deliberately insecure, the test asserts the opt-out
			t.Fatalf("chmod: %v", err)
		}

		l := New("app", WithArgs(), WithoutConfigFilePermissionCheck())
		mustBind(t, l, "addr", "server.addr", ":8080", "listen address")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[string](t, l, "server.addr"); got != ":9090" {
			t.Errorf("server.addr = %q, want :9090", got)
		}
	})
}

func TestConfigFileSearchPermissionError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are synthesized on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}

	dir := isolate(t)
	search := filepath.Join(dir, "search")
	if err := os.Mkdir(search, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeConfig(t, search, "config.toml", "addr = \"from-file\"\n")
	if err := os.Chmod(search, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(search, 0o700); err != nil { //nolint:gosec // restore the test directory permissions
			t.Errorf("restore search permissions: %v", err)
		}
	})

	l := New("app", WithArgs(), WithSearchPaths(search))
	mustBind(t, l, "addr", "addr", ":8080", "listen address")

	err := l.Load()
	if err == nil {
		t.Fatal("Load succeeded despite a permission error while searching for the config file")
	}
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Load error = %v, want a permission error", err)
	}
}

func TestConfigPathErrorRedactsCredentials(t *testing.T) {
	isolate(t)
	t.Setenv("APP_CONFIG", "postgres://admin:hunter2@db/prod")

	l := New("app", WithArgs())
	mustBind(t, l, "addr", "addr", ":8080", "listen address")

	err := l.Load()
	if err == nil {
		t.Fatal("Load succeeded with a DSN as the config path")
	}
	message := err.Error()
	if strings.Contains(message, "hunter2") || strings.Contains(message, "admin") {
		t.Fatalf("Load error leaks credentials: %v", err)
	}
	if !strings.Contains(message, "xxxxx") {
		t.Fatalf("Load error does not show the redacted path: %v", err)
	}
}

func TestConfigFilePermissionCheckRejectsACL(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS ACLs are inspected only on macOS")
	}

	dir := isolate(t)
	path := writeConfig(t, dir, "config.toml", "addr = \"from-file\"\n")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("mode = %#o, want 0600 so only the ACL grants other access", mode)
	}
	if out, err := exec.Command("chmod", "+a", "everyone allow read", path).CombinedOutput(); err != nil { //nolint:gosec // the path is a test fixture, not user input
		t.Skipf("chmod +a is not supported here: %v %s", err, out)
	}

	l := New("app", WithArgs("--config", path))
	mustBind(t, l, "addr", "addr", ":8080", "listen address")

	err = l.Load()
	if err == nil || !strings.Contains(err.Error(), "ACL entry") {
		t.Fatalf("Load error = %v, want an ACL rejection", err)
	}
}

func TestWithSearchPathAppends(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[server]\naddr = \":6060\"\n")

	l := New("app", WithArgs(), WithSearchPaths("/nonexistent"), WithSearchPath(dir))
	mustBind(t, l, "addr", "server.addr", ":8080", "listen address")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGet[string](t, l, "server.addr"); got != ":6060" {
		t.Errorf("server.addr = %q, want :6060", got)
	}
}

func TestShorthandFlags(t *testing.T) {
	t.Run("bind", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs("-a", ":9999"), WithShorthand("addr", "a"))
		mustBind(t, l, "addr", "server.addr", ":8080", "listen address")

		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGet[string](t, l, "server.addr"); got != ":9999" {
			t.Errorf("server.addr = %q, want :9999", got)
		}
	})

	t.Run("register", func(t *testing.T) {
		isolate(t)
		type cfg struct {
			Server struct {
				Addr string `mapstructure:"addr"`
			} `mapstructure:"server"`
		}
		c := cfg{}
		c.Server.Addr = ":8080"

		l := New("app", WithArgs("-a", ":9999"), WithShorthand("server-addr", "a"))
		if err := l.Register(&c); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if err := l.Unmarshal(&c); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if c.Server.Addr != ":9999" {
			t.Errorf("Server.Addr = %q, want :9999", c.Server.Addr)
		}
	})

	t.Run("duplicate", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs(), WithShorthand("addr", "a"), WithShorthand("port", "a"))
		mustBind(t, l, "addr", "server.addr", "", "")

		err := l.Bind("port", "server.port", 0, "")
		if err == nil || !strings.Contains(err.Error(), "already used") {
			t.Fatalf("Bind error = %v, want duplicate shorthand error", err)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs(), WithShorthand("addr", "ab"))

		err := l.Bind("addr", "server.addr", "", "")
		if err == nil || !strings.Contains(err.Error(), "single character") {
			t.Fatalf("Bind error = %v, want invalid shorthand error", err)
		}
	})
}

func TestExactFlagTypes(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())

	cases := []struct {
		name string
		typ  string
		bind func() error
	}{
		{"str", "string", func() error { return l.Bind("str", "str", "", "") }},
		{"boolean", "bool", func() error { return l.Bind("boolean", "boolean", false, "") }},
		{"i", "int", func() error { return l.Bind("i", "i", 0, "") }},
		{"i8", "int8", func() error { return l.Bind("i8", "i8", int8(0), "") }},
		{"i16", "int16", func() error { return l.Bind("i16", "i16", int16(0), "") }},
		{"i32", "int32", func() error { return l.Bind("i32", "i32", int32(0), "") }},
		{"i64", "int64", func() error { return l.Bind("i64", "i64", int64(0), "") }},
		{"u", "uint", func() error { return l.Bind("u", "u", uint(0), "") }},
		{"u8", "uint8", func() error { return l.Bind("u8", "u8", uint8(0), "") }},
		{"u16", "uint16", func() error { return l.Bind("u16", "u16", uint16(0), "") }},
		{"u32", "uint32", func() error { return l.Bind("u32", "u32", uint32(0), "") }},
		{"u64", "uint64", func() error { return l.Bind("u64", "u64", uint64(0), "") }},
		{"f32", "float32", func() error { return l.Bind("f32", "f32", float32(0), "") }},
		{"f64", "float64", func() error { return l.Bind("f64", "f64", float64(0), "") }},
	}

	for _, tc := range cases {
		if err := tc.bind(); err != nil {
			t.Fatalf("Bind(%s): %v", tc.name, err)
		}
		flag := l.FlagSet().Lookup(tc.name)
		if flag == nil {
			t.Fatalf("flag %s not registered", tc.name)
		}
		if got := flag.Value.Type(); got != tc.typ {
			t.Errorf("flag %s type = %q, want %q", tc.name, got, tc.typ)
		}
	}
}

func TestExactWidthFlagValues(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs(
		"--i8", "-12",
		"--i16", "1234",
		"--i32", "123456",
		"--u8", "200",
		"--u16", "60000",
		"--u32", "4000000000",
		"--f32", "1.5",
	))
	mustBind(t, l, "i8", "i8", int8(0), "")
	mustBind(t, l, "i16", "i16", int16(0), "")
	mustBind(t, l, "i32", "i32", int32(0), "")
	mustBind(t, l, "u8", "u8", uint8(0), "")
	mustBind(t, l, "u16", "u16", uint16(0), "")
	mustBind(t, l, "u32", "u32", uint32(0), "")
	mustBind(t, l, "f32", "f32", float32(0), "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGet[int8](t, l, "i8"); got != -12 {
		t.Errorf("i8 = %d, want -12", got)
	}
	if got := mustGet[int16](t, l, "i16"); got != 1234 {
		t.Errorf("i16 = %d, want 1234", got)
	}
	if got := mustGet[int32](t, l, "i32"); got != 123456 {
		t.Errorf("i32 = %d, want 123456", got)
	}
	if got := mustGet[uint8](t, l, "u8"); got != 200 {
		t.Errorf("u8 = %d, want 200", got)
	}
	if got := mustGet[uint16](t, l, "u16"); got != 60000 {
		t.Errorf("u16 = %d, want 60000", got)
	}
	if got := mustGet[uint32](t, l, "u32"); got != 4000000000 {
		t.Errorf("u32 = %d, want 4000000000", got)
	}
	if got := mustGet[float32](t, l, "f32"); got != 1.5 {
		t.Errorf("f32 = %v, want 1.5", got)
	}
}

func TestUntaggedFieldFlagName(t *testing.T) {
	isolate(t)
	type cfg struct {
		Server struct {
			Addr string
		}
	}
	c := cfg{}
	c.Server.Addr = ":8080"

	l := New("app", WithArgs())
	if err := l.Register(&c); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if l.FlagSet().Lookup("server-addr") == nil {
		t.Fatalf("--server-addr not registered\n%s", l.FlagSet().FlagUsages())
	}
	if l.FlagSet().Lookup("Server-Addr") != nil {
		t.Fatal("--Server-Addr should not be registered")
	}
}
