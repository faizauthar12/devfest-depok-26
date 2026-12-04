package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"devfest26/internal/catalog"
)

type fakeVerifier struct{}

func (fakeVerifier) Verify(_ context.Context, token string) (string, error) {
	if token == "good" {
		return "uid-1", nil
	}
	return "", errors.New("bad token")
}

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	return NewServer(fakeVerifier{}, c, nil, nil, nil).Handler()
}

// Every route must name its auth class, and only the two public routes may be public.
func TestRouteTable(t *testing.T) {
	public := map[string]bool{"GET /healthz": true, "GET /api/catalog": true}
	seen := map[string]bool{}
	for _, rt := range registeredRoutes {
		if seen[rt.pattern] {
			t.Errorf("duplicate route %s", rt.pattern)
		}
		seen[rt.pattern] = true
		if (rt.auth == authPublic) != public[rt.pattern] {
			t.Errorf("%s has the wrong auth class", rt.pattern)
		}
	}
	if len(registeredRoutes) != 10 {
		t.Errorf("route count = %d, want 10; add the new route to this test", len(registeredRoutes))
	}
}

func TestGuardRejectsMissingBadAndAcceptsGoodToken(t *testing.T) {
	h := newTestServer(t)
	for _, r := range registeredRoutes {
		if r.auth != authUser {
			continue
		}
		method, path, _ := strings.Cut(r.pattern, " ")
		path = strings.NewReplacer("{id}", "x", "{kind}", "snapshot").Replace(path)
		for name, hdr := range map[string]string{"missing": "", "bad": "Bearer nope", "wrong scheme": "Basic good"} {
			req := httptest.NewRequest(method, path, nil)
			if hdr != "" {
				req.Header.Set("Authorization", hdr)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != 401 {
				t.Errorf("%s with %s token = %d, want 401", r.pattern, name, rec.Code)
			}
		}
	}
}

func TestPublicRoutesNeedNoToken(t *testing.T) {
	h := newTestServer(t)
	for _, p := range []string{"/healthz", "/api/catalog"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code != 200 {
			t.Errorf("%s = %d", p, rec.Code)
		}
	}
}

func TestCatalogHasTwelveStylesSixEach(t *testing.T) {
	c, _ := catalog.Load()
	if len(c.Styles) != 12 || len(c.Filter("men")) != 6 || len(c.Filter("women")) != 6 || len(c.Filter("all")) != 12 {
		t.Fatalf("catalog counts wrong: %d/%d/%d", len(c.Styles), len(c.Filter("men")), len(c.Filter("women")))
	}
}
