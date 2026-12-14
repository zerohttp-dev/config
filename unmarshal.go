package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
)

var timeType = reflect.TypeFor[time.Time]()

// Unmarshal decodes the effective configuration into target. It must be called
// after Load.
//
// Only values with an effective source are decoded. Fields that have no flag,
// environment variable, config file entry, or registered default keep the value
// they had in target. Scalar fields, slices of scalar elements, and maps with
// string keys and scalar values also read environment variables that were not
// registered. Slices use comma-separated environment values, matching the
// StringSlice flag syntax, and JSON arrays. Maps use comma-separated key=value
// pairs and JSON objects. JSON also covers slices and maps with composite
// values. Struct fields are traversed recursively using mapstructure tags.
// Recursive struct types and unexported squashed pointer fields, which cannot
// be allocated through reflection, are rejected with an error. Nil exported
// anonymous pointer embeds, which mapstructure would skip, are allocated so
// their fields decode like Register and Get.
func (l *Loader) Unmarshal(target any) error {
	if target == nil {
		return fmt.Errorf("config: nil unmarshal target")
	}
	rv := reflect.ValueOf(target)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("config: nil unmarshal target")
	}
	if err := checkUnmarshalTargetType(rv.Type(), make(map[reflect.Type]bool), false); err != nil {
		return err
	}

	settings := make(map[string]any)
	if err := l.collect(rv.Type().Elem(), rv.Elem(), settings, "", make(map[reflect.Type]bool)); err != nil {
		return err
	}

	allocateSquashedEmbeds(rv.Elem(), settings, make(map[reflect.Type]bool))

	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:           target,
		WeaklyTypedInput: true,
		// Flatten untagged anonymous embedded structs. Registration and Get
		// already treat their fields as top-level settings, so without Squash
		// Unmarshal would silently leave them at their zero values.
		Squash: true,
		DecodeHook: mapstructure.ComposeDecodeHookFunc(
			strictScalarHookFunc(),
			strictDurationHookFunc(),
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.StringToTimeHookFunc(time.RFC3339),
			stringToWeakSliceHookFunc(","),
		),
	})
	if err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	if err := decoder.Decode(settings); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	return nil
}

// strictDurationHookFunc decodes duration targets with durationValue so a
// fractional float cannot be truncated to a whole number of nanoseconds.
func strictDurationHookFunc() mapstructure.DecodeHookFuncType {
	return func(_, target reflect.Type, data any) (any, error) {
		if target != durationType || data == nil {
			return data, nil
		}
		return durationValue(data)
	}
}

// strictScalarHookFunc decodes scalar targets with convertScalarTo. It applies
// the same range and precision rules to values inside slices, maps, arrays, and
// structs as convertTo applies to top-level values, so mapstructure's weak
// typing cannot truncate or overflow a numeric composite value. Durations and
// times keep their dedicated hooks.
func strictScalarHookFunc() mapstructure.DecodeHookFuncType {
	return func(_, target reflect.Type, data any) (any, error) {
		if data == nil || !isStrictScalarType(target) {
			return data, nil
		}
		value, err := convertScalarTo(target, data)
		if err != nil {
			return nil, err
		}
		return value.Interface(), nil
	}
}

