# validate

`pkg/validate` checks input and collects [apperr](../apperr/README.md) field errors. It ends in `v.Err(msg)`: nil, or an `apperr.Invalid` carrying every field error.

```go
v := validate.New()
v.String("email", in.Email).Required().Email().MaxLen(255)
v.String("name", in.Name).Required().MinLen(3)
validate.Number(v, "age", in.Age).Min(18).Max(130)
v.Check(in.Start.Before(in.End), "end", "after_start")

return v.Err("Please fix the highlighted fields.")
```

## Rules

- **One error per field.** A chain stops at its first failing rule, and a field that already has an error gets no more, from any chain or `Check`.
- **Empty passes everything but `Required`.** `""` and empty slices pass `MinLen`, `Email`, `Must`, …, so optional fields just leave out `Required`. Numbers have no "empty": zero is checked like any value.
- **Input is checked as given.** Nothing is trimmed or changed; normalize before validating if needed.
- **Codes, not text.** Errors are codes plus params (table below); the renderer picks the wording.

## Builders

| Builder                           | Methods                                                                     |
| --------------------------------- | --------------------------------------------------------------------------- |
| `v.String(field, s)`              | `Required`, `MinLen(n)`, `MaxLen(n)` (runes), `Email`, `OneOf(...)`, `Must` |
| `validate.Number(v, field, n)`    | `Min(n)`, `Max(n)`, `Must`; any int or float type                           |
| `validate.Slice(v, field, items)` | `Required`, `MinLen(n)`, `MaxLen(n)`, `Must`; the list as a whole           |

`Number` and `Slice` are functions because Go methods can't take type parameters.

Custom rules:

```go
v.String("slug", in.Slug).Required().Must(isSlug, "slug")             // one field
v.Check(in.Password == in.Confirm, "confirm", "must_match")            // across fields
```

`Must(ok, code, params...)`: `ok` returns whether the value is valid; it is not called for empty values. Any code string works.

## Codes

Use the constants, never the strings: a typo would only show up as a generic message.

| Constant        | Code        | Params    | From                                 |
| --------------- | ----------- | --------- | ------------------------------------ |
| `CodeRequired`  | `required`  |           | `String.Required`, `Slice.Required`  |
| `CodeMinLen`    | `min_len`   | `min`     | `String.MinLen`                      |
| `CodeMaxLen`    | `max_len`   | `max`     | `String.MaxLen`                      |
| `CodeEmail`     | `email`     |           | `String.Email`                       |
| `CodeOneOf`     | `one_of`    | `allowed` | `String.OneOf`                       |
| `CodeMin`       | `min`       | `min`     | `Number.Min`                         |
| `CodeMax`       | `max`       | `max`     | `Number.Max`                         |
| `CodeMinItems`  | `min_items` | `min`     | `Slice.MinLen`                       |
| `CodeMaxItems`  | `max_items` | `max`     | `Slice.MaxLen`                       |
| `CodeTaken`     | `taken`     |           | services, e.g. an email in use       |
| `CodeIncorrect` | `incorrect` |           | services, e.g. a wrong current password |

A new code gets a constant here (or in its package, like `secure.CodeCommonPassword`) and a message in `web.FieldMessage`.

## Nesting

Field names are dot paths. `v.Sub(name)` and `v.At(i)` return validators that share the same errors and prefix field names; `Check` and `Must` inside them use relative names too.

```go
addr := v.Sub("address")
addr.String("city", in.Address.City).Required()     // address.city
```

Reusable types get a `Validate` method; it doesn't know where it sits in the form:

```go
func (a Address) Validate(v *validate.Validator) {
	v.String("street", a.Street).Required()
	v.String("city", a.City).Required()
}

in.Shipping.Validate(v.Sub("shipping"))  // shipping.street, shipping.city
```

Lists: rules on the list, then each item.

```go
validate.Slice(v, "items", in.Items).Required().MaxLen(20)   // items

items := v.Sub("items")
for i, it := range in.Items {
	it.Validate(items.At(i))                                   // items.0.name
}
```

Optional nested values (nil pointers) are the caller's call: `if in.Billing != nil { … }`. Required ones: `v.Check(in.Billing != nil, "billing", "required")`.

## Other

- `v.Valid()` reports whether nothing has failed so far, e.g. to skip a database lookup.
