package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// ErrHelp is returned by Load when the user passes --help or -h.
var ErrHelp = pflag.ErrHelp

// ErrNotSet is returned by typed getters when a key has no effective value.
var ErrNotSet = errors.New("config: value not set")

// Option configures a Loader.
type Option func(*Loader)

// WithEnvPrefix overrides the environment variable prefix. The default is the
// upper-cased application name.
func WithEnvPrefix(prefix string) Option {
	return func(l *Loader) { l.envPrefix = prefix }
}

// WithConfigName sets the config file name without an extension. The default
// is "config".
func WithConfigName(name string) Option {
	return func(l *Loader) { l.configName = name }
}

// WithConfigType sets the config file type. The default is "toml". "yml" is
// treated as "yaml".
func WithConfigType(typ string) Option {
	return func(l *Loader) { l.configType = typ }
}

// WithSearchPaths replaces the config file search paths. The defaults are ".",
// "/etc/<app>/", and "$HOME/.config/<app>". Environment variables in the paths
// are expanded.
func WithSearchPaths(paths ...string) Option {
	return func(l *Loader) { l.searchPaths = append([]string(nil), paths...) }
}

// WithArgs sets the command-line arguments, excluding the program name. The
// default is os.Args[1:]. It is mainly useful in tests.
func WithArgs(args ...string) Option {
	return func(l *Loader) { l.args = append([]string(nil), args...) }
}

// WithFlagSet uses fs instead of a new flag set named after the application.
// The loader adds a --config flag when fs does not already define one. An
// existing --config flag must be a string flag; the loader reads it as the
// config file path.
func WithFlagSet(fs *pflag.FlagSet) Option {
	return func(l *Loader) { l.fs = fs }
}

// WithConfigFile sets the config file path used when --config and
// <PREFIX>_CONFIG are not set. The path is read as-is; it is not searched.
func WithConfigFile(path string) Option {
	return func(l *Loader) { l.configFile = path }
}

// WithSearchPath appends paths to the config file search paths. Apply it after
// [WithSearchPaths] when replacing the defaults first.
func WithSearchPath(paths ...string) Option {
	return func(l *Loader) { l.searchPaths = append(l.searchPaths, paths...) }
}

// WithStrict makes Load return an error when the config file contains a key
// that was not registered with Bind, BindSlice, BindMap, or Register. Fields
// for which Register skips the flag count as registered, and a scalar or array
// value that shadows a registered nested key is rejected.
func WithStrict() Option {
	return func(l *Loader) { l.strict = true }
}

// WithRequireConfigFile makes Load return an error when no config file is
// found.
func WithRequireConfigFile() Option {
	return func(l *Loader) { l.requireConfigFile = true }
}

// WithConfigFilePermissionCheck is kept for compatibility: config file
// permission checks are enabled by default. The check rejects files readable
// or writable by group or other users, on Unix files not owned by the current
// user, and on macOS files with an ACL allow entry for a group or another
// user. It is skipped on Windows, where file modes are synthesized.
func WithConfigFilePermissionCheck() Option {
	return func(l *Loader) { l.checkConfigPermissions = true }
}

// WithoutConfigFilePermissionCheck disables the config file permission check.
// Use it only when the file is protected by other means, such as a container
// secret mount with different ownership.
func WithoutConfigFilePermissionCheck() Option {
	return func(l *Loader) { l.checkConfigPermissions = false }
}

// WithShorthand sets a one-character shorthand for a flag registered by Bind,
// BindSlice, BindMap, or Register. The flag must be registered after the
// option is applied.
func WithShorthand(flag, shorthand string) Option {
	return func(l *Loader) { l.shorthands[flag] = shorthand }
}