// isStrictScalarType reports whether typ is a scalar type that convertScalarTo
// handles. time.Duration is excluded because it has its own hook.
func isStrictScalarType(typ reflect.Type) bool {
	if typ == durationType {
		return false
	}
	switch typ.Kind() {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

// checkUnmarshalTargetType rejects target types that mapstructure cannot decode
// without panicking or losing values. mapstructure allocates a nil squashed
// pointer field before it decodes the field, which fails when the field is
// unexported. A nil anonymous pointer embed cannot be allocated before decode
// when it is created as a map or slice element, so that shape is rejected
// rather than decoded silently as zero values.
func checkUnmarshalTargetType(typ reflect.Type, path map[reflect.Type]bool, composite bool) error {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch typ.Kind() {
	case reflect.Map:
		if err := checkUnmarshalTargetType(typ.Key(), path, composite); err != nil {
			return err
		}
		return checkUnmarshalTargetType(typ.Elem(), path, true)
	case reflect.Slice, reflect.Array:
		return checkUnmarshalTargetType(typ.Elem(), path, true)
	case reflect.Struct:
		if typ == timeType || path[typ] {
			return nil
		}
		path[typ] = true
		defer delete(path, typ)
		for field := range typ.Fields() {
			_, squash, skip := mapstructureName(field)
			if skip {
				if mapstructureTagHasSquash(field) {
					return fmt.Errorf("config: cannot combine \"-\" and \"squash\" in mapstructure tag for field %q", field.Name)
				}
				fieldType := field.Type
				for fieldType.Kind() == reflect.Pointer {
					fieldType = fieldType.Elem()
				}
				if field.Anonymous && fieldType.Kind() == reflect.Struct && fieldType != timeType {
					return fmt.Errorf("config: cannot unmarshal anonymous embed %q tagged \"-\"; mapstructure squashes anonymous embeds, so the tag cannot skip it; use a named field", field.Name)
				}
				continue
			}
			if squash && field.Type.Kind() == reflect.Interface {
				return fmt.Errorf("config: cannot unmarshal into squashed interface field %q of type %s; use a concrete struct", field.Name, field.Type)
			}
			if field.IsExported() && field.Anonymous && field.Type.Kind() == reflect.Struct &&
				field.Type != timeType && !squash {
				return fmt.Errorf("config: cannot unmarshal anonymous embed %q with an explicit mapstructure name; use a named field or mapstructure:\",squash\"", field.Name)
			}
			if composite && field.Anonymous && field.Type.Kind() == reflect.Pointer &&
				field.Type.Elem().Kind() == reflect.Struct && field.Type.Elem() != timeType {
				if _, tagged := field.Tag.Lookup("mapstructure"); !tagged {
					return fmt.Errorf("config: cannot unmarshal into anonymous pointer embed %q of type %s inside a map or slice element; use a value embed or add mapstructure:\",squash\"", field.Name, field.Type)
				}
			}
			if !field.IsExported() {
				if squash && field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Struct {
					return fmt.Errorf("config: cannot unmarshal into unexported squashed pointer field %q of type %s; use an exported type", field.Name, field.Type)
				}
				if squash {
					if err := checkUnmarshalTargetType(field.Type, path, composite); err != nil {
						return err
					}
				}
				continue
			}
			if err := checkUnmarshalTargetType(field.Type, path, composite); err != nil {
				return err
			}
		}
	}
	return nil
}

// collect builds the effective settings map for the target struct.
func (l *Loader) collect(rt reflect.Type, target reflect.Value, dst map[string]any, prefix string, path map[reflect.Type]bool) error {
	for rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	if rt.Kind() != reflect.Struct || rt == timeType {
		return nil
	}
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

		ft := field.Type
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}

		switch {
		case ft.Kind() == reflect.Struct && ft != timeType:
			targetField := fieldValue(target, field.Index)
			if squash {
				if err := l.collect(ft, derefValue(targetField, ft), dst, key, path); err != nil {
					return err
				}
			} else {
				child := make(map[string]any)
				if err := l.collect(ft, derefValue(targetField, ft), child, key, path); err != nil {
					return err
				}
				if len(child) > 0 {
					dst[name] = child
				}
			}
		default:
			if key == "" {
				continue
			}
			raw, source := l.lookup(key)
			if raw == nil {
				continue
			}
			if !source.explicit() && hasValue(fieldValue(target, field.Index)) {
				continue
			}
			value, err := convertTo(ft, raw)
			if errors.Is(err, errNotApplicable) && source == sourceEnv {
				// An environment value that cannot represent this composite
				// field must not discard a config file value or a registered
				// default. Fall through to the next source.
				raw, source = l.fileOrDefault(key)
				if raw == nil {
					continue
				}
				if !source.explicit() && hasValue(fieldValue(target, field.Index)) {
					continue
				}
				value, err = convertTo(ft, raw)
			}
			if err != nil {
				if errors.Is(err, errNotApplicable) {
					continue
				}
				return l.valueError(key, source, err)
			}
			dst[name] = value
		}
	}

	return nil
}

// fileOrDefault returns the config file value for key, falling back to the
// provider default when the file has no value. Environment values are not
// consulted; callers use it after an environment form proved not applicable.
func (l *Loader) fileOrDefault(key string) (any, valueSource) {
	key = normalizeKey(key)
	if l.v.InConfig(key) {
		return l.v.Get(key), sourceFile
	}
	value := l.v.Get(key)
	if value == nil {
		return nil, sourceNone
	}
	return value, sourceDefault
}

func fieldValue(target reflect.Value, index []int) reflect.Value {
	if !target.IsValid() {
		return reflect.Value{}
	}
	value := target
	for _, i := range index {
		for value.Kind() == reflect.Pointer {
			if value.IsNil() {
				return reflect.Value{}
			}
			value = value.Elem()
		}
		if value.Kind() != reflect.Struct {
			return reflect.Value{}
		}
		value = value.Field(i)
	}
	return value
}

func derefValue(value reflect.Value, elem reflect.Type) reflect.Value {
	if !value.IsValid() {
		return reflect.Zero(elem)
	}
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Zero(elem)
		}
		value = value.Elem()
	}
	return value
}

func hasValue(value reflect.Value) bool {
	if !value.IsValid() {
		return false
	}
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return false
		}
		value = value.Elem()
	}
	return !value.IsZero()
}

