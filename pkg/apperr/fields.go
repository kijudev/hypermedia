package apperr

// FieldError is a problem with one input, as a code plus parameters, not
// text: whoever renders it (a template, the client via JSON) decides the
// wording. Field is a dot path for nested input, e.g. "items.0.name".
type FieldError struct {
	Field  string         `json:"field"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// Field builds a FieldError; params are key/value pairs, like slog:
//
//	apperr.Field("name", "min_len", "min", 3)
func Field(field, code string, params ...any) FieldError {
	fe := FieldError{Field: field, Code: code}
	if len(params) == 0 {
		return fe
	}

	if len(params)%pairLen != 0 {
		panic("apperr.Field: params must be key/value pairs")
	}

	fe.Params = make(map[string]any, len(params)/pairLen)
	for i := 0; i < len(params); i += pairLen {
		key, ok := params[i].(string)
		if !ok {
			panic("apperr.Field: param keys must be strings")
		}

		fe.Params[key] = params[i+1]
	}

	return fe
}

// Fields collects field errors, in the order they were added.
type Fields []FieldError

func (fs *Fields) Add(field, code string, params ...any) {
	*fs = append(*fs, Field(field, code, params...))
}

// Has reports whether field already has an error.
func (fs Fields) Has(field string) bool {
	for _, f := range fs {
		if f.Field == field {
			return true
		}
	}

	return false
}

// Err returns nil when there are no field errors, otherwise an Invalid
// error carrying them; msg is for problems with the input as a whole.
func (fs Fields) Err(msg string) error {
	if len(fs) == 0 {
		return nil
	}

	return Invalid(msg, fs...)
}
