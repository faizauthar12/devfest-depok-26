package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"devfest26/internal/apperr"
	"devfest26/internal/responses"
)

// RespondOK writes a flat JSON body.
func RespondOK(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// RespondError maps an error to its HTTP status. 5xx bodies hide the cause.
func RespondError(w http.ResponseWriter, r *http.Request, err error) {
	a := apperr.As(err)
	st := a.Status()
	msg := a.Msg
	if st >= 500 && st != 502 {
		msg = "Something Went Wrong"
	}
	if st >= 500 {
		slog.Error("request failed", "path", r.URL.Path, "code", a.Code, "err", a)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(st)
	_ = json.NewEncoder(w).Encode(responses.ErrorBody{Error: msg, Code: a.Code})
}
