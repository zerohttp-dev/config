package config

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

type testServerConfig struct {
	Addr              string `mapstructure:"addr"`
	TrustProxyHeaders bool   `mapstructure:"trust_proxy_headers"`
}

type testAuthConfig struct {
	JWTSecret string `mapstructure:"jwt_secret"`
}

type testTracerConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	ServiceName string `mapstructure:"service_name"`
}

type testRouteConfig struct {
	Name string `mapstructure:"name"`
	Path string `mapstructure:"path"`
}

type testEmbedded struct {
	Region string `mapstructure:"region"`
}

type testConfig struct {
	testEmbedded
	Server   testServerConfig  `mapstructure:"server"`
	Auth     testAuthConfig    `mapstructure:"auth"`
	Tracer   testTracerConfig  `mapstructure:"tracer"`
	Routes   []testRouteConfig `mapstructure:"routes"`
	Ignored  string            `mapstructure:"-"`
	Untagged string            `mapstructure:",omitempty"`
	Ptr      *int              `mapstructure:"ptr"`
	hidden   string
}

func TestUnmarshalSquashesAnonymousEmbeddedStruct(t *testing.T) {
	type EmbeddedRegion struct {
		Region string `mapstructure:"region"`
	}
	type embeddedConfig struct {
		EmbeddedRegion
	}

	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `region = "file-region"`)
	t.Setenv("APP_REGION", "env-region")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	cfg := embeddedConfig{}
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Region != "env-region" {
		t.Fatalf("Region = %q, want the environment value", cfg.Region)
	}
}

type UnmarshalPointerEmbed struct {
	Enabled bool   `mapstructure:"enabled"`
	Secret  string `mapstructure:"secret"`
	Ignored string `mapstructure:"-"`
	hidden  string
}

type UnmarshalPointerEmbedChildConfig struct {
	Port int `mapstructure:"port"`
}

type UnmarshalPointerEmbedChild struct {
	Child *UnmarshalPointerEmbedChildConfig `mapstructure:"child"`
}

type UnmarshalValueEmbed struct {
	Flag bool `mapstructure:"flag"`
}

type UnmarshalPointerEmbedWithValue struct {
	UnmarshalValueEmbed
}

type unmarshalPointerEmbedConfig struct {
	*UnmarshalPointerEmbed
}

type UnmarshalPointerEmbedMiddle struct {
	Region string `mapstructure:"region"`
	*UnmarshalPointerEmbed
}

type unmarshalNestedPointerEmbedConfig struct {
	Server *UnmarshalPointerEmbedMiddle `mapstructure:"server"`
}

type unmarshalUnconfiguredPointerConfig struct {
	Server *UnmarshalPointerEmbedMiddle `mapstructure:"server"`
	Other  string                       `mapstructure:"other"`
}

func TestUnmarshalAllocatesNilAnonymousPointerEmbed(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENABLED", "true")
	t.Setenv("APP_SECRET", "s3cr3t-from-env")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg unmarshalPointerEmbedConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.UnmarshalPointerEmbed == nil {
		t.Fatal("Unmarshal left the anonymous pointer embed nil")
	}
	if !cfg.Enabled || cfg.Secret != "s3cr3t-from-env" {
		t.Fatalf("decoded enabled=%v secret=%q, want true and the environment value", cfg.Enabled, cfg.Secret)
	}
	cfg.hidden = "preserved"
	if cfg.hidden != "preserved" {
		t.Fatal("unexported field is not addressable after allocation")
	}
}

type unmarshalChildPointerEmbedConfig struct {
	*UnmarshalPointerEmbedChild
}

type unmarshalValueInsidePointerConfig struct {
	*UnmarshalPointerEmbedWithValue
}

func TestUnmarshalAllocatesPointerEmbedForNamedChildSettings(t *testing.T) {
	isolate(t)
	t.Setenv("APP_CHILD_PORT", "8080")

	l := New("app", WithArgs())
	if err := l.Bind("child-port", "child.port", 0, ""); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg unmarshalChildPointerEmbedConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.UnmarshalPointerEmbedChild == nil || cfg.Child == nil {
		t.Fatal("Unmarshal left a pointer embed or its named child section nil")
	}
	if cfg.Child.Port != 8080 {
		t.Fatalf("Child.Port = %d, want 8080", cfg.Child.Port)
	}
}

