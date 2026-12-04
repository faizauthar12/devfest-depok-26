package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
	"devfest26/internal/requests"
)

// jpeg is the smallest slice that passes the magic byte check.
var jpeg = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0}

type fakeText struct {
	calls  []string
	script []func() (string, error)
}

func (f *fakeText) Text(_ context.Context, model, _ string, _ []byte) (string, error) {
	f.calls = append(f.calls, model)
	i := len(f.calls) - 1
	if i >= len(f.script) {
		return "", errors.New("unexpected call")
	}
	return f.script[i]()
}

func ok(s string) func() (string, error)  { return func() (string, error) { return s, nil } }
func bad(e string) func() (string, error) { return func() (string, error) { return "", errors.New(e) } }

const good = `{"faceShape":"oval","hairType":"wavy","hairTexture":"medium","hairDensity":"thick","picks":[` +
	`{"styleId":"curtains","reason":"a"},{"styleId":"made_up","reason":"b"},{"styleId":"quiff","reason":"c"},` +
	`{"styleId":"curtains","reason":"dup"},{"styleId":"fade","reason":"d"},{"styleId":"crew_cut","reason":"e"}]}`

func newSvc(t *testing.T, f *fakeText) IAnalyzeService {
	t.Helper()
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := NewAnalyzeService(f, c, NewLimiter(5*time.Second), "gemma", "flash").(*analyzeService)
	s.backoff = 0
	return s
}

func code(err error) int {
	var a *apperr.AppError
	if errors.As(err, &a) {
		return a.Code
	}
	return 0
}

func TestAnalyzeDropsUnknownAndDuplicateStylesAndCapsAtThree(t *testing.T) {
	f := &fakeText{script: []func() (string, error){ok(good)}}
	a, err := newSvc(t, f).Analyze(context.Background(), "u1", "men", jpeg, requests.Measure{FaceRatio: 0.8, JawRatio: 0.8})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range a.Picks {
		ids = append(ids, p.StyleID)
	}
	want := []string{"curtains", "quiff", "fade"}
	if len(ids) != 3 || ids[0] != want[0] || ids[1] != want[1] || ids[2] != want[2] {
		t.Fatalf("picks = %v, want %v", ids, want)
	}
}

func TestAnalyzeFiltersByGender(t *testing.T) {
	// "bob" is a women's style: with filter men it must be dropped, and no valid pick is left.
	only := `{"faceShape":"oval","hairType":"wavy","hairTexture":"fine","hairDensity":"thin","picks":[{"styleId":"bob","reason":"x"}]}`
	f := &fakeText{script: []func() (string, error){ok(only), ok(only), ok(only)}}
	_, err := newSvc(t, f).Analyze(context.Background(), "u1", "men", jpeg, requests.Measure{FaceRatio: 0.8, JawRatio: 0.8})
	if code(err) != apperr.CodeModelFailed {
		t.Fatalf("code = %d, want %d", code(err), apperr.CodeModelFailed)
	}
}

func TestAnalyzeRetriesPrimaryThenFallsBack(t *testing.T) {
	f := &fakeText{script: []func() (string, error){bad("503"), bad("503"), ok(good)}}
	if _, err := newSvc(t, f).Analyze(context.Background(), "u1", "all", jpeg, requests.Measure{FaceRatio: 0.8, JawRatio: 0.8}); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 3 || f.calls[0] != "gemma" || f.calls[1] != "gemma" || f.calls[2] != "flash" {
		t.Fatalf("calls = %v", f.calls)
	}
}

func TestAnalyzeRejectsBadEnumThenRecovers(t *testing.T) {
	badEnum := `{"faceShape":"cube","hairType":"wavy","hairTexture":"fine","hairDensity":"thin","picks":[{"styleId":"fade","reason":"x"}]}`
	f := &fakeText{script: []func() (string, error){ok(badEnum), ok(good)}}
	a, err := newSvc(t, f).Analyze(context.Background(), "u1", "all", jpeg, requests.Measure{FaceRatio: 0.8, JawRatio: 0.8})
	if err != nil || a.FaceShape != "oval" {
		t.Fatalf("err=%v a=%v", err, a)
	}
}

func TestAnalyzeAcceptsFencedJSON(t *testing.T) {
	f := &fakeText{script: []func() (string, error){ok("```json\n" + good + "\n```")}}
	if _, err := newSvc(t, f).Analyze(context.Background(), "u1", "all", jpeg, requests.Measure{FaceRatio: 0.8, JawRatio: 0.8}); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyzeTrustBoundary(t *testing.T) {
	m := requests.Measure{FaceRatio: 0.8, JawRatio: 0.8}
	cases := []struct {
		name   string
		gender string
		img    []byte
		m      requests.Measure
	}{
		{"bad filter", "robots", jpeg, m},
		{"not a jpeg", "all", []byte("GIF89a....."), m},
		{"ratio out of range", "all", jpeg, requests.Measure{FaceRatio: 9, JawRatio: 0.8}},
	}
	for _, c := range cases {
		f := &fakeText{}
		_, err := newSvc(t, f).Analyze(context.Background(), "u1", c.gender, c.img, c.m)
		if code(err) != apperr.CodeBadRequest || len(f.calls) != 0 {
			t.Errorf("%s: code=%d calls=%d", c.name, code(err), len(f.calls))
		}
	}
}

func TestAnalyzeRateLimitPerUser(t *testing.T) {
	f := &fakeText{script: []func() (string, error){ok(good), ok(good)}}
	s := newSvc(t, f)
	m := requests.Measure{FaceRatio: 0.8, JawRatio: 0.8}
	if _, err := s.Analyze(context.Background(), "u1", "all", jpeg, m); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Analyze(context.Background(), "u1", "all", jpeg, m); code(err) != apperr.CodeTooSoon {
		t.Fatalf("second call code = %d", code(err))
	}
	if _, err := s.Analyze(context.Background(), "u2", "all", jpeg, m); err != nil {
		t.Fatalf("other user must not be limited: %v", err)
	}
}