// structHasSettings reports whether any field of typ has an effective setting
// in settings. Squashed fields appear as keys at the current level, while a
// named struct field appears as a child map. It decides whether a nil squashed
// pointer embed needs to be allocated before decoding.
func structHasSettings(typ reflect.Type, settings map[string]any, path map[reflect.Type]bool) bool {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || typ == timeType || path[typ] {
		return false
	}
	path[typ] = true
	defer delete(path, typ)

	for field := range typ.Fields() {
		if !field.IsExported() {
			continue
		}
		name, squash, skip := mapstructureName(field)
		if skip {
			continue
		}
		fieldType := field.Type
		for fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		if fieldType.Kind() == reflect.Struct && fieldType != timeType {
			if squash {
				if structHasSettings(fieldType, settings, path) {
					return true
				}
				continue
			}
			if child, ok := settings[name].(map[string]any); ok && len(child) > 0 {
				return true
			}
			continue
		}
		if _, ok := settings[name]; ok {
			return true
		}
	}
	return false
}

// allocateSquashedEmbeds allocates nil anonymous pointer embeds that
// mapstructure squashes. mapstructure's implicit Squash only recognizes struct
// kinds, so it skips a nil anonymous pointer embed and the collected values for
// its fields are dropped. Registration and Get already traverse nil pointers
// using zero values, and an explicit squash tag makes mapstructure allocate the
// pointer, so Unmarshal allocates the same shape before decoding. Named pointer
// sections are allocated only when collected settings exist below them, which
// preserves nil for sections that were never configured.
func allocateSquashedEmbeds(target reflect.Value, settings map[string]any, path map[reflect.Type]bool) {
	for target.Kind() == reflect.Pointer {
		if target.IsNil() {
			return
		}
		target = target.Elem()
	}
	if target.Kind() != reflect.Struct {
		return
	}

	typ := target.Type()
	if typ == timeType || path[typ] {
		return
	}
	path[typ] = true
	defer delete(path, typ)

	for field := range typ.Fields() {
		if !field.IsExported() {
			continue
		}
		name, squash, skip := mapstructureName(field)
		if skip {
			continue
		}

		value := target.FieldByIndex(field.Index)
		if squash {
			if field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Struct && field.Type.Elem() != timeType {
				if value.IsNil() {
					if !structHasSettings(field.Type.Elem(), settings, path) {
						continue
					}
					value.Set(reflect.New(field.Type.Elem()))
				}
				allocateSquashedEmbeds(value.Elem(), settings, path)
				continue
			}
			if field.Type.Kind() == reflect.Struct && field.Type != timeType {
				allocateSquashedEmbeds(value, settings, path)
			}
			continue
		}

		child, ok := settings[name].(map[string]any)
		if !ok || len(child) == 0 {
			continue
		}
		if field.Anonymous && field.Type.Kind() == reflect.Pointer {
			// mapstructure sees a nil anonymous pointer with an explicit name as
			// a named field and allocates it itself. Pre-allocating it would make
			// mapstructure squash it and ignore the named child settings.
			continue
		}
		fieldType := field.Type
		if fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
			if fieldType.Kind() != reflect.Struct || fieldType == timeType {
				continue
			}
			if value.IsNil() {
				value.Set(reflect.New(fieldType))
			}
			allocateSquashedEmbeds(value.Elem(), child, path)
			continue
		}
		if fieldType.Kind() == reflect.Struct && fieldType != timeType {
			allocateSquashedEmbeds(value, child, path)
		}
	}
}

func mapstructureName(field reflect.StructField) (name string, squash, skip bool) {
	tag, ok := field.Tag.Lookup("mapstructure")
	if !ok {
		if field.Anonymous {
			return "", true, false
		}
		return field.Name, false, false
	}

	parts := strings.Split(tag, ",")
	name = parts[0]
	if name == "-" {
		return "", false, true
	}
	for _, opt := range parts[1:] {
		if opt == "squash" {
			squash = true
		}
	}
	if name == "" && !squash {
		name = field.Name
	}
	return name, squash, false
}

// mapstructureTagHasSquash reports whether a tag asks for squash, including
// tags whose field name is "-". mapstructure honors the squash option even
// when the name is "-", so validation must not treat that shape as skipped.
func mapstructureTagHasSquash(field reflect.StructField) bool {
	tag, ok := field.Tag.Lookup("mapstructure")
	if !ok {
		return false
	}
	parts := strings.Split(tag, ",")
	for _, opt := range parts[1:] {
		if opt == "squash" {
			return true
		}
	}
	return false
}

func stringToWeakSliceHookFunc(sep string) mapstructure.DecodeHookFunc {
	return func(from reflect.Type, to reflect.Type, data any) (any, error) {
		if from.Kind() != reflect.String || to.Kind() != reflect.Slice {
			return data, nil
		}
		raw := data.(string)
		if raw == "" {
			return []string{}, nil
		}
		return strings.Split(raw, sep), nil
	}
}