// Scalar is the set of scalar types accepted by Bind and Get.
type Scalar interface {
	~string | ~bool |
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// SliceElement is the set of element types accepted by BindSlice and GetSlice.
type SliceElement interface {
	~string | ~bool | ~int | ~int32 | ~int64 | ~uint | ~float32 | ~float64
}

// MapElement is the set of value types accepted by BindMap and GetStringMap.
type MapElement interface {
	~string | ~int | ~int64
}

type keySpec struct {
	flag     string
	typ      reflect.Type
	def      any
	explicit bool
}

type valueSource int

const (
	sourceNone valueSource = iota
	sourceDefault
	sourceFlag
	sourceEnv
	sourceFile
)

func (s valueSource) explicit() bool {
	return s == sourceFlag || s == sourceEnv || s == sourceFile
}

type resolvedValue struct {
	value  any
	source valueSource
}

// Loader reads configuration from a TOML file, environment variables, and
// flags, and exposes the effective values.
//
// Flags override environment variables, environment variables override the
// config file, and the config file overrides defaults. Environment variables
// are read once by Load; changing the environment afterwards does not affect
// the loader. A Loader is configured and loaded once at startup; it is not
// safe for concurrent use.
type Loader struct {
	appName     string
	envPrefix   string
	configName  string
	configType  string
	searchPaths []string
	args        []string
	fs          *pflag.FlagSet
	v           *viper.Viper
	shorthands  map[string]string

	strict                 bool
	requireConfigFile      bool
	checkConfigPermissions bool
	configFile             string

	specs    map[string]keySpec
	resolved map[string]resolvedValue
	env      map[string]string

	// customFlags maps a flag name to a custom slice or map value. Their
	// Get methods return the decoded value instead of the pflag getters.
	customFlags map[string]pflag.Value

	configPath string
}

// New returns a Loader for appName.
func New(appName string, opts ...Option) *Loader {
	l := &Loader{
		appName:                appName,
		envPrefix:              strings.ToUpper(appName),
		configName:             "config",
		configType:             "toml",
		searchPaths:            []string{".", "/etc/" + appName + "/", "$HOME/.config/" + appName},
		args:                   os.Args[1:],
		shorthands:             make(map[string]string),
		specs:                  make(map[string]keySpec),
		resolved:               make(map[string]resolvedValue),
		customFlags:            make(map[string]pflag.Value),
		checkConfigPermissions: true,
	}
	for _, opt := range opts {
		opt(l)
	}
	l.configType = normalizeConfigType(l.configType)

	if l.fs == nil {
		l.fs = pflag.NewFlagSet(appName, pflag.ContinueOnError)
	}
	if l.fs.Lookup("config") == nil {
		l.fs.String("config", "", "path to config file")
	}

	l.v = viper.New()
	l.v.SetConfigType(l.configType)

	return l
}

// AppName returns the application name.
func (l *Loader) AppName() string { return l.appName }

// EnvPrefix returns the environment variable prefix.
func (l *Loader) EnvPrefix() string { return l.envPrefix }

// EnvName returns the environment variable name for a config key. An empty
// prefix returns the key without a leading underscore.
func (l *Loader) EnvName(key string) string {
	key = strings.ToUpper(strings.ReplaceAll(strings.ToLower(key), ".", "_"))
	if l.envPrefix == "" {
		return key
	}
	return l.envPrefix + "_" + key
}

// FlagSet returns the loader's flag set.
func (l *Loader) FlagSet() *pflag.FlagSet { return l.fs }

// Args returns the positional arguments left after flag parsing. It is
// populated by Load.
func (l *Loader) Args() []string { return l.fs.Args() }

// ConfigPath returns the path of the config file that was read, or an empty
// string when no file was found. It is populated by Load.
func (l *Loader) ConfigPath() string { return l.configPath }

// Bind registers a scalar flag and its config key. T is one of the types in
// Scalar. time.Duration uses duration syntax such as 1s. Bind returns an error
// when the flag or key is already registered or the type is unsupported.
func (l *Loader) Bind[T Scalar](flag, key string, def T, usage string) error {
	return l.registerScalar(flag, key, def, usage, reflect.TypeFor[T](), true)
}

func (l *Loader) registerScalar(flag, key string, def any, usage string, typ reflect.Type, explicit bool) error {
	if l.fs.Lookup(flag) != nil {
		return fmt.Errorf("flag --%s is already registered", flag)
	}
	shorthand, err := l.shorthandFor(flag)
	if err != nil {
		return err
	}

	rv := reflect.ValueOf(def)
	switch typ.Kind() {
	case reflect.String:
		l.fs.StringP(flag, shorthand, rv.String(), usage)
	case reflect.Bool:
		l.fs.BoolP(flag, shorthand, rv.Bool(), usage)
	case reflect.Int:
		l.fs.VarP(signedFlag(int(rv.Int()), typ.Bits(), "int"), flag, shorthand, usage)
	case reflect.Int8:
		l.fs.VarP(signedFlag(int8(rv.Int()), typ.Bits(), "int8"), flag, shorthand, usage) //nolint:gosec // reflect typ is exactly int8
	case reflect.Int16:
		l.fs.VarP(signedFlag(int16(rv.Int()), typ.Bits(), "int16"), flag, shorthand, usage) //nolint:gosec // reflect typ is exactly int16
	case reflect.Int32:
		l.fs.VarP(signedFlag(int32(rv.Int()), typ.Bits(), "int32"), flag, shorthand, usage) //nolint:gosec // reflect typ is exactly int32
	case reflect.Int64:
		if typ == durationType {
			l.fs.DurationP(flag, shorthand, time.Duration(rv.Int()), usage)
		} else {
			l.fs.VarP(signedFlag(rv.Int(), typ.Bits(), "int64"), flag, shorthand, usage)
		}
	case reflect.Uint:
		l.fs.VarP(unsignedFlag(uint(rv.Uint()), typ.Bits(), "uint"), flag, shorthand, usage)
	case reflect.Uint8:
		l.fs.VarP(unsignedFlag(uint8(rv.Uint()), typ.Bits(), "uint8"), flag, shorthand, usage) //nolint:gosec // reflect typ is exactly uint8
	case reflect.Uint16:
		l.fs.VarP(unsignedFlag(uint16(rv.Uint()), typ.Bits(), "uint16"), flag, shorthand, usage) //nolint:gosec // reflect typ is exactly uint16
	case reflect.Uint32:
		l.fs.VarP(unsignedFlag(uint32(rv.Uint()), typ.Bits(), "uint32"), flag, shorthand, usage) //nolint:gosec // reflect typ is exactly uint32
	case reflect.Uint64:
		l.fs.VarP(unsignedFlag(rv.Uint(), typ.Bits(), "uint64"), flag, shorthand, usage)
	case reflect.Float32:
		l.fs.VarP(floatFlag(float32(rv.Float()), typ.Bits(), "float32"), flag, shorthand, usage)
	case reflect.Float64:
		l.fs.VarP(floatFlag(rv.Float(), typ.Bits(), "float64"), flag, shorthand, usage)
	default:
		return fmt.Errorf("config key %q has unsupported type %s", key, typ)
	}

	return l.bind(flag, key, typ, def, explicit)
}

// shorthandFor validates and returns the configured shorthand for flag.
func (l *Loader) shorthandFor(flag string) (string, error) {
	shorthand := l.shorthands[flag]
	if shorthand == "" {
		return "", nil
	}
	if len(shorthand) != 1 || shorthand == "-" {
		return "", fmt.Errorf("shorthand %q for --%s must be a single character", shorthand, flag)
	}
	if existing := l.fs.ShorthandLookup(shorthand); existing != nil && existing.Name != flag {
		return "", fmt.Errorf("shorthand -%s for --%s is already used by --%s", shorthand, flag, existing.Name)
	}
	return shorthand, nil
}

// BindSlice registers a comma-separated slice flag and its config key. T is
// one of the types in SliceElement. []time.Duration uses duration syntax such
// as 1s. Elements follow CSV rules, so quotes protect commas and empty elements
// are preserved. Environment variables use the same syntax. BindSlice returns
// an error when the flag or key is already registered or the element type is
// unsupported.
func (l *Loader) BindSlice[T SliceElement](flag, key string, def []T, usage string) error {
	return l.registerSlice(flag, key, def, usage, reflect.SliceOf(reflect.TypeFor[T]()), true)
}

func (l *Loader) registerSlice(flag, key string, def any, usage string, typ reflect.Type, explicit bool) error {
	if l.fs.Lookup(flag) != nil {
		return fmt.Errorf("flag --%s is already registered", flag)
	}
	shorthand, err := l.shorthandFor(flag)
	if err != nil {
		return err
	}

	rv := reflect.ValueOf(def)
	elem := typ.Elem()
	switch elem.Kind() {
	case reflect.String:
		l.registerSliceFlag(flag, shorthand, "stringSlice", def, elem, usage)
	case reflect.Bool:
		l.registerSliceFlag(flag, shorthand, "boolSlice", def, elem, usage)
	case reflect.Int:
		l.registerSliceFlag(flag, shorthand, "intSlice", def, elem, usage)
	case reflect.Int32:
		l.registerSliceFlag(flag, shorthand, "int32Slice", def, elem, usage)
	case reflect.Int64:
		if elem == durationType {
			values := make([]time.Duration, rv.Len())
			for i := range values {
				values[i] = time.Duration(rv.Index(i).Int())
			}
			l.fs.DurationSliceP(flag, shorthand, values, usage)
		} else {
			l.registerSliceFlag(flag, shorthand, "int64Slice", def, elem, usage)
		}
	case reflect.Uint:
		l.registerSliceFlag(flag, shorthand, "uintSlice", def, elem, usage)
	case reflect.Float32:
		l.registerSliceFlag(flag, shorthand, "float32Slice", def, elem, usage)
	case reflect.Float64:
		l.registerSliceFlag(flag, shorthand, "float64Slice", def, elem, usage)
	default:
		return fmt.Errorf("config key %q has unsupported slice element type %s", key, elem)
	}

	return l.bind(flag, key, typ, def, explicit)
}

// registerSliceFlag registers a slice flag with a value that parses elements
// using convertElement, then records it for flagValue.
func (l *Loader) registerSliceFlag(flag, shorthand, kind string, def any, elem reflect.Type, usage string) {
	value := newSliceFlagValue(def, elem, kind)
	l.fs.VarP(value, flag, shorthand, usage)
	l.customFlags[flag] = value
}

// BindMap registers a string-keyed map flag and its config key. T is one of
// the types in MapElement. time.Duration values have no flag and are left to
// the config file, environment, or default. BindMap returns an error when the
// flag or key is already registered or the value type is unsupported.
func (l *Loader) BindMap[T MapElement](flag, key string, def map[string]T, usage string) error {
	return l.registerMap(flag, key, def, usage, reflect.MapOf(reflect.TypeFor[string](), reflect.TypeFor[T]()), true)
}

func (l *Loader) registerMap(flag, key string, def any, usage string, typ reflect.Type, explicit bool) error {
	elem := typ.Elem()
	if elem == durationType {
		key = normalizeKey(key)
		if existing, ok := l.specs[key]; ok {
			if existing.explicit || !explicit {
				return fmt.Errorf("config key %q is already registered by flag %q", key, existing.flag)
			}
		}
		l.specs[key] = keySpec{typ: typ, def: def, explicit: explicit}
		if def != nil {
			l.v.SetDefault(key, def)
		}
		return nil
	}
	if l.fs.Lookup(flag) != nil {
		return fmt.Errorf("flag --%s is already registered", flag)
	}
	shorthand, err := l.shorthandFor(flag)
	if err != nil {
		return err
	}

	switch elem.Kind() {
	case reflect.String:
		l.registerMapFlag(flag, shorthand, "stringToString", def, elem, usage)
	case reflect.Int:
		l.registerMapFlag(flag, shorthand, "stringToInt", def, elem, usage)
	case reflect.Int64:
		l.registerMapFlag(flag, shorthand, "stringToInt64", def, elem, usage)
	default:
		return fmt.Errorf("config key %q has unsupported map value type %s", key, elem)
	}

	return l.bind(flag, key, typ, def, explicit)
}

// registerMapFlag registers a map flag with a value that parses each entry
// using convertElement, then records it for flagValue.
func (l *Loader) registerMapFlag(flag, shorthand, kind string, def any, elem reflect.Type, usage string) {
	value := newMapFlagValue(def, elem, kind)
	l.fs.VarP(value, flag, shorthand, usage)
	l.customFlags[flag] = value
}

func (l *Loader) bind(flag, key string, typ reflect.Type, def any, explicit bool) error {
	key = normalizeKey(key)
	if existing, ok := l.specs[key]; ok {
		if existing.explicit || !explicit {
			return fmt.Errorf("config key %q is already registered by flag %q", key, existing.flag)
		}
		// An explicit registration replaces a spec derived from Register.
	}

	f := l.fs.Lookup(flag)
	if f == nil {
		return fmt.Errorf("flag %q is not registered", flag)
	}

	l.specs[key] = keySpec{flag: flag, typ: typ, def: def, explicit: explicit}
	l.v.SetDefault(key, def)
	if err := l.v.BindPFlag(key, f); err != nil {
		return fmt.Errorf("bind %s to --%s: %w", key, flag, err)
	}
	return nil
}

// Load parses the flags, reads the config file, and resolves every registered
// value. Resolution errors, including values that overflow their type, are
// returned. Values remain available through the Get methods.
//
// The config file is selected by --config, then <PREFIX>_CONFIG, then
// WithConfigFile, then a file named after WithConfigName with the configured
// type's extension in the configured search paths. For YAML both .yaml and
// .yml are searched, in that order, and both are accepted for an explicit
// file. An explicit file without an extension is read using the configured
// type. A searched file is ignored only when it does not exist; other stat
// errors, such as permission denied, are returned. WithStrict rejects config
// file keys that were not registered. Errors redact URL userinfo from config
// paths.
//
// Load returns an error when the application name is empty.
func (l *Loader) Load() error {
	if l.appName == "" {
		return fmt.Errorf("config: application name must not be empty")
	}

	if err := l.fs.Parse(l.args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	if f := l.fs.Lookup("config"); f != nil && f.Value.Type() != "string" {
		return fmt.Errorf("--config flag must be a string")
	}
	path, _ := l.fs.GetString("config")
	if path == "" && l.envPrefix != "" {
		path = os.Getenv(l.envPrefix + "_CONFIG")
	}
	if path == "" {
		path = l.configFile
	}

	l.env = snapshotEnv()

	if path == "" {
		found, err := l.findConfigFile()
		if err != nil {
			return err
		}
		path = found
	}
	if path == "" && l.requireConfigFile {
		paths := make([]string, len(l.searchPaths))
		for i, searchPath := range l.searchPaths {
			paths[i] = displayPath(os.ExpandEnv(searchPath))
		}
		return fmt.Errorf("config: no config file found in search paths %v", paths)
	}
	if path != "" {
		// Check before reading so a secret-bearing file with insecure
		// permissions is never loaded into memory.
		if l.checkConfigPermissions {
			if err := checkConfigFilePermissions(path); err != nil {
				return err
			}
		}
		if err := l.readConfig(path); err != nil {
			return err
		}
	}

	l.configPath = l.v.ConfigFileUsed()

	if l.strict {
		if err := l.validateUnknownKeys(); err != nil {
			return err
		}
	}

	if err := l.validateEnvNames(); err != nil {
		return err
	}

	for key, spec := range l.specs {
		value, err := l.resolveSpec(key, spec)
		if err != nil {
			return err
		}
		l.resolved[key] = value
	}

	return nil
}

// validateUnknownKeys rejects config file keys that have no registered spec.
// Parent keys that contain registered children and children of registered maps
// are allowed.
func (l *Loader) validateUnknownKeys() error {
	var unknown []string
	for _, key := range l.v.AllKeys() {
		if !l.v.InConfig(key) {
			continue
		}
		if !l.isRegisteredKey(normalizeKey(key)) {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	slices.Sort(unknown)
	return fmt.Errorf("config file %q contains unknown keys: %s", displayPath(l.configPath), strings.Join(unknown, ", "))
}

// isRegisteredKey reports whether key is a registered spec, a child of a
// registered map, or a table that contains registered specs. A scalar or array
// value at a key that only contains registered specs is not a table, so it
// shadows those specs and is rejected.
func (l *Loader) isRegisteredKey(key string) bool {
	if _, ok := l.specs[key]; ok {
		return true
	}
	for parent := key; ; {
		idx := strings.LastIndex(parent, ".")
		if idx < 0 {
			break
		}
		parent = parent[:idx]
		if spec, ok := l.specs[parent]; ok && spec.typ.Kind() == reflect.Map {
			return true
		}
	}
	prefix := key + "."
	for specKey := range l.specs {
		if strings.HasPrefix(specKey, prefix) {
			return isTableValue(l.v.Get(key))
		}
	}
	return false
}

func isTableValue(value any) bool {
	if value == nil {
		return false
	}
	return reflect.ValueOf(value).Kind() == reflect.Map
}

// displayPath redacts credentials from a path before it is written to an
// error. The config path can come from --config or <PREFIX>_CONFIG, and a
// value that looks like a DSN or URL must not leak its credentials into logs.
// It covers URL userinfo, MySQL-style user:password@ DSN prefixes, and
// sensitive query parameters. Malformed userinfo is redacted too, because
// url.Parse rejects it but the raw path would still expose the password.
func displayPath(path string) string {
	path = pathUserinfoPattern.ReplaceAllString(path, "${1}xxxxx@")
	path = pathDSNPattern.ReplaceAllString(path, "${1}:xxxxx@")
	return redactPathQuery(path)
}

var (
	pathUserinfoPattern = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://)([^/\s]*)@`)
	pathDSNPattern      = regexp.MustCompile(`^([^/:\s]+):([^@/\s]+)@`)
)

// redactPathQuery masks values of sensitive query parameters. It preserves the
// key spelling and separators, and treats both ampersand and semicolon as
// separators so compound keys, percent-encoded keys, and array spellings are
// recognized.
func redactPathQuery(path string) string {
	question := strings.IndexByte(path, '?')
	if question < 0 {
		return path
	}

	var b strings.Builder
	b.Grow(len(path))
	b.WriteString(path[:question+1])

	query := path[question+1:]
	for query != "" {
		segment := query
		separator := ""
		if end := strings.IndexAny(query, "&;"); end >= 0 {
			segment = query[:end]
			separator = query[end : end+1]
			query = query[end+1:]
		} else {
			query = ""
		}

		key, value, ok := strings.Cut(segment, "=")
		if !ok || !sensitivePathQueryKey(key) {
			b.WriteString(segment)
			b.WriteString(separator)
			continue
		}

		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString("xxxxx")
		if fragment := strings.IndexByte(value, '#'); fragment >= 0 {
			b.WriteString(value[fragment:])
		}
		b.WriteString(separator)
	}
	return b.String()
}

// sensitivePathQueryKey reports whether a query parameter may hold a credential.
// The key is percent-decoded and split on bracket, dot, underscore, and hyphen
// boundaries so compound and array spellings are recognized.
func sensitivePathQueryKey(key string) bool {
	if decoded, err := url.QueryUnescape(key); err == nil {
		key = decoded
	}
	if isSensitiveFieldName(key) {
		return true
	}
	for _, part := range strings.FieldsFunc(key, func(r rune) bool {
		return r == '[' || r == ']' || r == '.' || r == '_' || r == '-'
	}) {
		if isSensitiveFieldName(part) {
			return true
		}
		switch strings.ToLower(part) {
		case "pwd", "pass", "auth", "sig", "signature":
			return true
		}
	}
	return false
}

// redactPathError replaces path with its redacted form in the error message
// while keeping the original error available to errors.Is and errors.As.
func redactPathError(err error, path string) error {
	shown := displayPath(path)
	if shown == path {
		return err
	}
	return &redactedError{err: err, message: strings.ReplaceAll(err.Error(), path, shown)}
}

type redactedError struct {
	err     error
	message string
}

func (e *redactedError) Error() string { return e.message }

func (e *redactedError) Unwrap() error { return e.err }

func (l *Loader) readConfig(path string) error {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if ext != "" && !slices.Contains(l.configExtensions(), ext) {
		return fmt.Errorf("config file %q must have a %s extension", displayPath(path), l.extensionDescription())
	}

	l.v.SetConfigFile(path)
	if err := l.v.ReadInConfig(); err != nil {
		return fmt.Errorf("read config file %q: %w", displayPath(path), redactPathError(err, path))
	}
	return nil
}

func (l *Loader) findConfigFile() (string, error) {
	for _, dir := range l.searchPaths {
		dir = os.ExpandEnv(dir)
		for _, ext := range l.configExtensions() {
			path := filepath.Join(dir, l.configName+"."+ext)
			info, err := os.Stat(path)
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}
				return "", fmt.Errorf("stat config file %q: %w", displayPath(path), redactPathError(err, path))
			}
			if !info.IsDir() {
				return path, nil
			}
		}
	}
	return "", nil
}

func (l *Loader) configExtensions() []string {
	switch l.configType {
	case "yaml":
		return []string{"yaml", "yml"}
	default:
		return []string{l.configType}
	}
}

func (l *Loader) extensionDescription() string {
	exts := l.configExtensions()
	parts := make([]string, len(exts))
	for i, ext := range exts {
		parts[i] = "." + ext
	}
	return strings.Join(parts, " or ")
}

func (l *Loader) validateEnvNames() error {
	keys := slices.Sorted(maps.Keys(l.specs))
	seen := make(map[string]string, len(keys))
	for _, key := range keys {
		env := l.EnvName(key)
		if other, ok := seen[env]; ok {
			return fmt.Errorf("config keys %q and %q share environment variable %s", other, key, env)
		}
		seen[env] = key
	}
	return nil
}

func (l *Loader) resolveSpec(key string, spec keySpec) (resolvedValue, error) {
	if spec.flag != "" && l.fs.Changed(spec.flag) {
		raw, err := l.flagValue(spec)
		if err != nil {
			return resolvedValue{}, fmt.Errorf("%s: %w", key, err)
		}
		value, err := convertTo(spec.typ, raw)
		if err != nil {
			return resolvedValue{}, l.valueError(key, sourceFlag, err)
		}
		return resolvedValue{value: value, source: sourceFlag}, nil
	}

	if env, ok := l.getenv(l.EnvName(key)); ok {
		value, err := convertTo(spec.typ, env)
		if err != nil {
			if errors.Is(err, errNotApplicable) {
				// The environment form does not apply to this type. Fall
				// through to the config file or default.
			} else {
				return resolvedValue{}, l.valueError(key, sourceEnv, err)
			}
		} else {
			return resolvedValue{value: value, source: sourceEnv}, nil
		}
	}

	if l.v.InConfig(key) {
		value, err := convertTo(spec.typ, l.v.Get(key))
		if err != nil {
			return resolvedValue{}, l.valueError(key, sourceFile, err)
		}
		return resolvedValue{value: value, source: sourceFile}, nil
	}

	if spec.def == nil {
		return resolvedValue{source: sourceNone}, nil
	}
	value, err := convertTo(spec.typ, spec.def)
	if err != nil {
		return resolvedValue{}, l.valueError(key, sourceDefault, err)
	}
	return resolvedValue{value: value, source: sourceDefault}, nil
}

func (l *Loader) flagValue(spec keySpec) (any, error) {
	if custom, ok := l.customFlags[spec.flag]; ok {
		if getter, ok := custom.(flagValueGetter); ok {
			return getter.Get(), nil
		}
	}

	typ := spec.typ
	switch typ.Kind() {
	case reflect.Slice:
		elem := typ.Elem()
		if elem == durationType {
			return l.fs.GetDurationSlice(spec.flag)
		}
		switch elem.Kind() {
		case reflect.String:
			return l.fs.GetStringSlice(spec.flag)
		case reflect.Bool:
			return l.fs.GetBoolSlice(spec.flag)
		case reflect.Int:
			return l.fs.GetIntSlice(spec.flag)
		case reflect.Int32:
			return l.fs.GetInt32Slice(spec.flag)
		case reflect.Int64:
			return l.fs.GetInt64Slice(spec.flag)
		case reflect.Uint:
			return l.fs.GetUintSlice(spec.flag)
		case reflect.Float32:
			return l.fs.GetFloat32Slice(spec.flag)
		case reflect.Float64:
			return l.fs.GetFloat64Slice(spec.flag)
		}
	case reflect.Map:
		switch typ.Elem().Kind() {
		case reflect.String:
			return l.fs.GetStringToString(spec.flag)
		case reflect.Int:
			return l.fs.GetStringToInt(spec.flag)
		case reflect.Int64:
			return l.fs.GetStringToInt64(spec.flag)
		}
	default:
		if typ == durationType {
			return l.fs.GetDuration(spec.flag)
		}
		switch typ.Kind() {
		case reflect.String:
			return l.fs.GetString(spec.flag)
		case reflect.Bool:
			return l.fs.GetBool(spec.flag)
		case reflect.Int:
			return l.fs.GetInt(spec.flag)
		case reflect.Int8:
			return l.fs.GetInt8(spec.flag)
		case reflect.Int16:
			return l.fs.GetInt16(spec.flag)
		case reflect.Int32:
			return l.fs.GetInt32(spec.flag)
		case reflect.Int64:
			return l.fs.GetInt64(spec.flag)
		case reflect.Uint:
			return l.fs.GetUint(spec.flag)
		case reflect.Uint8:
			return l.fs.GetUint8(spec.flag)
		case reflect.Uint16:
			return l.fs.GetUint16(spec.flag)
		case reflect.Uint32:
			return l.fs.GetUint32(spec.flag)
		case reflect.Uint64:
			return l.fs.GetUint64(spec.flag)
		case reflect.Float32:
			return l.fs.GetFloat32(spec.flag)
		case reflect.Float64:
			return l.fs.GetFloat64(spec.flag)
		}
	}
	return nil, fmt.Errorf("unsupported type %s", typ)
}

func (l *Loader) valueError(key string, source valueSource, err error) error {
	if errors.Is(err, errNotApplicable) {
		return err
	}
	if source == sourceEnv {
		return fmt.Errorf("%s (%s): %w", key, l.EnvName(key), err)
	}
	return fmt.Errorf("%s: %w", key, err)
}

// Raw returns the effective value for key and whether it is set. Environment
// values are returned as their raw strings; typed getters decode them.
func (l *Loader) Raw(key string) (any, bool) {
	value, _ := l.lookup(key)
	return value, value != nil
}

// Get returns the effective scalar value for key. T is one of the types in
// Scalar. Get returns ErrNotSet when the key has no effective value. An error
// is returned when the value cannot be converted to T without truncation.
func (l *Loader) Get[T Scalar](key string) (T, error) {
	var zero T
	raw, source := l.lookup(key)
	if raw == nil {
		return zero, ErrNotSet
	}
	value, err := convertScalarTo(reflect.TypeFor[T](), raw)
	if err != nil {
		return zero, l.valueError(key, source, err)
	}
	return value.Interface().(T), nil
}

// GetSlice returns the effective slice value for key. T is one of the types in
// SliceElement. GetSlice returns ErrNotSet when the key has no effective value.
func (l *Loader) GetSlice[T SliceElement](key string) ([]T, error) {
	raw, source := l.lookup(key)
	if raw == nil {
		return nil, ErrNotSet
	}
	items, err := sliceItems(reflect.TypeFor[T](), raw)
	if err != nil {
		return nil, l.valueError(key, source, err)
	}
	out := make([]T, len(items))
	for i, item := range items {
		value, err := convertScalarTo(reflect.TypeFor[T](), item)
		if err != nil {
			return nil, l.valueError(key, source, fmt.Errorf("element %d: %w", i, err))
		}
		out[i] = value.Interface().(T)
	}
	return out, nil
}

// GetStringMap returns the effective string-keyed map value for key. T is one
// of the types in MapElement. GetStringMap returns ErrNotSet when the key has
// no effective value.
func (l *Loader) GetStringMap[T MapElement](key string) (map[string]T, error) {
	raw, source := l.lookup(key)
	if raw == nil {
		return nil, ErrNotSet
	}
	values, err := mapItems(reflect.TypeFor[T](), raw)
	if err != nil {
		return nil, l.valueError(key, source, err)
	}
	out := make(map[string]T, len(values))
	for name, item := range values {
		value, err := convertScalarTo(reflect.TypeFor[T](), item)
		if err != nil {
			return nil, l.valueError(key, source, fmt.Errorf("key %q: %w", name, err))
		}
		out[name] = value.Interface().(T)
	}
	return out, nil
}

// IsSet reports whether key has an effective value.
func (l *Loader) IsSet(key string) bool {
	value, _ := l.lookup(key)
	return value != nil
}

// IsExplicit reports whether key was set by a changed flag, an environment
// variable, or the config file, rather than only receiving a default. It must
// be called after Load. Values set directly on the underlying viper instance
// are not tracked. IsExplicit is useful for computed defaults: register a
// placeholder default, load, and replace it when IsExplicit reports false.
func (l *Loader) IsExplicit(key string) bool {
	_, source := l.lookup(key)
	return source.explicit()
}

func (l *Loader) lookup(key string) (any, valueSource) {
	key = normalizeKey(key)
	if spec, ok := l.specs[key]; ok {
		if value, ok := l.resolved[key]; ok {
			return value.value, value.source
		}
		if spec.def == nil {
			return nil, sourceNone
		}
		return spec.def, sourceDefault
	}

	if env, ok := l.getenv(l.EnvName(key)); ok {
		return env, sourceEnv
	}
	if l.v.InConfig(key) {
		return l.v.Get(key), sourceFile
	}
	value := l.v.Get(key)
	if value == nil {
		return nil, sourceNone
	}
	return value, sourceDefault
}

func (l *Loader) getenv(name string) (string, bool) {
	if l.env != nil {
		value, ok := l.env[name]
		return value, ok && value != ""
	}
	value := os.Getenv(name)
	return value, value != ""
}

func normalizeKey(key string) string {
	return strings.ToLower(key)
}

func normalizeConfigType(typ string) string {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "", "toml":
		return "toml"
	case "yaml", "yml":
		return "yaml"
	default:
		return strings.ToLower(strings.TrimSpace(typ))
	}
}

func snapshotEnv() map[string]string {
	env := make(map[string]string)
	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			env[name] = value
		}
	}
	return env
}
