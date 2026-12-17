package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/starfederation/datastar-go/datastar"

	"hypermedia/pkg/apperr"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/web"
)

const (
	// errorSlotClass marks every error slot; a response clears their
	// contents before filling the failing ones.
	errorSlotClass = "error-slot"

	// formErrorID is the id of the form-level error slot.
	formErrorID = "form-error"
)

// fieldErrorID is the id of field's error slot, e.g. "error-items.0.name".
func fieldErrorID(field string) string {
	return "error-" + field
}

// errorRenderer writes an error the way the request wants it: patches for
// Datastar, an HTML page for browsers, JSON otherwise. Server errors are
// logged with their details; users only ever see the safe message.
type errorRenderer struct {
	log *slog.Logger
}

func (e errorRenderer) render(w http.ResponseWriter, r *http.Request, err error) {
	ctx := r.Context()

	switch status := web.Status(err); {
	case errors.Is(err, web.ErrPanic):
		// already logged by web.Recover, with its stack
	case status >= http.StatusInternalServerError:
		e.log.ErrorContext(ctx, "request failed", "status", status, logging.Err(err))
	default:
		e.log.DebugContext(ctx, "request rejected", "status", status, logging.Err(err))
	}

	switch {
	case web.IsDatastar(r):
		e.patch(w, r, err)
	case strings.Contains(r.Header.Get("Accept"), "text/html"):
		e.page(w, r, err)
	default:
		web.WriteJSONError(w, err)
	}
}

// patch clears every error slot on the page, then fills the form slot and
// the slots of failing fields. The status is 200: Datastar ignores the body
// of any other.
func (e errorRenderer) patch(w http.ResponseWriter, r *http.Request, err error) {
	sse := datastar.NewSSE(w, r)

	patches := []error{
		sse.RemoveElement("." + errorSlotClass + " > *"),
		sse.PatchElementTempl(errorSlot(formErrorID, web.Message(err))),
	}

	for _, f := range web.Fields(err) {
		patches = append(patches, sse.PatchElementTempl(errorSlot(fieldErrorID(f.Field), fieldMessage(f))))
	}

	if err := errors.Join(patches...); err != nil {
		e.log.DebugContext(r.Context(), "patch error", logging.Err(err)) // client gone
	}
}

func (e errorRenderer) page(w http.ResponseWriter, r *http.Request, err error) {
	status := web.Status(err)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if err := errorPage(status, web.Message(err), web.RequestIDFrom(r.Context())).Render(r.Context(), w); err != nil {
		e.log.DebugContext(r.Context(), "render error page", logging.Err(err))
	}
}

// fieldMessage is the English text for a field error code. New codes go
// here; this is where translation will hook in.
func fieldMessage(f apperr.FieldError) string {
	switch f.Code {
	case "required":
		return "This field is required."
	case "min_len":
		return fmt.Sprintf("Must be at least %v characters.", f.Params["min"])
	case "max_len":
		return fmt.Sprintf("Must be at most %v characters.", f.Params["max"])
	case "email":
		return "Enter a valid email address."
	case "one_of":
		return fmt.Sprintf("Must be one of: %v.", f.Params["allowed"])
	case "min":
		return fmt.Sprintf("Must be at least %v.", f.Params["min"])
	case "max":
		return fmt.Sprintf("Must be at most %v.", f.Params["max"])
	case "min_items":
		return fmt.Sprintf("Choose at least %v.", f.Params["min"])
	case "max_items":
		return fmt.Sprintf("Choose at most %v.", f.Params["max"])
	case "taken":
		return "This is already taken."
	case "incorrect":
		return "This is incorrect."
	case "common":
		return "This password is too common. Pick something less guessable."
	case "contains_email":
		return "The password must not contain your email address."
	default:
		return "This value is not valid."
	}
}
