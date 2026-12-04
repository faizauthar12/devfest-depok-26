package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
	"devfest26/internal/models"
	"devfest26/internal/repositories"
	"devfest26/internal/requests"
)

var boom = errors.New("boom")

// failUsers fails every call, except where a field lets one through.
type failUsers struct {
	*fakeUsers
	failGet, failConsent, failTake bool
}

func (f failUsers) Get(c context.Context, u string) (models.User, error) {
	if f.failGet {
		return models.User{}, boom
	}
	return f.fakeUsers.Get(c, u)
}
func (f failUsers) SetConsent(c context.Context, u string, at time.Time) error {
	if f.failConsent {
		return boom
	}
	return f.fakeUsers.SetConsent(c, u, at)
}
func (f failUsers) TakeRender(c context.Context, u, day string, l, d int64) (int64, error) {
	if f.failTake {
		return 0, boom
	}
	return f.fakeUsers.TakeRender(c, u, day, l, d)
}

type failLooks struct {
	*fakeLooks
	failCreate, failList, failGet, failDelete, failDeleteAll, failMark bool
	ids                                                                []string
}

func (f failLooks) Create(c context.Context, u string, l models.Look) (string, error) {
	if f.failCreate {
		return "", boom
	}
	return f.fakeLooks.Create(c, u, l)
}
func (f failLooks) List(c context.Context, u string, n time.Time) ([]models.Look, error) {
	if f.failList {
		return nil, boom
	}
	return f.fakeLooks.List(c, u, n)
}
func (f failLooks) Get(c context.Context, u, id string, n time.Time) (models.Look, error) {
	if f.failGet {
		return models.Look{}, boom
	}
	return f.fakeLooks.Get(c, u, id, n)
}
func (f failLooks) Delete(c context.Context, u, id string) error {
	if f.failDelete {
		return boom
	}
	return f.fakeLooks.Delete(c, u, id)
}
func (f failLooks) DeleteAll(c context.Context, u string) ([]string, error) {
	if f.failDeleteAll {
		return nil, boom
	}
	return f.ids, nil
}
func (f failLooks) MarkRender(c context.Context, u, id string) error {
	if f.failMark {
		return boom
	}
	return f.fakeLooks.MarkRender(c, u, id)
}

type failStore struct {
	*fakeStore
	failPut, failDelete bool
}

func (f failStore) Put(c context.Context, u, id, k string, b []byte) error {
	if f.failPut {
		return boom
	}
	return f.fakeStore.Put(c, u, id, k, b)
}
func (f failStore) DeleteLook(c context.Context, u, id string) error {
	if f.failDelete {
		return boom
	}
	return f.fakeStore.DeleteLook(c, u, id)
}

func parts() (*fakeUsers, *fakeLooks, *fakeStore, *catalog.Catalog) {
	c, _ := catalog.Load()
	return &fakeUsers{consent: time.Now()}, &fakeLooks{looks: map[string]models.Look{}}, &fakeStore{objs: map[string][]byte{}}, c
}

func want(t *testing.T, name string, err error, c int) {
	t.Helper()
	if code(err) != c {
		t.Errorf("%s: code = %d, want %d (%v)", name, code(err), c, err)
	}
}

func TestLookServiceStorageFailures(t *testing.T) {
	ctx := context.Background()
	u, l, s, c := parts()
	good := func() ILookService { return NewLookService(u, l, s, c, time.Hour) }

	want(t, "consent", NewLookService(failUsers{fakeUsers: u, failConsent: true}, l, s, c, time.Hour).Consent(ctx, "a"), apperr.CodeInternal)
	_, err := NewLookService(failUsers{fakeUsers: u, failGet: true}, l, s, c, time.Hour).Save(ctx, "a", "fade", "{}", jpeg)
	want(t, "save user read", err, apperr.CodeInternal)
	_, err = NewLookService(u, failLooks{fakeLooks: l, failCreate: true}, s, c, time.Hour).Save(ctx, "a", "fade", "{}", jpeg)
	want(t, "save create", err, apperr.CodeInternal)
	_, err = good().Save(ctx, "a", "fade", "", jpeg)
	want(t, "empty analysis", err, apperr.CodeBadRequest)

	// The image write fails, so the document must be removed again.
	_, err = NewLookService(u, l, failStore{fakeStore: s, failPut: true}, c, time.Hour).Save(ctx, "a", "fade", "{}", jpeg)
	want(t, "save put", err, apperr.CodeInternal)
	if len(l.looks) != 0 {
		t.Errorf("rollback left %d documents", len(l.looks))
	}
	// Rollback itself fails: still reports the original error.
	_, err = NewLookService(u, failLooks{fakeLooks: l, failDelete: true}, failStore{fakeStore: s, failPut: true}, c, time.Hour).Save(ctx, "a", "fade", "{}", jpeg)
	want(t, "save put + rollback", err, apperr.CodeInternal)
}

