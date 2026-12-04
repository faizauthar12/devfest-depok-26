package services

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"sync"
	"testing"
	"time"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
	"devfest26/internal/models"
	"devfest26/internal/repositories"
)

type fakeUsers struct {
	mu      sync.Mutex
	renders int64
	days    map[string]int64
	consent time.Time
}

func (f *fakeUsers) Get(context.Context, string) (models.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return models.User{Renders: f.renders, ConsentAt: f.consent}, nil
}
func (f *fakeUsers) SetConsent(_ context.Context, _ string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.consent = at
	return nil
}
func (f *fakeUsers) TakeRender(_ context.Context, _, day string, limit, dailyLimit int64) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.renders >= limit {
		return 0, repositories.ErrCap
	}
	if f.days[day] >= dailyLimit {
		return 0, repositories.ErrDailyCap
	}
	if f.days == nil {
		f.days = map[string]int64{}
	}
	f.renders++
	f.days[day]++
	return limit - f.renders, nil
}
func (f *fakeUsers) GiveBackRender(_ context.Context, _, day string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.renders = max(f.renders-1, 0)
	f.days[day] = max(f.days[day]-1, 0)
	return nil
}

type fakeLooks struct {
	mu    sync.Mutex
	looks map[string]models.Look // key uid/id
}

func key(uid, id string) string { return uid + "/" + id }
func (f *fakeLooks) Create(_ context.Context, uid string, l models.Look) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := "L" + time.Now().Format("150405.000000")
	f.looks[key(uid, id)] = l
	return id, nil
}
func (f *fakeLooks) Get(_ context.Context, uid, id string, now time.Time) (models.Look, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.looks[key(uid, id)]
	if !ok || !l.ExpiresAt.After(now) {
		return l, repositories.ErrNotFound
	}
	l.ID = id
	return l, nil
}
func (f *fakeLooks) List(_ context.Context, uid string, now time.Time) ([]models.Look, error) {
	return nil, nil
}
func (f *fakeLooks) MarkRender(_ context.Context, uid, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	l := f.looks[key(uid, id)]
	l.HasRender = true
	f.looks[key(uid, id)] = l
	return nil
}
func (f *fakeLooks) Delete(_ context.Context, uid, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.looks, key(uid, id))
	return nil
}
func (f *fakeLooks) DeleteAll(_ context.Context, uid string) ([]string, error) { return nil, nil }

type fakeStore struct {
	mu   sync.Mutex
	objs map[string][]byte
}

func (f *fakeStore) Put(_ context.Context, uid, id, kind string, b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.objs[uid+"/"+id+"/"+kind] = b
	return nil
}
func (f *fakeStore) Get(_ context.Context, uid, id, kind string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.objs[uid+"/"+id+"/"+kind]
	if !ok {
		return nil, errors.New("missing")
	}
	return b, nil
}
func (f *fakeStore) DeleteLook(_ context.Context, uid, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objs, uid+"/"+id+"/snapshot")
	delete(f.objs, uid+"/"+id+"/render")
	return nil
}

type fakeImage struct {
	err error
	out []byte
}

func (f *fakeImage) Image(context.Context, string, string, []byte) ([]byte, error) {
	return f.out, f.err
}

