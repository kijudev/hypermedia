package validate

import (
	"net/mail"
	"slices"
	"unicode/utf8"
)

// rule is the state every builder shares: once a rule fails, the rest of
// the chain is skipped.
type rule struct {
	v      *Validator
	field  string
	failed bool
}

// check records code when ok is false; empty values pass unless required.
func (r *rule) check(empty, ok bool, code string, params ...any) {
	if r.failed || empty || ok {
		return
	}

	r.failed = true
	r.v.add(r.field, code, params...)
}

// StringField validates a string.
type StringField struct {
	rule
	value string
}

func (v *Validator) String(field, value string) *StringField {
	return &StringField{rule: rule{v: v, field: field}, value: value}
}

func (s *StringField) Required() *StringField {
	s.check(false, s.value != "", CodeRequired)

	return s
}

// MinLen and MaxLen count characters (runes), not bytes.
func (s *StringField) MinLen(n int) *StringField {
	s.check(s.value == "", utf8.RuneCountInString(s.value) >= n, CodeMinLen, "min", n)

	return s
}

func (s *StringField) MaxLen(n int) *StringField {
	s.check(s.value == "", utf8.RuneCountInString(s.value) <= n, CodeMaxLen, "max", n)

	return s
}

// Email accepts a bare address like "a@b.c", not "Name <a@b.c>".
func (s *StringField) Email() *StringField {
	addr, err := mail.ParseAddress(s.value)
	s.check(s.value == "", err == nil && addr.Address == s.value, CodeEmail)

	return s
}

func (s *StringField) OneOf(allowed ...string) *StringField {
	s.check(s.value == "", slices.Contains(allowed, s.value), CodeOneOf, "allowed", allowed)

	return s
}

// Must applies a custom rule: ok reports whether the value is valid. It is
// not called for an empty value.
func (s *StringField) Must(ok func(string) bool, code string, params ...any) *StringField {
	s.check(s.value == "", s.value == "" || ok(s.value), code, params...)

	return s
}

// Numeric is any integer or float type.
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// NumberField validates a number. Zero is a value, not empty: every rule
// applies to it.
type NumberField[T Numeric] struct {
	rule
	value T
}

// Number is a function, not a method, because methods can't take type
// parameters.
func Number[T Numeric](v *Validator, field string, value T) *NumberField[T] {
	return &NumberField[T]{rule: rule{v: v, field: field}, value: value}
}

func (n *NumberField[T]) Min(m T) *NumberField[T] {
	n.check(false, n.value >= m, CodeMin, "min", m)

	return n
}

func (n *NumberField[T]) Max(m T) *NumberField[T] {
	n.check(false, n.value <= m, CodeMax, "max", m)

	return n
}

func (n *NumberField[T]) Must(ok func(T) bool, code string, params ...any) *NumberField[T] {
	n.check(false, ok(n.value), code, params...)

	return n
}

// SliceField validates a list as a whole; validate items with Sub and At.
type SliceField[T any] struct {
	rule
	value []T
}

func Slice[T any](v *Validator, field string, value []T) *SliceField[T] {
	return &SliceField[T]{rule: rule{v: v, field: field}, value: value}
}

func (s *SliceField[T]) Required() *SliceField[T] {
	s.check(false, len(s.value) > 0, CodeRequired)

	return s
}

func (s *SliceField[T]) MinLen(n int) *SliceField[T] {
	s.check(len(s.value) == 0, len(s.value) >= n, CodeMinItems, "min", n)

	return s
}

func (s *SliceField[T]) MaxLen(n int) *SliceField[T] {
	s.check(len(s.value) == 0, len(s.value) <= n, CodeMaxItems, "max", n)

	return s
}

func (s *SliceField[T]) Must(ok func([]T) bool, code string, params ...any) *SliceField[T] {
	s.check(len(s.value) == 0, len(s.value) == 0 || ok(s.value), code, params...)

	return s
}
