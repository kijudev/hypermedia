package unit

import (
	"testing"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/validate"
)

type address struct{ Street, City string }

func (a address) Validate(v *validate.Validator) {
	v.String("street", a.Street).Required()
	v.String("city", a.City).Required().MinLen(2)
}

func TestValidate(t *testing.T) {
	v := validate.New()
	v.String("email", "nope").Required().Email().MaxLen(2) // only the first failure counts
	v.String("nick", "").MinLen(3).Email()                 // optional: empty passes
	v.String("name", "żó").MinLen(2)                       // runes, not bytes
	validate.Number(v, "age", 0).Min(18)                   // zero is a value
	address{City: "X"}.Validate(v.Sub("address"))
	v.Sub("items").At(1).String("sku", "").Required()
	v.Check(false, "email", "taken") // email already has an error

	e, ok := apperr.As(v.Err("Fix the form."))
	if !ok || e.Kind != apperr.KindInvalid {
		t.Fatalf("want an Invalid apperr, got %v", e)
	}

	want := []string{"email:email", "age:min", "address.street:required", "address.city:min_len", "items.1.sku:required"}
	if len(e.Fields) != len(want) {
		t.Fatalf("fields = %+v", e.Fields)
	}

	for i, f := range e.Fields {
		if got := f.Field + ":" + f.Code; got != want[i] {
			t.Errorf("field %d = %s, want %s", i, got, want[i])
		}
	}

	if validate.New().Err("x") != nil {
		t.Error("no failures should mean nil")
	}
}