func pngBytes() []byte {
	im := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for x := 0; x < 64; x++ {
		for y := 0; y < 64; y++ {
			im.Set(x, y, color.RGBA{uint8(x * 4), uint8(y * 4), 90, 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, im)
	return b.Bytes()
}

type rig struct {
	users  *fakeUsers
	looks  *fakeLooks
	store  *fakeStore
	model  *fakeImage
	svc    IRenderService
	lookID string
}

func newRig(t *testing.T) *rig {
	t.Helper()
	c, _ := catalog.Load()
	r := &rig{users: &fakeUsers{consent: time.Now()}, looks: &fakeLooks{looks: map[string]models.Look{}}, store: &fakeStore{objs: map[string][]byte{}}, model: &fakeImage{out: pngBytes()}}
	ls := NewLookService(r.users, r.looks, r.store, c, time.Hour)
	r.svc = NewRenderService(r.users, r.looks, ls, r.store, r.model, c, "img", 3, 100)
	return r
}

func (r *rig) addLook(t *testing.T, uid string) string {
	t.Helper()
	id, _ := r.looks.Create(context.Background(), uid, models.Look{StyleID: "fade", Analysis: "{}", ExpiresAt: time.Now().Add(time.Hour)})
	time.Sleep(2 * time.Microsecond)
	return id
}

func TestRenderFourthIsRefused(t *testing.T) {
	r := newRig(t)
	for i := 0; i < 3; i++ {
		id := r.addLook(t, "u1")
		left, err := r.svc.Render(context.Background(), "u1", id, jpeg)
		if err != nil || left != int64(2-i) {
			t.Fatalf("render %d: left=%d err=%v", i, left, err)
		}
	}
	id := r.addLook(t, "u1")
	_, err := r.svc.Render(context.Background(), "u1", id, jpeg)
	if code(err) != apperr.CodeRenderCap {
		t.Fatalf("fourth render code = %d", code(err))
	}
}

func TestRenderFailureGivesCounterBack(t *testing.T) {
	r := newRig(t)
	r.model.err = errors.New("refused")
	id := r.addLook(t, "u1")
	_, err := r.svc.Render(context.Background(), "u1", id, jpeg)
	if code(err) != apperr.CodeRenderFailed || r.users.renders != 0 {
		t.Fatalf("code=%d renders=%d", code(err), r.users.renders)
	}
}

func TestRenderStoresRecompressedJPEGUnderCap(t *testing.T) {
	r := newRig(t)
	id := r.addLook(t, "u1")
	if _, err := r.svc.Render(context.Background(), "u1", id, jpeg); err != nil {
		t.Fatal(err)
	}
	b := r.store.objs["u1/"+id+"/render"]
	if len(b) == 0 || b[0] != 0xFF || b[1] != 0xD8 || len(b) > 400<<10 {
		t.Fatalf("stored render invalid, %d bytes", len(b))
	}
	if !r.looks.looks[key("u1", id)].HasRender {
		t.Fatal("hasRender not set")
	}
}

func TestRenderOneRenderPerLook(t *testing.T) {
	r := newRig(t)
	id := r.addLook(t, "u1")
	if _, err := r.svc.Render(context.Background(), "u1", id, jpeg); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Render(context.Background(), "u1", id, jpeg); code(err) != apperr.CodeBadRequest {
		t.Fatalf("second render code = %d", code(err))
	}
}

func TestRenderOtherUsersLookIsNotFound(t *testing.T) {
	r := newRig(t)
	id := r.addLook(t, "alice")
	_, err := r.svc.Render(context.Background(), "mallory", id, jpeg)
	if code(err) != apperr.CodeNotFound || r.users.renders != 0 {
		t.Fatalf("code=%d renders=%d", code(err), r.users.renders)
	}
}

func TestRenderParallelClicksCannotPassTheCap(t *testing.T) {
	r := newRig(t)
	r.users.renders = 2 // one render left
	ids := []string{r.addLook(t, "u1"), r.addLook(t, "u1")}
	var wg sync.WaitGroup
	var okN, capN int
	var mu sync.Mutex
	for _, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := r.svc.Render(context.Background(), "u1", id, jpeg)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				okN++
			} else if code(err) == apperr.CodeRenderCap {
				capN++
			}
		}()
	}
	wg.Wait()
	if okN != 1 || capN != 1 {
		t.Fatalf("ok=%d cap=%d, want 1 and 1", okN, capN)
	}
}

func TestRenderRejectsNonJPEGFrame(t *testing.T) {
	r := newRig(t)
	id := r.addLook(t, "u1")
	_, err := r.svc.Render(context.Background(), "u1", id, []byte("not a jpeg"))
	if code(err) != apperr.CodeBadRequest || r.users.renders != 0 {
		t.Fatalf("code=%d renders=%d", code(err), r.users.renders)
	}
}

func TestRenderDailyCeilingStopsEveryUser(t *testing.T) {
	r := newRig(t)
	svc := r.svc.(*renderService)
	svc.dailyLimit = 2
	day := time.Date(2026, 12, 5, 23, 59, 0, 0, time.UTC)
	svc.now = func() time.Time { return day }
	for _, uid := range []string{"u1", "u2"} {
		r.users.renders = 0 // a different user: the personal count starts again, the day count does not
		if _, err := r.svc.Render(context.Background(), uid, r.addLook(t, uid), jpeg); err != nil {
			t.Fatalf("%s: %v", uid, err)
		}
	}
	r.users.renders = 0
	_, err := r.svc.Render(context.Background(), "u3", r.addLook(t, "u3"), jpeg)
	if code(err) != apperr.CodeDailyCap {
		t.Fatalf("third render of the day code = %d, want %d", code(err), apperr.CodeDailyCap)
	}
	// The next UTC day starts a new count.
	day = day.Add(2 * time.Minute)
	if _, err := r.svc.Render(context.Background(), "u3", r.addLook(t, "u3"), jpeg); err != nil {
		t.Fatalf("next day: %v", err)
	}
}

func TestRenderFailureGivesTheDayCountBack(t *testing.T) {
	r := newRig(t)
	r.model.err = errors.New("refused")
	if _, err := r.svc.Render(context.Background(), "u1", r.addLook(t, "u1"), jpeg); code(err) != apperr.CodeRenderFailed {
		t.Fatalf("code = %d", code(err))
	}
	for day, n := range r.users.days {
		if n != 0 {
			t.Fatalf("day %s count = %d, want 0", day, n)
		}
	}
}
