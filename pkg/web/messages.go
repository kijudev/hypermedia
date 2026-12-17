package web

import (
	"fmt"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/secure"
	"hypermedia/pkg/validate"
)

// FieldMessage is the English text for a field error, the Renderer's
// default FieldText. New codes get a case here; an app that translates
// passes its own FieldText instead.
func FieldMessage(f apperr.FieldError) string {
	switch f.Code {
	case validate.CodeRequired:
		return "This field is required."
	case validate.CodeMinLen:
		return fmt.Sprintf("Must be at least %v characters.", f.Params["min"])
	case validate.CodeMaxLen:
		return fmt.Sprintf("Must be at most %v characters.", f.Params["max"])
	case validate.CodeEmail:
		return "Enter a valid email address."
	case validate.CodeOneOf:
		return fmt.Sprintf("Must be one of: %v.", f.Params["allowed"])
	case validate.CodeMin:
		return fmt.Sprintf("Must be at least %v.", f.Params["min"])
	case validate.CodeMax:
		return fmt.Sprintf("Must be at most %v.", f.Params["max"])
	case validate.CodeMinItems:
		return fmt.Sprintf("Choose at least %v.", f.Params["min"])
	case validate.CodeMaxItems:
		return fmt.Sprintf("Choose at most %v.", f.Params["max"])
	case validate.CodeTaken:
		return "This is already taken."
	case validate.CodeIncorrect:
		return "This is incorrect."
	case secure.CodeCommonPassword:
		return "This password is too common. Pick something less guessable."
	case secure.CodeContainsEmail:
		return "The password must not contain your email address."
	default:
		return fallbackFieldMessage
	}
}
