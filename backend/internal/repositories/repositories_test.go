package repositories

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/firestore"

	"devfest26/internal/models"
)

// Needs the Firestore emulator: FIRESTORE_EMULATOR_HOST=127.0.0.1:8923 go test ./internal/repositories
func client(t *testing.T) *firestore.Client {
	t.Helper()
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST not set")
	}
	c, err := firestore.NewClient(context.Background(), "demo-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

var seq atomic.Int64

// day returns a fresh day key, so tests never share the count shared by every user.
func day() string { return "d-" + uid() }

func uid() string { return "u" + time.Now().Format("150405.000000") + string(rune('a'+seq.Add(1)%26)) }

func TestUserDefaultsAndConsent(t *testing.T) {
	r := NewUserRepository(client(t))
	ctx, id := context.Background(), uid()
	u, err := r.Get(ctx, id)
	if err != nil || !u.ConsentAt.IsZero() || u.Renders != 0 {
		t.Fatalf("new user = %+v err=%v", u, err)
	}
	at := time.Now().Truncate(time.Millisecond)
	if err := r.SetConsent(ctx, id, at); err != nil {
		t.Fatal(err)
	}
	u, _ = r.Get(ctx, id)
	if !u.ConsentAt.Equal(at) {
		t.Fatalf("consent = %v want %v", u.ConsentAt, at)
	}
}

func TestTakeRenderStopsAtLimitAndGiveBackNeverGoesNegative(t *testing.T) {
	r := NewUserRepository(client(t))
	ctx, id := context.Background(), uid()
	for i := int64(0); i < 3; i++ {
		left, err := r.TakeRender(ctx, id, day(), 3, 1000)
		if err != nil || left != 2-i {
			t.Fatalf("take %d: left=%d err=%v", i, left, err)
		}
	}
	if _, err := r.TakeRender(ctx, id, day(), 3, 1000); !errors.Is(err, ErrCap) {
		t.Fatalf("fourth take err = %v", err)
	}
	if err := r.GiveBackRender(ctx, id, day()); err != nil {
		t.Fatal(err)
	}
	if left, err := r.TakeRender(ctx, id, day(), 3, 1000); err != nil || left != 0 {
		t.Fatalf("after give back: left=%d err=%v", left, err)
	}
	fresh := uid()
	_ = r.SetConsent(ctx, fresh, time.Now())
	if err := r.GiveBackRender(ctx, fresh, day()); err != nil {
		t.Fatal(err)
	}
	if u, _ := r.Get(ctx, fresh); u.Renders != 0 {
		t.Fatalf("renders went to %d", u.Renders)
	}
	if err := r.GiveBackRender(ctx, uid(), day()); err == nil {
		t.Fatal("give back on a missing user must error")
	}
}

func TestTakeRenderParallelNeverExceedsLimit(t *testing.T) {
	r := NewUserRepository(client(t))
	ctx, id := context.Background(), uid()
	var wg sync.WaitGroup
	var ok atomic.Int64
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.TakeRender(ctx, id, day(), 3, 1000); err == nil {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	if u, _ := r.Get(ctx, id); u.Renders != 3 || ok.Load() != 3 {
		t.Fatalf("renders=%d ok=%d, both must be 3", u.Renders, ok.Load())
	}
}

func TestLooksAreScopedByUidAndHideExpired(t *testing.T) {
	r := NewLookRepository(client(t))
	ctx := context.Background()
	alice, bob := uid(), uid()
	now := time.Now()
	id, err := r.Create(ctx, alice, models.Look{StyleID: "fade", Analysis: "{}", CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(ctx, bob, id, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other user err = %v", err)
	}
	l, err := r.Get(ctx, alice, id, now)
	if err != nil || l.ID != id || l.StyleID != "fade" {
		t.Fatalf("owner get = %+v err=%v", l, err)
	}
	if _, err := r.Get(ctx, alice, id, now.Add(2*time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired err = %v", err)
	}
	if _, err := r.Get(ctx, alice, "missing", now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v", err)
	}
}

func TestListNewestFirstSkipsExpiredAndMarkRender(t *testing.T) {
	r := NewLookRepository(client(t))
	ctx, id := context.Background(), uid()
	now := time.Now()
	old, _ := r.Create(ctx, id, models.Look{StyleID: "bob", Analysis: "{}", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)})
	recent, _ := r.Create(ctx, id, models.Look{StyleID: "fade", Analysis: "{}", CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	_, _ = r.Create(ctx, id, models.Look{StyleID: "pixie", Analysis: "{}", CreatedAt: now.Add(-time.Hour), ExpiresAt: now.Add(-time.Second)})
	if err := r.MarkRender(ctx, id, recent); err != nil {
		t.Fatal(err)
	}
	got, err := r.List(ctx, id, now)
	if err != nil || len(got) != 2 || got[0].ID != recent || got[1].ID != old || !got[0].HasRender {
		t.Fatalf("list = %+v err=%v", got, err)
	}
	if other, _ := r.List(ctx, uid(), now); len(other) != 0 {
		t.Fatalf("other user sees %d looks", len(other))
	}
}

func TestDeleteAndDeleteAll(t *testing.T) {
	r := NewLookRepository(client(t))
	ctx, id := context.Background(), uid()
	now := time.Now()
	a, _ := r.Create(ctx, id, models.Look{StyleID: "bob", Analysis: "{}", CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	b, _ := r.Create(ctx, id, models.Look{StyleID: "fade", Analysis: "{}", CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	if err := r.Delete(ctx, id, a); err != nil {
		t.Fatal(err)
	}
	ids, err := r.DeleteAll(ctx, id)
	if err != nil || len(ids) != 1 || ids[0] != b {
		t.Fatalf("delete all = %v err=%v", ids, err)
	}
	if ids, err := r.DeleteAll(ctx, id); err != nil || len(ids) != 0 {
		t.Fatalf("repeat delete all = %v err=%v", ids, err)
	}
}

func TestClosedClientSurfacesErrors(t *testing.T) {
	c := client(t)
	u, l := NewUserRepository(c), NewLookRepository(c)
	_ = c.Close()
	ctx := context.Background()
	if _, err := u.Get(ctx, "x"); err == nil {
		t.Error("user get must fail")
	}
	if err := u.SetConsent(ctx, "x", time.Now()); err == nil {
		t.Error("consent must fail")
	}
	if _, err := u.TakeRender(ctx, "x", day(), 3, 1000); err == nil || errors.Is(err, ErrCap) {
		t.Errorf("take err = %v", err)
	}
	if _, err := l.Create(ctx, "x", models.Look{}); err == nil {
		t.Error("create must fail")
	}
	if _, err := l.Get(ctx, "x", "y", time.Now()); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("get err = %v", err)
	}
	if _, err := l.List(ctx, "x", time.Now()); err == nil {
		t.Error("list must fail")
	}
	if _, err := l.DeleteAll(ctx, "x"); err == nil {
		t.Error("delete all must fail")
	}
}

func TestCorruptDocumentsSurfaceErrors(t *testing.T) {
	c := client(t)
	ctx, id := context.Background(), uid()
	u, l := NewUserRepository(c), NewLookRepository(c)
	// A user whose counter is text instead of a number.
	if _, err := c.Collection("users").Doc(id).Set(ctx, map[string]any{"renders": "many"}); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Get(ctx, id); err == nil {
		t.Error("get must fail on a corrupt user")
	}
	if _, err := u.TakeRender(ctx, id, day(), 3, 1000); err == nil || errors.Is(err, ErrCap) {
		t.Errorf("take err = %v", err)
	}
	if err := u.GiveBackRender(ctx, id, day()); err == nil {
		t.Error("give back must fail on a corrupt user")
	}
	// A look whose createdAt is text instead of a time.
	bad, err := c.Collection("users").Doc(id).Collection("looks").NewDoc(), error(nil)
	if _, err = bad.Set(ctx, map[string]any{"createdAt": "yesterday"}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Get(ctx, id, bad.ID, time.Now()); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("get err = %v", err)
	}
	if _, err := l.List(ctx, id, time.Now()); err == nil {
		t.Error("list must fail on a corrupt look")
	}
}

func TestDailyCeilingIsSharedByEveryUserAndGivenBack(t *testing.T) {
	c := client(t)
	r := NewUserRepository(c)
	ctx, d := context.Background(), day()
	alice, bob, carol := uid(), uid(), uid()
	for _, u := range []string{alice, bob} {
		if _, err := r.TakeRender(ctx, u, d, 3, 2); err != nil {
			t.Fatalf("take: %v", err)
		}
	}
	if _, err := r.TakeRender(ctx, carol, d, 3, 2); !errors.Is(err, ErrDailyCap) {
		t.Fatalf("third take of the day err = %v", err)
	}
	if u, _ := r.Get(ctx, carol); u.Renders != 0 {
		t.Fatalf("a refused take spent a render: %d", u.Renders)
	}
	// Another day is not affected.
	if _, err := r.TakeRender(ctx, carol, day(), 3, 2); err != nil {
		t.Fatalf("other day: %v", err)
	}
	// Giving one back frees a slot for the same day.
	if err := r.GiveBackRender(ctx, alice, d); err != nil {
		t.Fatal(err)
	}
	if _, err := r.TakeRender(ctx, carol, d, 3, 2); err != nil {
		t.Fatalf("after give back: %v", err)
	}
	var got models.RenderDay
	snap, err := c.Collection("renderDays").Doc(d).Get(ctx)
	if err != nil || snap.DataTo(&got) != nil || got.Count != 2 {
		t.Fatalf("day count = %d err=%v, want 2", got.Count, err)
	}
}

func TestDailyCeilingHoldsUnderParallelUsers(t *testing.T) {
	r := NewUserRepository(client(t))
	ctx, d := context.Background(), day()
	var wg sync.WaitGroup
	var ok atomic.Int64
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.TakeRender(ctx, uid(), d, 3, 3); err == nil {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 3 {
		t.Fatalf("%d users got a render, want 3", ok.Load())
	}
}

func TestCorruptDayDocumentSurfacesErrors(t *testing.T) {
	c := client(t)
	r := NewUserRepository(c)
	ctx, d := context.Background(), day()
	if _, err := c.Collection("renderDays").Doc(d).Set(ctx, map[string]any{"count": "lots"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.TakeRender(ctx, uid(), d, 3, 3); err == nil || errors.Is(err, ErrDailyCap) {
		t.Errorf("take err = %v", err)
	}
	known := uid()
	if err := r.SetConsent(ctx, known, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := r.GiveBackRender(ctx, known, d); err == nil {
		t.Error("give back must fail on a corrupt day")
	}
}
