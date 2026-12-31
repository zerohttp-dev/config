package config

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"time"
)

var durationType = reflect.TypeFor[time.Duration]()

// Register creates flags and defaults for supported scalar and
// collection fields. Scalar kinds are string, bool, signed and unsigned
// integers, floats, and durations. Flag slices are []string, []bool, []int,
// []int32, []int64, []uint, []float32, []float64, and []time.Duration. Flag
// maps are map[string]string, map[string]int, and map[string]int64. Other
// slice and map types have no flags, but their non-nil defaults are registered
// and Unmarshal reads them from the environment where possible.
//
// Flag names default to the lower-cased mapstructure key with dots and
// underscores replaced by hyphens, so server.metrics_enabled becomes
// --server-metrics-enabled. Use
// `flag:"name"` to override the name, `flag:"-"` to skip the flag, and
// `usage:"..."` for the flag description. A skipped supported field still
// contributes its default. On a nested struct, `flag:"-"` skips flags for the
// whole subtree. Nil pointers are traversed using zero values.
//
// Fields whose types can hold a secret (strings, collections, structs, and
// pointers to them) and whose names look sensitive (containing secret,
// password, passwd, token, credential, apikey, accesskey, privatekey,
// signingkey, clientkey, hmac, dsn, or databaseurl, or ending in key) never
// get a flag, so their defaults do not appear in --help or in argv. Booleans,
// numbers, and durations keep their flags even when their names match, so
// flags such as allow-non-production-key are not suppressed. A string default
// that parses as a URL with userinfo is also treated as sensitive. Use an
// environment variable for secret values, and add `flag:"-"` to make the intent
// explicit. The default is still registered and applied.
//
// Recursive struct types cannot be enumerated and are rejected with an error.
//
// Register is optional. Explicit String, Bool, and related registrations can be
// mixed with it, and an explicitly registered key wins.
func (l *Loader) Register(target any) error {
	rv := reflect.ValueOf(target)
	if !rv.IsValid() {
		return fmt.Errorf("config: nil register target")
	}

	rt := rv.Type()
	for rt.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return fmt.Errorf("config: nil register target")
		}
		rt = rt.Elem()
		rv = rv.Elem()
	}
	if rt.Kind() != reflect.Struct {
		return fmt.Errorf("config: register target must be a struct, got %s", rt.Kind())
	}

	return l.registerStruct(rt, rv, "", true, make(map[reflect.Type]bool))
}

func (l *Loader) registerStruct(rt reflect.Type, rv reflect.Value, prefix string, registerFlags bool, path map[reflect.Type]bool) error {
	if path[rt] {
		return fmt.Errorf("config: recursive type %s is not supported", rt)
	}
	path[rt] = true
	defer delete(path, rt)

	for field := range rt.Fields() {
		if !field.IsExported() {
			continue
		}

		name, squash, skip := mapstructureName(field)
		if skip {
			continue
		}

		key := prefix
		if !squash {
			key = name
			if prefix != "" {
				key = prefix + "." + name
			}
		}

		ft, fv := derefTypeValue(field.Type, rv.FieldByIndex(field.Index))

		allowFlags := registerFlags
		if field.Tag.Get("flag") == "-" ||
			(canHoldSecret(ft) && (isSensitiveFieldName(field.Name) || isSensitiveFieldName(name) || isSensitiveFlagName(field, key))) {
			allowFlags = false
		}

		switch {
		case ft.Kind() == reflect.Struct && ft != timeType:
			if err := l.registerStruct(ft, fv, key, allowFlags, path); err != nil {
				return err
			}
		default:
			if err := l.registerField(field, fv, key, allowFlags); err != nil {
				return err
			}
		}
	}

	return nil
}

// derefTypeValue unwraps pointers in t. A nil pointer to a struct contributes a
// zero struct so its subtree still registers flags and defaults; nil pointers to
// other kinds remain skipped.
func derefTypeValue(t reflect.Type, v reflect.Value) (reflect.Type, reflect.Value) {
	elem := t
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}

	if elem.Kind() == reflect.Struct && elem != timeType {
		for t.Kind() == reflect.Pointer {
			if v.Kind() == reflect.Pointer && !v.IsNil() {
				v = v.Elem()
			} else {
				v = reflect.Zero(t.Elem())
			}
			t = t.Elem()
		}
		return t, v
	}

	for t.Kind() == reflect.Pointer {
		if v.IsNil() {
			break
		}
		t = t.Elem()
		v = v.Elem()
	}
	return t, v
}

func (l *Loader) registerField(field reflect.StructField, fv reflect.Value, key string, registerFlag bool) error {
	if key == "" || !fv.IsValid() {
		return nil
	}
	flag, usage, skip := fieldFlag(field, key)
	key = normalizeKey(key)
	if _, ok := l.specs[key]; ok {
		return nil
	}
	if registerFlag && sensitiveDefaultValue(fv) {
		registerFlag = false
	}
	if skip || !registerFlag {
		l.registerDefault(key, fv)
		return nil
	}
	if l.fs.Lookup(flag) != nil {
		return fmt.Errorf("flag --%s for config key %q is already registered", flag, key)
	}

	switch fv.Kind() {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return l.registerScalar(flag, key, fv.Interface(), usage, fv.Type(), false)
	case reflect.Slice:
		elem := fv.Type().Elem()
		switch elem.Kind() {
		case reflect.String, reflect.Bool, reflect.Int, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Float32, reflect.Float64:
			return l.registerSlice(flag, key, fv.Interface(), usage, fv.Type(), false)
		default:
			l.registerDefault(key, fv)
		}
	case reflect.Map:
		if fv.Type().Key().Kind() != reflect.String {
			l.registerDefault(key, fv)
			return nil
		}
		elem := fv.Type().Elem()
		switch elem.Kind() {
		case reflect.String, reflect.Int, reflect.Int64:
			return l.registerMap(flag, key, fv.Interface(), usage, fv.Type(), false)
		default:
			l.registerDefault(key, fv)
		}
	case reflect.Array:
		l.registerDefault(key, fv)
	case reflect.Struct:
		if fv.Type() == timeType {
			l.registerDefault(key, fv)
		}
	}

	return nil
}

