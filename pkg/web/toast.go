package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Toast is a short message shown in the corner of the page.
type Toast struct {
	Kind ToastKind `json:"k"`
	Text string    `json:"t"`
}

// ToastKind is how a Toast looks and behaves: success and info hide by
// themselves, warnings and errors stay until closed.
type ToastKind string

const (
	Success ToastKind = "success"
	Info    ToastKind = "info"
	Warning ToastKind = "warning"
	Error   ToastKind = "error"
)

type flashKey struct{}

// LoadFlash middleware reads the toasts a Redirect left in the flash cookie
// and clears it. Only full page loads (GET, not Datastar) take them, since
// those are what show them; read them with Flashes. A cookie that fails to
// verify is dropped.
func (rn *Renderer) LoadFlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(flashCookie)
		if err != nil || r.Method != http.MethodGet || IsDatastar(r) {
			next.ServeHTTP(w, r)

			return
		}

		http.SetCookie(w, flashCookieWith("", -1))

		var toasts []Toast

		data, ok := rn.flash.Verify(c.Value)
		if !ok || json.Unmarshal(data, &toasts) != nil {
			rn.log.DebugContext(r.Context(), "flash cookie dropped")
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), flashKey{}, toasts)))
	})
}

// Flashes are the toasts LoadFlash found for this page.
func Flashes(ctx context.Context) []Toast {
	toasts, _ := ctx.Value(flashKey{}).([]Toast)

	return toasts
}

// setFlash leaves toasts for the next page; toasts without text are none.
func (rn *Renderer) setFlash(w http.ResponseWriter, toasts []Toast) {
	keep := make([]Toast, 0, len(toasts))
	for _, t := range toasts {
		if t.Text != "" {
			keep = append(keep, t)
		}
	}

	if len(keep) == 0 {
		return
	}

	data, _ := json.Marshal(keep)
	http.SetCookie(w, flashCookieWith(rn.flash.Sign(data), int(flashMaxAge.Seconds())))
}

func flashCookieWith(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     flashCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

// back is where Notify sends a plain request: the path of the page it came
// from on this site (never another site), or "/".
func back(r *http.Request) string {
	ref, err := url.Parse(r.Referer())
	if err != nil || ref.Host != r.Host || ref.Path == "" {
		return "/"
	}

	return ref.RequestURI()
}
