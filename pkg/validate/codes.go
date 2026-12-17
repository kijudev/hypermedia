package validate

// Field error codes, with their params. Clients and renderers match on
// them (web.FieldMessage turns them into text), so they never change.
const (
	CodeRequired  = "required"
	CodeMinLen    = "min_len"   // min: characters
	CodeMaxLen    = "max_len"   // max: characters
	CodeEmail     = "email"     // not a bare address like a@b.c
	CodeOneOf     = "one_of"    // allowed: the values
	CodeMin       = "min"       // min
	CodeMax       = "max"       // max
	CodeMinItems  = "min_items" // min
	CodeMaxItems  = "max_items" // max
	CodeTaken     = "taken"     // already used, e.g. an email
	CodeIncorrect = "incorrect" // doesn't match what is stored, e.g. a current password
)
