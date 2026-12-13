package config

import (
	"strconv"

	"github.com/spf13/pflag"
)

// Integer and float flags use the same conversion rules as environment and
// file values. pflag's built-in numeric values parse integers with base 0, so
// a leading zero selects octal, and they accept float values that cannot be
// represented exactly. The values below keep flag behavior consistent with
// the rest of the loader.

type signedInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type unsignedInteger interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type strictFloat interface {
	~float32 | ~float64
}

// base10SignedValue is a pflag.Value for signed integer flags.
type base10SignedValue[T signedInteger] struct {
	value *T
	bits  int
	kind  string
}

func (v *base10SignedValue[T]) Set(s string) error {
	parsed, err := parseInt(s, v.bits)
	if err != nil {
		return err
	}
	*v.value = T(parsed)
	return nil
}

func (v *base10SignedValue[T]) String() string {
	return strconv.FormatInt(int64(*v.value), 10)
}

func (v *base10SignedValue[T]) Type() string { return v.kind }

// base10UnsignedValue is a pflag.Value for unsigned integer flags.
type base10UnsignedValue[T unsignedInteger] struct {
	value *T
	bits  int
	kind  string
}

func (v *base10UnsignedValue[T]) Set(s string) error {
	parsed, err := parseUint(s, v.bits)
	if err != nil {
		return err
	}
	*v.value = T(parsed)
	return nil
}

func (v *base10UnsignedValue[T]) String() string {
	return strconv.FormatUint(uint64(*v.value), 10)
}

func (v *base10UnsignedValue[T]) Type() string { return v.kind }

// strictFloatValue is a pflag.Value for float flags. It rejects values that
// cannot be represented exactly in the flag's precision.
type strictFloatValue[T strictFloat] struct {
	value *T
	bits  int
	kind  string
}

func (v *strictFloatValue[T]) Set(s string) error {
	parsed, err := parseFloat(s, v.bits)
	if err != nil {
		return err
	}
	*v.value = T(parsed)
	return nil
}

func (v *strictFloatValue[T]) String() string {
	return strconv.FormatFloat(float64(*v.value), 'g', -1, v.bits)
}

func (v *strictFloatValue[T]) Type() string { return v.kind }

func signedFlag[T signedInteger](def T, bits int, kind string) pflag.Value {
	return &base10SignedValue[T]{value: &def, bits: bits, kind: kind}
}

func unsignedFlag[T unsignedInteger](def T, bits int, kind string) pflag.Value {
	return &base10UnsignedValue[T]{value: &def, bits: bits, kind: kind}
}

func floatFlag[T strictFloat](def T, bits int, kind string) pflag.Value {
	return &strictFloatValue[T]{value: &def, bits: bits, kind: kind}
}
