package services

import (
	"context"
	"testing"
	"time"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
)

func newLooks(t *testing.T, consent bool) (ILookService, *rig) {
	t.Helper()
	r := newRig(t)
	if !consent {
		r.users.consent = time.Time{}
	}
	c, _ := catalog.Load()
	return NewLookService(r.users, r.looks, r.store, c, time.Hour), r
}

func TestSaveNeedsConsent(t *testing.T) {
	s, _ := newLooks(t, false)
	_, err := s.Save(context.Background(), "u1", "fade", "{}", jpeg)
	if code(err) != apperr.CodeConsent {
		t.Fatalf("code = %d", code(err))
	}
	if err := s.Consent(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save(context.Background(), "u1", "fade", "{}", jpeg); err != nil {
		t.Fatalf("after consent: %v", err)
	}
}

func TestSaveRejectsUnknownStyle(t *testing.T) {
	s, _ := newLooks(t, true)
	_, err := s.Save(context.Background(), "u1", "mullet9000", "{}", jpeg)
	if code(err) != apperr.CodeBadRequest {
		t.Fatalf("code = %d", code(err))
	}
}

func TestDeleteRemovesDocumentAndImages(t *testing.T) {
	s, r := newLooks(t, true)
	id, err := s.Save(context.Background(), "u1", "fade", "{}", jpeg)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.store.objs["u1/"+id+"/snapshot"]; !ok {
		t.Fatal("snapshot not stored")
	}
	if err := s.Delete(context.Background(), "u1", id); err != nil {
		t.Fatal(err)
	}
	if len(r.store.objs) != 0 {
		t.Fatalf("objects left: %d", len(r.store.objs))
	}
	if err := s.Delete(context.Background(), "u1", id); code(err) != apperr.CodeNotFound {
		t.Fatalf("repeat delete code = %d", code(err))
	}
}

func TestImageIsOwnerOnlyAndExpiryHides(t *testing.T) {
	s, r := newLooks(t, true)
	id, _ := s.Save(context.Background(), "alice", "fade", "{}", jpeg)
	if _, err := s.Image(context.Background(), "alice", id, "snapshot"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Image(context.Background(), "mallory", id, "snapshot"); code(err) != apperr.CodeNotFound {
		t.Fatalf("other user code = %d", code(err))
	}
	if _, err := s.Image(context.Background(), "alice", id, "../../etc"); code(err) != apperr.CodeBadRequest {
		t.Fatalf("bad kind code = %d", code(err))
	}
	l := r.looks.looks[key("alice", id)]
	l.ExpiresAt = time.Now().Add(-time.Minute)
	r.looks.looks[key("alice", id)] = l
	if _, err := s.Image(context.Background(), "alice", id, "snapshot"); code(err) != apperr.CodeNotFound {
		t.Fatalf("expired look must be hidden, code = %d", code(err))
	}
}