// registerDefault records a field without a flag. The spec marks the key as
// registered for strict validation and lets resolution read its environment
// variable and config file entry, not only its default.
func (l *Loader) registerDefault(key string, fv reflect.Value) {
	l.specs[key] = keySpec{typ: fv.Type(), def: l.setDefault(key, fv)}
}

// setDefault records a value for a field that has no flag, either through
// flag:"-" or a skipped parent struct, and returns the recorded value. A zero
// time.Time is not registered so it cannot overwrite a value supplied by the
// caller. A nil value returns nil and contributes no default.
func (l *Loader) setDefault(key string, fv reflect.Value) any {
	switch fv.Kind() {
	case reflect.String:
		value := fv.String()
		l.v.SetDefault(key, value)
		return value
	case reflect.Bool:
		value := fv.Bool()
		l.v.SetDefault(key, value)
		return value
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		value := int(fv.Int())
		l.v.SetDefault(key, value)
		return value
	case reflect.Int64:
		if fv.Type() == durationType {
			value := time.Duration(fv.Int())
			l.v.SetDefault(key, value)
			return value
		}
		value := fv.Int()
		l.v.SetDefault(key, value)
		return value
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		value := uint(fv.Uint())
		l.v.SetDefault(key, value)
		return value
	case reflect.Uint64:
		value := fv.Uint()
		l.v.SetDefault(key, value)
		return value
	case reflect.Float32, reflect.Float64:
		value := fv.Float()
		l.v.SetDefault(key, value)
		return value
	case reflect.Slice:
		if fv.Type().Elem().Kind() == reflect.String {
			values := make([]string, fv.Len())
			for i := range values {
				values[i] = fv.Index(i).String()
			}
			l.v.SetDefault(key, values)
			return values
		}
		if fv.CanInterface() && !fv.IsNil() {
			value := fv.Interface()
			l.v.SetDefault(key, value)
			return value
		}
	case reflect.Map:
		if fv.CanInterface() && !fv.IsNil() {
			value := fv.Interface()
			l.v.SetDefault(key, value)
			return value
		}
	case reflect.Struct:
		if fv.Type() == timeType && !fv.IsZero() && fv.CanInterface() {
			value := fv.Interface()
			l.v.SetDefault(key, value)
			return value
		}
	case reflect.Array:
		if fv.CanInterface() {
			value := fv.Interface()
			l.v.SetDefault(key, value)
			return value
		}
	}
	return nil
}

func fieldFlag(field reflect.StructField, key string) (name, usage string, skip bool) {
	name = strings.ToLower(strings.NewReplacer(".", "-", "_", "-").Replace(key))
	usage = field.Tag.Get("usage")

	if tag, ok := field.Tag.Lookup("flag"); ok {
		switch tag {
		case "-":
			return "", "", true
		case "":
		default:
			name = tag
		}
	}

	return name, usage, false
}

// isSensitiveFlagName reports whether the flag name derived from the
// mapstructure key or an explicit flag tag looks sensitive. Checking only the
// Go field name misses a non-sensitive name mapped to a sensitive key, such as
// Pwd with mapstructure:"password", or an explicit flag:"db-password".
func isSensitiveFlagName(field reflect.StructField, key string) bool {
	name, _, skip := fieldFlag(field, key)
	if skip || name == "" {
		return false
	}
	return isSensitiveFieldName(name)
}

// sensitiveFieldParts are name fragments that mark a field as likely to hold
// a credential. Such fields keep their default but never register a flag, so
// the default cannot appear in --help or be supplied in argv.
var sensitiveFieldParts = []string{
	"secret",
	"password",
	"passwd",
	"token",
	"credential",
	"apikey",
	"accesskey",
	"privatekey",
	"signingkey",
	"clientkey",
	"hmac",
	"dsn",
	"databaseurl",
}

// canHoldSecret reports whether a field of type t can carry a credential.
// Boolean, numeric, and duration fields cannot, so name-based suppression
// does not hide their flags.
func canHoldSecret(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String, reflect.Slice, reflect.Array, reflect.Map, reflect.Struct, reflect.Interface:
		return true
	default:
		return false
	}
}

func isSensitiveFieldName(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, "key") {
		return true
	}
	for _, part := range sensitiveFieldParts {
		if strings.Contains(lower, part) {
			return true
		}
	}
	return false
}

// sensitiveDefaultValue reports whether a string default is a URL containing
// userinfo, such as a database DSN with an embedded password.
func sensitiveDefaultValue(fv reflect.Value) bool {
	if !fv.IsValid() || fv.Kind() != reflect.String {
		return false
	}
	parsed, err := url.Parse(fv.String())
	return err == nil && parsed.User != nil
}
