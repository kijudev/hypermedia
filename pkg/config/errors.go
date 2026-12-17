package config

import (
	"errors"
	"fmt"
	"strings"

	"hypermedia/pkg/apperr"
)

// Codes for bad settings. Each becomes an apperr.FieldError whose Field is
// the variable name.
const (
	CodeRequired = "required"
	CodeInt      = "int"
	CodeBool     = "bool"
	CodeDuration = "duration"
	CodeOneOf    = "one_of"  // params: allowed
	CodeInvalid  = "invalid" // a custom parser failed without a code
)

// messages are English templates for the codes; {name} is replaced by the
// param of that name.
var messages = map[string]string{
	CodeRequired: "required but not set",
	CodeInt:      "must be an integer",
	CodeBool:     "must be true or false",
	CodeDuration: "must be a duration like 5s or 1m30s",
	CodeOneOf:    "must be one of {allowed}",
	CodeInvalid:  "is invalid",
}

// failure is what Fail returns; Parse turns it into a FieldError.
type failure struct {
	code   string
	params []any
}

func (f *failure) Error() string { return f.code }

// Fail is how a custom parser reports a problem: a code plus key/value
// params, like apperr.Field. Never put the raw value in params, since it
// may be a secret. Codes without a message in this package read as
// "is invalid (code)".
func Fail(code string, params ...any) error {
	return &failure{code: code, params: params}
}

// fieldError turns a parser's error into a FieldError. Errors not made by
// Fail become CodeInvalid and their text is dropped, as it may echo the value.
func fieldError(key string, err error) apperr.FieldError {
	var f *failure
	if errors.As(err, &f) {
		return apperr.Field(key, f.code, f.params...)
	}

	return apperr.Field(key, CodeInvalid)
}

// newError builds the error Env.Err returns: KindInvalid with one field per
// bad setting and a readable Message listing them.
func newError(fields []apperr.FieldError) error {
	var b strings.Builder
	b.WriteString("invalid configuration:")

	for _, f := range fields {
		b.WriteString("\n  ")
		b.WriteString(f.Field)
		b.WriteString(": ")
		b.WriteString(describe(f))
	}

	return apperr.Invalid(b.String(), fields...)
}

func describe(f apperr.FieldError) string {
	msg, ok := messages[f.Code]
	if !ok {
		return "is invalid (" + f.Code + ")"
	}

	for name, value := range f.Params {
		msg = strings.ReplaceAll(msg, "{"+name+"}", fmt.Sprint(value))
	}

	return msg
}