func TestLookServiceReadAndDeleteFailures(t *testing.T) {
	ctx := context.Background()
	u, l, s, c := parts()
	svc := NewLookService(u, l, s, c, time.Hour)
	id, _ := svc.Save(ctx, "a", "fade", "{}", jpeg)

	_, err := NewLookService(u, failLooks{fakeLooks: l, failList: true}, s, c, time.Hour).List(ctx, "a")
	want(t, "list", err, apperr.CodeInternal)
	if got, err := svc.List(ctx, "a"); err != nil || got != nil {
		t.Errorf("list = %v err=%v", got, err)
	}
	_, err = NewLookService(u, failLooks{fakeLooks: l, failGet: true}, s, c, time.Hour).Look(ctx, "a", id)
	want(t, "look", err, apperr.CodeInternal)
	_, err = svc.Image(ctx, "a", id, "render")
	want(t, "image missing", err, apperr.CodeNotFound)

	want(t, "delete store", NewLookService(u, l, failStore{fakeStore: s, failDelete: true}, c, time.Hour).Delete(ctx, "a", id), apperr.CodeInternal)
	want(t, "delete doc", NewLookService(u, failLooks{fakeLooks: l, failDelete: true}, s, c, time.Hour).Delete(ctx, "a", id), apperr.CodeInternal)
	want(t, "delete other user's look", svc.Delete(ctx, "b", id), apperr.CodeNotFound)

	want(t, "delete all list", NewLookService(u, failLooks{fakeLooks: l, failDeleteAll: true}, s, c, time.Hour).DeleteAll(ctx, "a"), apperr.CodeInternal)
	want(t, "delete all store", NewLookService(u, failLooks{fakeLooks: l, ids: []string{"x"}}, failStore{fakeStore: s, failDelete: true}, c, time.Hour).DeleteAll(ctx, "a"), apperr.CodeInternal)
	if err := NewLookService(u, failLooks{fakeLooks: l, ids: []string{"x", "y"}}, s, c, time.Hour).DeleteAll(ctx, "a"); err != nil {
		t.Errorf("delete all: %v", err)
	}
}

func TestRenderServiceFailures(t *testing.T) {
	ctx := context.Background()
	u, l, s, c := parts()
	mk := func(us repositories.IUserRepository, lk repositories.ILookRepository, st ImageStore, m ImageModel) IRenderService {
		return NewRenderService(us, lk, NewLookService(us, lk, st, c, time.Hour), st, m, c, "img", 3, 100)
	}
	img := &fakeImage{out: pngBytes()}
	id, _ := NewLookService(u, l, s, c, time.Hour).Save(ctx, "a", "fade", "{}", jpeg)

	_, err := mk(u, l, s, img).Render(ctx, "a", "nope", jpeg)
	want(t, "missing look", err, apperr.CodeNotFound)
	_, err = mk(failUsers{fakeUsers: u, failTake: true}, l, s, img).Render(ctx, "a", id, jpeg)
	want(t, "take error", err, apperr.CodeInternal)
	_, err = mk(u, l, s, &fakeImage{out: []byte("not an image")}).Render(ctx, "a", id, jpeg)
	want(t, "undecodable output", err, apperr.CodeRenderFailed)
	_, err = mk(u, l, failStore{fakeStore: s, failPut: true}, img).Render(ctx, "a", id, jpeg)
	want(t, "store put", err, apperr.CodeRenderFailed)
	_, err = mk(u, failLooks{fakeLooks: l, failMark: true}, s, img).Render(ctx, "a", id, jpeg)
	want(t, "mark render", err, apperr.CodeRenderFailed)
	if u.renders != 0 {
		t.Errorf("counter = %d after failures, want 0", u.renders)
	}

	// An unknown style on a stored look must not spend a render.
	l.looks[key("a", "legacy")] = models.Look{StyleID: "mullet9000", ExpiresAt: time.Now().Add(time.Hour)}
	_, err = mk(u, l, s, img).Render(ctx, "a", "legacy", jpeg)
	want(t, "unknown style", err, apperr.CodeBadRequest)
	if u.renders != 0 {
		t.Errorf("counter = %d, want 0", u.renders)
	}
}

func TestAnalyzeContextCancelledStopsRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f := &fakeText{script: []func() (string, error){bad("cancelled")}}
	_, err := newSvc(t, f).Analyze(ctx, "u1", "all", jpeg, requests.Measure{FaceRatio: 0.8, JawRatio: 0.8})
	want(t, "cancelled", err, apperr.CodeModelFailed)
	if len(f.calls) != 1 {
		t.Errorf("calls = %d, want 1", len(f.calls))
	}
}

func TestAnalyzeEveryAttemptFailsAndHelpers(t *testing.T) {
	f := &fakeText{script: []func() (string, error){bad("a"), bad("b"), bad("c")}}
	_, err := newSvc(t, f).Analyze(context.Background(), "u1", "all", jpeg, requests.Measure{FaceRatio: 0.8, JawRatio: 0.8})
	want(t, "all fail", err, apperr.CodeModelFailed)

	fh := 0.12
	m := requests.Measure{FaceRatio: 0.8, JawRatio: 0.8, ForeheadRatio: &fh}
	if p := buildPrompt(nil, m); len(p) == 0 {
		t.Error("empty prompt")
	}
	c, _ := catalog.Load()
	// 300 two-byte characters must be cut to 200 characters, not 200 bytes.
	long := `{"faceShape":"oval","hairType":"wavy","hairTexture":"fine","hairDensity":"thin","picks":[{"styleId":"fade","reason":"` + strings.Repeat("é", 300) + `"}]}`
	if a, ok := parse(long, c.Styles); !ok || len([]rune(a.Picks[0].Reason)) != 200 {
		t.Errorf("reason not cut to 200 characters: ok=%v", ok)
	}
	if _, ok := parse("not json", c.Styles); ok {
		t.Error("garbage parsed")
	}
	if _, ok := parse(`{"faceShape":"oval","hairType":"wavy","hairTexture":"fine","hairDensity":"thin","picks":[]}`, c.Styles); ok {
		t.Error("no picks accepted")
	}
}

func TestLimiterPrunesOldKeys(t *testing.T) {
	now := time.Now()
	l := NewLimiter(time.Second)
	l.now = func() time.Time { return now }
	for i := 0; i < 2100; i++ {
		l.Allow(string(rune(i + 1000)))
	}
	now = now.Add(time.Minute)
	l.Allow("fresh")
	if len(l.last) > 2 {
		t.Errorf("limiter kept %d keys", len(l.last))
	}
}

func TestAnApperrAndWrap(t *testing.T) {
	if got := apperr.As(boom); got.Code != apperr.CodeInternal || got.Msg != "Something Went Wrong" {
		t.Errorf("as = %+v", got)
	}
	e := apperr.NewError(apperr.CodeRenderCap, "x", boom)
	if e.Status() != 429 || !errors.Is(e, boom) || e.Error() == "" {
		t.Errorf("status %d", e.Status())
	}
	if apperr.NewError(7, "x", nil).Status() != 500 || apperr.NewError(7, "x", nil).Error() == "" {
		t.Error("short code must map to 500")
	}
}

type failGiveBack struct{ *fakeUsers }

func (failGiveBack) GiveBackRender(context.Context, string, string) error { return boom }

func TestRenderFailureStillReportsWhenGiveBackFails(t *testing.T) {
	u, l, s, c := parts()
	us := failGiveBack{u}
	ls := NewLookService(us, l, s, c, time.Hour)
	id, _ := ls.Save(context.Background(), "a", "fade", "{}", jpeg)
	r := NewRenderService(us, l, ls, s, &fakeImage{err: boom}, c, "img", 3, 100)
	_, err := r.Render(context.Background(), "a", id, jpeg)
	want(t, "render + give back", err, apperr.CodeRenderFailed)
}

func TestSleepStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	sleep(ctx, time.Minute)
	if time.Since(start) > time.Second {
		t.Error("sleep ignored cancellation")
	}
}