func TestUnmarshalAllocatesPointerEmbedWithSquashedValue(t *testing.T) {
	isolate(t)
	t.Setenv("APP_FLAG", "true")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg unmarshalValueInsidePointerConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.UnmarshalPointerEmbedWithValue == nil {
		t.Fatal("Unmarshal left the pointer embed nil")
	}
	if !cfg.Flag {
		t.Fatal("Unmarshal lost the value of the squashed struct inside the pointer embed")
	}
}

func TestUnmarshalAllocatesNestedAnonymousPointerEmbed(t *testing.T) {
	isolate(t)
	t.Setenv("APP_SERVER_REGION", "eu")

	l := New("app", WithArgs())
	if err := l.Bind("server-region", "server.region", "", ""); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg unmarshalNestedPointerEmbedConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Server == nil {
		t.Fatal("Unmarshal left the nested pointer section nil")
	}
	if cfg.Server.Region != "eu" {
		t.Fatalf("Region = %q, want eu", cfg.Server.Region)
	}
	if cfg.Server.UnmarshalPointerEmbed != nil {
		t.Fatalf("Unmarshal allocated an embed with no effective values: %+v", cfg.Server.UnmarshalPointerEmbed)
	}
	// The bound key is reported by Get; Unmarshal must agree.
	got, err := l.Get[string]("server.region")
	if err != nil || got != "eu" {
		t.Fatalf("Get(server.region) = %q, %v, want eu", got, err)
	}
}

func TestUnmarshalLeavesUnconfiguredPointerSectionNil(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg unmarshalUnconfiguredPointerConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Server != nil {
		t.Fatalf("Unmarshal allocated an unconfigured pointer section: %+v", cfg.Server)
	}
}

type unmarshalSlicePointerEmbedConfig struct {
	Servers []UnmarshalPointerEmbedMiddle `mapstructure:"servers"`
}

func TestUnmarshalRejectsPointerEmbedInSliceElement(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg unmarshalSlicePointerEmbedConfig
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "anonymous pointer embed") {
		t.Fatalf("Unmarshal error = %v, want anonymous pointer embed error", err)
	}
}

func TestUnmarshalRejectsUnexportedSquashPointer(t *testing.T) {
	type embed struct {
		Addr string `mapstructure:"addr"`
	}
	type cfg struct {
		*embed `mapstructure:",squash"`
	}

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	err := l.Unmarshal(&cfg{})
	if err == nil || !strings.Contains(err.Error(), "unexported squashed pointer") {
		t.Fatalf("Unmarshal error = %v, want an unexported pointer rejection", err)
	}
}

func TestUnmarshalAllocatesExportedSquashPointer(t *testing.T) {
	type Embed struct {
		Region string `mapstructure:"region"`
	}
	type cfg struct {
		*Embed `mapstructure:",squash"`
	}

	isolate(t)
	t.Setenv("APP_REGION", "env-region")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var target cfg
	if err := l.Unmarshal(&target); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if target.Embed == nil {
		t.Fatal("Embed = nil, want an allocated embedded pointer")
	}
	if target.Region != "env-region" {
		t.Errorf("Region = %q, want env-region", target.Region)
	}
}

