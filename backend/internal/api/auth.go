package api

import (
	"context"
	"net/http"
	"strings"

	"devfest26/internal/apperr"
)

type routeAuth int

const (
	authPublic routeAuth = iota
	authUser
)

// TokenVerifier turns a bearer token into a uid. Any error means no access.
type TokenVerifier interface {
	Verify(ctx context.Context, token string) (uid string, err error)
}

type ctxKey struct{}

// uidFrom returns the uid placed by the guard. It is never read from the body or path.
func uidFrom(r *http.Request) string {
	u, _ := r.Context().Value(ctxKey{}).(string)
	return u
}

func guard(auth routeAuth, v TokenVerifier, h http.HandlerFunc) http.HandlerFunc {
	if auth == authPublic {
		return h
	}
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			RespondError(w, r, apperr.NewError(apperr.CodeUnauthorized, "Sign in required", nil))
			return
		}
		uid, err := v.Verify(r.Context(), token)
		if err != nil || uid == "" {
			RespondError(w, r, apperr.NewError(apperr.CodeUnauthorized, "Sign in required", err))
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, uid)))
	}
}
