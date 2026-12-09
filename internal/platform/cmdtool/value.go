package cmdtool

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func BoolPtrValue(value **bool) Value {
	return boolPtrValue{
		&ptrValue[bool]{
			value:    value,
			typ:      "bool",
			parse:    strconv.ParseBool,
			toString: strconv.FormatBool,
		},
	}
}

func IntPtrValue(value **int) Value {
	return &ptrValue[int]{
		value:    value,
		typ:      "int",
		parse:    strconv.Atoi,
		toString: strconv.Itoa,
	}
}

func Float32PtrValue(value **float32) Value {
	return &ptrValue[float32]{
		value: value,
		typ:   "float32",
		parse: func(s string) (float32, error) {
			v, err := strconv.ParseFloat(s, 32)
			if err != nil {
				return 0, err
			}
			return float32(v), nil
		},
		toString: func(f float32) string {
			return strconv.FormatFloat(float64(f), 'g', -1, 32)
		},
	}
}

func Float64PtrValue(value **float64) Value {
	return &ptrValue[float64]{
		value: value,
		typ:   "float64",
		parse: func(s string) (float64, error) {
			return strconv.ParseFloat(s, 64)
		},
		toString: func(f float64) string {
			return strconv.FormatFloat(f, 'g', -1, 64)
		},
	}
}

func StringPtrValue(value **string) Value {
	return &ptrValue[string]{
		value: value,
		typ:   "string",
		parse: func(s string) (string, error) {
			return s, nil
		},
		toString: func(s string) string {
			return s
		},
	}
}

func DateTimePtrValue(value **time.Time) Value {
	return &ptrValue[time.Time]{
		value: value,
		typ:   "time",
		parse: func(s string) (time.Time, error) {
			return time.Parse(time.RFC3339, strings.TrimSpace(s))
		},
		toString: func(t time.Time) string {
			return t.Format(time.RFC3339)
		},
	}
}

func DurationPtrValue(value **time.Duration) Value {
	return &ptrValue[time.Duration]{
		value: value,
		typ:   "duration",
		parse: time.ParseDuration,
		toString: func(t time.Duration) string {
			return t.String()
		},
	}
}

type ptrValue[T any] struct {
	value    **T
	typ      string
	parse    func(string) (T, error)
	toString func(T) string
}

func (v *ptrValue[T]) Set(s string) error {
	value, err := v.parse(s)
	if err != nil {
		return fmt.Errorf("parse value: %w", err)
	}

	*v.value = &value
	return nil
}

func (v *ptrValue[T]) Type() string {
	return v.typ
}

func (v *ptrValue[T]) String() string {
	if v.value == nil || *v.value == nil {
		var zero T
		return v.toString(zero)
	}

	return v.toString(**v.value)
}

type boolPtrValue struct {
	*ptrValue[bool]
}

func (v boolPtrValue) IsBoolFlag() bool {
	return true
}
