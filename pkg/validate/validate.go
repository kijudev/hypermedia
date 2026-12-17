// Package validate checks input and collects apperr field errors.
//
//	v := validate.New()
//	v.String("email", in.Email).Required().Email()
//	validate.Number(v, "age", in.Age).Min(18)
//	in.Address.Validate(v.Sub("address"))
//
//	return v.Err("Please fix the highlighted fields.")
//
// Rules:
//   - Each field gets at most one error: the first rule that fails wins.
//   - Empty values pass every rule except Required, so optional fields work.
//   - Input is checked as given, never trimmed or changed.
package validate

import (
	"strconv"

	"hypermedia/pkg/apperr"
)

// Validator collects field errors. Validators made by Sub and At share the
// errors of the one they came from and prefix field names with a dot path.
type Validator struct {
	fields *apperr.Fields
	prefix string
}

func New() *Validator {
	return &Validator{fields: &apperr.Fields{}}
}

// Sub returns a validator for a nested object: fields become "name.field".
func (v *Validator) Sub(name string) *Validator {
	return &Validator{fields: v.fields, prefix: v.path(name)}
}

// At returns a validator for a list item: fields become "prefix.i.field".
func (v *Validator) At(i int) *Validator {
	return v.Sub(strconv.Itoa(i))
}

// Check adds an error for field when ok is false; for rules that span
// several fields or need outside state.
func (v *Validator) Check(ok bool, field, code string, params ...any) {
	if !ok {
		v.add(field, code, params...)
	}
}

// Valid reports whether no errors were recorded so far.
func (v *Validator) Valid() bool {
	return len(*v.fields) == 0
}

// Err returns nil or an apperr.Invalid with every field error; msg is for
// problems with the input as a whole.
func (v *Validator) Err(msg string) error {
	return v.fields.Err(msg)
}

func (v *Validator) path(field string) string {
	if v.prefix == "" {
		return field
	}

	return v.prefix + "." + field
}

// add records an error unless the field already has one.
func (v *Validator) add(field, code string, params ...any) {
	path := v.path(field)
	if v.fields.Has(path) {
		return
	}

	v.fields.Add(path, code, params...)
}
