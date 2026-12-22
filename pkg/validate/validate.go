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

func (v *Validator) Sub(name string) *Validator {
	return &Validator{fields: v.fields, prefix: v.path(name)}
}

func (v *Validator) At(i int) *Validator {
	return v.Sub(strconv.Itoa(i))
}

func (v *Validator) Check(ok bool, field, code string, params ...any) {
	if !ok {
		v.add(field, code, params...)
	}
}

func (v *Validator) Valid() bool {
	return len(*v.fields) == 0
}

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