func TestUnmarshalBindsEnvironmentWithoutDefaults(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:1111"

[[routes]]
name = "users"
path = "/users"
`)
	t.Setenv("APP_AUTH_JWT_SECRET", "env-secret")
	t.Setenv("APP_SERVER_TRUST_PROXY_HEADERS", "true")
	t.Setenv("APP_TRACER_SERVICE_NAME", "env-service")

	l := New("app", WithArgs())
	mustBind(t, l, "addr", "server.addr", ":8080", "HTTP listen address")
	mustBind(t, l, "tracer-enabled", "tracer.enabled", false, "enable tracing")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	cfg := testConfig{hidden: "keep"}
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if cfg.hidden != "keep" {
		t.Errorf("hidden = %q, want untouched", cfg.hidden)
	}
	if cfg.Server.Addr != "127.0.0.1:1111" {
		t.Errorf("Server.Addr = %q", cfg.Server.Addr)
	}
	if !cfg.Server.TrustProxyHeaders {
		t.Error("TrustProxyHeaders = false, want env value true")
	}
	if cfg.Auth.JWTSecret != "env-secret" {
		t.Errorf("JWTSecret = %q, want env value", cfg.Auth.JWTSecret)
	}
	if cfg.Tracer.Enabled {
		t.Error("Tracer.Enabled = true, want default false")
	}
	if cfg.Tracer.ServiceName != "env-service" {
		t.Errorf("Tracer.ServiceName = %q, want env value", cfg.Tracer.ServiceName)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Name != "users" || cfg.Routes[0].Path != "/users" {
		t.Errorf("Routes = %+v", cfg.Routes)
	}
}

func TestUnmarshalUsesFlagDefault(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	mustBind(t, l, "tracer-service-name", "tracer.service_name", "default-service", "service name")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg testConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Tracer.ServiceName != "default-service" {
		t.Errorf("ServiceName = %q, want flag default", cfg.Tracer.ServiceName)
	}
}

func TestUnmarshalFlagOverridesEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_TRACER_SERVICE_NAME", "env-service")

	l := New("app", WithArgs("--tracer-service-name", "flag-service"))
	mustBind(t, l, "tracer-service-name", "tracer.service_name", "default-service", "service name")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg testConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Tracer.ServiceName != "flag-service" {
		t.Errorf("ServiceName = %q, want flag value", cfg.Tracer.ServiceName)
	}
}

type squashedConfig struct {
	Addr string `mapstructure:"addr"`
}

type squashOuter struct {
	Server squashedConfig `mapstructure:",squash"`
}

func TestUnmarshalSquash(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ADDR", "127.0.0.1:7777")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg squashOuter
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Server.Addr != "127.0.0.1:7777" {
		t.Errorf("Addr = %q, want squashed env value", cfg.Server.Addr)
	}
}

type sliceEnvConfig struct {
	Cache struct {
		Vary []string `mapstructure:"vary"`
	} `mapstructure:"cache"`
	Numbers []int `mapstructure:"numbers"`
}

func TestUnmarshalBindsStringSliceEnvironment(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[cache]\nvary = [\"file-a\", \"file-b\"]\n")
	t.Setenv("APP_CACHE_VARY", "Accept-Encoding, Accept-Language")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg sliceEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Cache.Vary) != 2 ||
		cfg.Cache.Vary[0] != "Accept-Encoding" ||
		cfg.Cache.Vary[1] != "Accept-Language" {
		t.Errorf("Vary = %v, want environment values", cfg.Cache.Vary)
	}
}

func TestUnmarshalSliceFlagOverridesEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_CACHE_VARY", "env-a,env-b")

	l := New("app", WithArgs("--vary", "flag-a,flag-b"))
	mustBindSlice(t, l, "vary", "cache.vary", []string(nil), "vary headers")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg sliceEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Cache.Vary) != 2 || cfg.Cache.Vary[0] != "flag-a" || cfg.Cache.Vary[1] != "flag-b" {
		t.Errorf("Vary = %v, want flag values", cfg.Cache.Vary)
	}
}

func TestUnmarshalBindsNonStringSliceEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_NUMBERS", "1,2")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg sliceEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Numbers) != 2 || cfg.Numbers[0] != 1 || cfg.Numbers[1] != 2 {
		t.Errorf("Numbers = %v, want environment values", cfg.Numbers)
	}
}

type collectionEnvConfig struct {
	Ints      []int                    `mapstructure:"ints"`
	Floats    []float64                `mapstructure:"floats"`
	Bools     []bool                   `mapstructure:"bools"`
	Durations []time.Duration          `mapstructure:"durations"`
	Labels    map[string]string        `mapstructure:"labels"`
	Counts    map[string]int           `mapstructure:"counts"`
	Waits     map[string]time.Duration `mapstructure:"waits"`
	Routes    []testRouteConfig        `mapstructure:"routes"`
	Groups    map[string][]string      `mapstructure:"groups"`
}

func TestUnmarshalBindsCollectionEnvironment(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "ints = [9]\n\n[labels]\nfile = \"value\"\n")
	t.Setenv("APP_INTS", "1, 2")
	t.Setenv("APP_FLOATS", "1.5, 2.5")
	t.Setenv("APP_BOOLS", "true, false")
	t.Setenv("APP_DURATIONS", "1s, 2m")
	t.Setenv("APP_LABELS", "env=prod, tier=web")
	t.Setenv("APP_COUNTS", "x=1, y=2")
	t.Setenv("APP_WAITS", "fast=1s, slow=2m")
	t.Setenv("APP_ROUTES", "ignored")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if len(cfg.Ints) != 2 || cfg.Ints[0] != 1 || cfg.Ints[1] != 2 {
		t.Errorf("Ints = %v, want environment values", cfg.Ints)
	}
	if len(cfg.Floats) != 2 || cfg.Floats[0] != 1.5 || cfg.Floats[1] != 2.5 {
		t.Errorf("Floats = %v, want environment values", cfg.Floats)
	}
	if len(cfg.Bools) != 2 || !cfg.Bools[0] || cfg.Bools[1] {
		t.Errorf("Bools = %v, want environment values", cfg.Bools)
	}
	if len(cfg.Durations) != 2 || cfg.Durations[0] != time.Second || cfg.Durations[1] != 2*time.Minute {
		t.Errorf("Durations = %v, want environment values", cfg.Durations)
	}
	if cfg.Labels["env"] != "prod" || cfg.Labels["tier"] != "web" {
		t.Errorf("Labels = %v, want environment values", cfg.Labels)
	}
	if cfg.Counts["x"] != 1 || cfg.Counts["y"] != 2 {
		t.Errorf("Counts = %v, want environment values", cfg.Counts)
	}
	if cfg.Waits["fast"] != time.Second || cfg.Waits["slow"] != 2*time.Minute {
		t.Errorf("Waits = %v, want environment values", cfg.Waits)
	}
	if len(cfg.Routes) != 0 {
		t.Errorf("Routes = %v, want struct slices left alone", cfg.Routes)
	}
}

func TestUnmarshalBindsJSONCollectionEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_INTS", "[3, 4]")
	t.Setenv("APP_LABELS", `{"note":"a,b"}`)
	t.Setenv("APP_COUNTS", `{"x":5}`)
	t.Setenv("APP_ROUTES", `[{"name":"users","path":"/users"}]`)
	t.Setenv("APP_GROUPS", `{"admins":["alice","bob"]}`)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Ints) != 2 || cfg.Ints[0] != 3 || cfg.Ints[1] != 4 {
		t.Errorf("Ints = %v, want JSON values", cfg.Ints)
	}
	if cfg.Labels["note"] != "a,b" {
		t.Errorf("Labels = %v, want JSON values", cfg.Labels)
	}
	if cfg.Counts["x"] != 5 {
		t.Errorf("Counts = %v, want JSON values", cfg.Counts)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Name != "users" || cfg.Routes[0].Path != "/users" {
		t.Errorf("Routes = %+v, want JSON values", cfg.Routes)
	}
	if len(cfg.Groups["admins"]) != 2 ||
		cfg.Groups["admins"][0] != "alice" ||
		cfg.Groups["admins"][1] != "bob" {
		t.Errorf("Groups = %v, want JSON values", cfg.Groups)
	}
}

func TestUnmarshalRejectsInvalidJSONCollectionEnvironment(t *testing.T) {
	t.Run("slice", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_INTS", "[1,")

		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		var cfg collectionEnvConfig
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "JSON array") {
			t.Fatalf("Unmarshal error = %v, want JSON array error", err)
		}
	})

	t.Run("map", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_LABELS", `{"a":`)

		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		var cfg collectionEnvConfig
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "JSON object") {
			t.Fatalf("Unmarshal error = %v, want JSON object error", err)
		}
	})
}

func TestUnmarshalRejectsInvalidMapEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_LABELS", "not-a-pair")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "APP_LABELS") ||
		!strings.Contains(err.Error(), "key=value") {
		t.Fatalf("Unmarshal error = %v, want key=value error", err)
	}
}

func TestUnmarshalRejectsInvalidMapValue(t *testing.T) {
	isolate(t)
	t.Setenv("APP_COUNTS", "x=not-an-int")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	if err := l.Unmarshal(&cfg); err == nil {
		t.Fatal("Unmarshal succeeded with an invalid map value")
	}
}

func TestUnmarshalNonStructTarget(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var target string
	err := l.Unmarshal(&target)
	if err == nil || !strings.Contains(err.Error(), "unmarshal config") {
		t.Fatalf("Unmarshal error = %v, want non-struct target error", err)
	}
}

func TestUnmarshalTypedNilTarget(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var target *testConfig
	if err := l.Unmarshal(target); err == nil {
		t.Fatal("Unmarshal typed nil pointer succeeded")
	}
}

func TestUnmarshalNilTarget(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	err := l.Unmarshal(nil)
	if err == nil || !strings.Contains(err.Error(), "nil") {
		t.Fatalf("Unmarshal error = %v, want nil target error", err)
	}
}

func TestUnmarshalRejectsRecursiveTypes(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg recursiveNode
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("Unmarshal error = %v, want recursive type error", err)
	}

	var mutual recursiveA
	err = l.Unmarshal(&mutual)
	if err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("Unmarshal error = %v, want mutual recursion error", err)
	}
}

type timeConfig struct {
	Name string    `mapstructure:"name"`
	When time.Time `mapstructure:"when"`
}

func TestUnmarshalTime(t *testing.T) {
	t.Run("registered default", func(t *testing.T) {
		isolate(t)
		when := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
		cfg := timeConfig{Name: "default", When: when}
		l := New("app", WithArgs())
		if err := l.Register(&cfg); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var out timeConfig
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if !out.When.Equal(when) {
			t.Errorf("When = %v, want %v", out.When, when)
		}
	})

	t.Run("caller value is preserved", func(t *testing.T) {
		isolate(t)
		cfg := timeConfig{When: time.Time{}}
		l := New("app", WithArgs())
		if err := l.Register(&cfg); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		caller := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		out := timeConfig{When: caller}
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if !out.When.Equal(caller) {
			t.Errorf("When = %v, want caller value preserved", out.When)
		}
	})

	t.Run("environment", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_WHEN", "2025-06-07T08:09:10Z")
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var out timeConfig
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		want, _ := time.Parse(time.RFC3339, "2025-06-07T08:09:10Z")
		if !out.When.Equal(want) {
			t.Errorf("When = %v, want %v", out.When, want)
		}
	})

	t.Run("config file", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "when = \"2025-06-07T08:09:10Z\"\n")
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var out timeConfig
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		want, _ := time.Parse(time.RFC3339, "2025-06-07T08:09:10Z")
		if !out.When.Equal(want) {
			t.Errorf("When = %v, want %v", out.When, want)
		}
	})
}

func TestUnmarshalPreservesCallerDefaults(t *testing.T) {
	isolate(t)

	type defaultsConfig struct {
		Registered   string `mapstructure:"registered"`
		Unregistered string `mapstructure:"unregistered"`
	}

	// A zero struct registers zero defaults.
	cfg := defaultsConfig{}
	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	out := defaultsConfig{Registered: "caller-registered", Unregistered: "caller-unregistered"}
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if out.Registered != "caller-registered" {
		t.Errorf("Registered = %q, want caller value preserved", out.Registered)
	}
	if out.Unregistered != "caller-unregistered" {
		t.Errorf("Unregistered = %q, want caller value preserved", out.Unregistered)
	}
}

func TestUnmarshalEnvNotApplicableFallsBackToFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[[routes]]\nname = \"users\"\npath = \"/users\"\n")
	t.Setenv("APP_ROUTES", "not-json")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg testConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Name != "users" || cfg.Routes[0].Path != "/users" {
		t.Errorf("Routes = %+v, want the config file value", cfg.Routes)
	}
}

func TestUnmarshalEnvNotApplicableFallsBackToDefault(t *testing.T) {
	type item struct {
		Name string `mapstructure:"name"`
	}
	type itemsConfig struct {
		Items []item `mapstructure:"items"`
	}

	isolate(t)
	t.Setenv("APP_ITEMS", "not-json")

	cfg := itemsConfig{Items: []item{{Name: "default"}}}
	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var out itemsConfig
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(out.Items) != 1 || out.Items[0].Name != "default" {
		t.Errorf("Items = %+v, want the registered default", out.Items)
	}
}

type weakPortItem struct {
	Port uint8 `mapstructure:"port"`
}

type weakUint64Item struct {
	N uint64 `mapstructure:"n"`
}

type weakCountItem struct {
	Count int `mapstructure:"count"`
}

type weakRatioItem struct {
	Ratio float32 `mapstructure:"ratio"`
}

func TestUnmarshalRejectsWeakNumericComposites(t *testing.T) {
	cases := []struct {
		name   string
		config string
		target any
		want   string
	}{
		{
			name:   "uint8 overflow in struct slice",
			config: "[[items]]\nport = 300\n",
			target: &struct {
				Items []weakPortItem `mapstructure:"items"`
			}{},
			want: "overflows uint8",
		},
		{
			name:   "uint64 negative in struct slice",
			config: "[[items]]\nn = -1\n",
			target: &struct {
				Items []weakUint64Item `mapstructure:"items"`
			}{},
			want: "negative",
		},
		{
			name:   "fractional int in struct slice",
			config: "[[items]]\ncount = 1.9\n",
			target: &struct {
				Items []weakCountItem `mapstructure:"items"`
			}{},
			want: "not an integer",
		},
		{
			name:   "float32 overflow in struct slice",
			config: "[[items]]\nratio = 3.5e38\n",
			target: &struct {
				Items []weakRatioItem `mapstructure:"items"`
			}{},
			want: "out of range",
		},
		{
			name:   "uint8 overflow in array",
			config: "ports = [1, 300]\n",
			target: &struct {
				Ports [2]uint8 `mapstructure:"ports"`
			}{},
			want: "overflows uint8",
		},
		{
			name:   "fractional int in struct map",
			config: "[by_name.item]\ncount = 1.9\n",
			target: &struct {
				ByName map[string]weakCountItem `mapstructure:"by_name"`
			}{},
			want: "not an integer",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := isolate(t)
			path := writeConfig(t, dir, "config.toml", tt.config)
			l := New("app", WithArgs(), WithConfigFile(path))
			if err := l.Load(); err != nil {
				t.Fatalf("Load: %v", err)
			}
			err := l.Unmarshal(tt.target)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Unmarshal error = %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

func TestUnmarshalRejectsWeakNumericJSONComposite(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ITEMS", `[{"port":300}]`)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg struct {
		Items []weakPortItem `mapstructure:"items"`
	}
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("Unmarshal error = %v, want uint8 range error", err)
	}
}

type validCompositeItem struct {
	Port  uint8   `mapstructure:"port"`
	N     uint64  `mapstructure:"n"`
	Count int     `mapstructure:"count"`
	Ratio float32 `mapstructure:"ratio"`
}

func TestUnmarshalAcceptsValidNumericComposites(t *testing.T) {
	dir := isolate(t)
	path := writeConfig(t, dir, "config.toml", `
ports = [1, 2]

[[items]]
port = 200
n = 42
count = -3
ratio = 1.5

[by_name.item]
count = 7
`)

	l := New("app", WithArgs(), WithConfigFile(path))
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg struct {
		Ports  [2]uint8                      `mapstructure:"ports"`
		Items  []validCompositeItem          `mapstructure:"items"`
		ByName map[string]validCompositeItem `mapstructure:"by_name"`
	}
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Ports != [2]uint8{1, 2} {
		t.Errorf("Ports = %v, want [1 2]", cfg.Ports)
	}
	if len(cfg.Items) != 1 {
		t.Fatalf("Items = %+v, want one item", cfg.Items)
	}
	item := cfg.Items[0]
	if item.Port != 200 || item.N != 42 || item.Count != -3 || item.Ratio != 1.5 {
		t.Errorf("Items[0] = %+v, want valid composite values", item)
	}
	if cfg.ByName["item"].Count != 7 {
		t.Errorf("ByName[item] = %+v, want count 7", cfg.ByName["item"])
	}
}

func TestUnmarshalDurationStrictness(t *testing.T) {
	type waitConfig struct {
		Wait time.Duration `mapstructure:"wait"`
	}

	t.Run("fractional file float is rejected", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "config.toml", "wait = 1.9\n")
		l := New("app", WithArgs(), WithConfigFile(path))
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var cfg waitConfig
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "whole number of nanoseconds") {
			t.Fatalf("Unmarshal error = %v, want fractional duration rejection", err)
		}
	})

	t.Run("whole file float is accepted", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "config.toml", "wait = 5.0\n")
		l := New("app", WithArgs(), WithConfigFile(path))
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var cfg waitConfig
		if err := l.Unmarshal(&cfg); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if cfg.Wait != 5*time.Nanosecond {
			t.Fatalf("Wait = %v, want 5ns", cfg.Wait)
		}
	})

	t.Run("duration string is accepted", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "config.toml", "wait = \"1.5s\"\n")
		l := New("app", WithArgs(), WithConfigFile(path))
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var cfg waitConfig
		if err := l.Unmarshal(&cfg); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if cfg.Wait != 1500*time.Millisecond {
			t.Fatalf("Wait = %v, want 1.5s", cfg.Wait)
		}
	})

	t.Run("fractional slice element is rejected", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "config.toml", "waits = [1.5, 2.0]\n")
		l := New("app", WithArgs(), WithConfigFile(path))
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var cfg struct {
			Waits []time.Duration `mapstructure:"waits"`
		}
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "whole number of nanoseconds") {
			t.Fatalf("Unmarshal error = %v, want fractional duration rejection", err)
		}
	})

	t.Run("fractional composite environment is rejected", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_ITEMS", `[{"name":"ok","wait":1.9}]`)
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var cfg struct {
			Items []waitConfig `mapstructure:"items"`
		}
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "duration") {
			t.Fatalf("Unmarshal error = %v, want fractional duration rejection", err)
		}
	})
}

func TestUnmarshalRejectsSquashedInterface(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg struct {
		Inner any `mapstructure:",squash"`
	}
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "squashed interface") {
		t.Fatalf("Unmarshal error = %v, want squashed interface error", err)
	}
}

type UnmarshalTaggedEmbed struct {
	Region string `mapstructure:"region"`
}

func TestUnmarshalRejectsTaggedAnonymousEmbed(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg struct {
		UnmarshalTaggedEmbed `mapstructure:"inner"`
	}
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "anonymous embed") {
		t.Fatalf("Unmarshal error = %v, want anonymous embed error", err)
	}
}

type UnmarshalTaggedPointerEmbed struct {
	Region string `mapstructure:"region"`
}

type unmarshalTaggedPointerConfig struct {
	*UnmarshalTaggedPointerEmbed `mapstructure:"inner"`
}

func TestUnmarshalTaggedAnonymousPointerEmbedMatchesGet(t *testing.T) {
	isolate(t)
	t.Setenv("APP_INNER_REGION", "eu")

	l := New("app", WithArgs())
	if err := l.Register(&unmarshalTaggedPointerConfig{}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg unmarshalTaggedPointerConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.UnmarshalTaggedPointerEmbed == nil {
		t.Fatal("Unmarshal left the tagged anonymous pointer embed nil")
	}
	if cfg.Region != "eu" {
		t.Fatalf("Region = %q, want eu", cfg.Region)
	}
	got, err := l.Get[string]("inner.region")
	if err != nil || got != "eu" {
		t.Fatalf("Get(inner.region) = %q, %v, want eu", got, err)
	}
}

type UnmarshalSkippedSquashAncestor struct {
	Inner any `mapstructure:",squash"`
}

func TestUnmarshalRejectsDashSquashTag(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg struct {
		Inner any `mapstructure:"-,squash"`
	}
	cfg.Inner = struct{ Region string }{Region: "preset"}
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), `combine "-" and "squash"`) {
		t.Fatalf("Unmarshal error = %v, want dash and squash rejection", err)
	}
}

func TestUnmarshalRejectsSkippedAnonymousSquashAncestor(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg struct {
		UnmarshalSkippedSquashAncestor `mapstructure:"-"`
	}
	cfg.Inner = struct{ Region string }{Region: "preset"}
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), `tagged "-"`) {
		t.Fatalf("Unmarshal error = %v, want anonymous dash rejection", err)
	}
}

func TestUnmarshalRejectsSkippedAnonymousPointerEmbed(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg struct {
		*UnmarshalSkippedSquashAncestor `mapstructure:"-"`
	}
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), `tagged "-"`) {
		t.Fatalf("Unmarshal error = %v, want anonymous dash rejection", err)
	}
}

type mapstructureTagHasSquashCase struct {
	Untagged string
	Named    string `mapstructure:"named"`
	Squashed string `mapstructure:",squash"`
}

func TestMapstructureTagHasSquash(t *testing.T) {
	typ := reflect.TypeFor[mapstructureTagHasSquashCase]()
	for i, want := range []bool{false, false, true} {
		if got := mapstructureTagHasSquash(typ.Field(i)); got != want {
			t.Fatalf("field %d: got %v, want %v", i, got, want)
		}
	}
}
