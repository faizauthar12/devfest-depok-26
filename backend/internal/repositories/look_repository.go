package repositories

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"devfest26/internal/models"
)

// ILookRepository scopes every call by uid. A look id alone never reaches the database.
type ILookRepository interface {
	Create(ctx context.Context, uid string, l models.Look) (string, error)
	Get(ctx context.Context, uid, id string, now time.Time) (models.Look, error)
	List(ctx context.Context, uid string, now time.Time) ([]models.Look, error)
	MarkRender(ctx context.Context, uid, id string) error
	Delete(ctx context.Context, uid, id string) error
	DeleteAll(ctx context.Context, uid string) ([]string, error)
}

type lookRepository struct{ db *firestore.Client }

func NewLookRepository(db *firestore.Client) ILookRepository { return &lookRepository{db: db} }

func (r *lookRepository) col(uid string) *firestore.CollectionRef {
	return r.db.Collection("users").Doc(uid).Collection("looks")
}

func (r *lookRepository) Create(ctx context.Context, uid string, l models.Look) (string, error) {
	ref := r.col(uid).NewDoc()
	if _, err := ref.Set(ctx, l); err != nil {
		return "", fmt.Errorf("create look: %w", err)
	}
	return ref.ID, nil
}

// Get hides an expired look: the TTL delete runs late.
func (r *lookRepository) Get(ctx context.Context, uid, id string, now time.Time) (models.Look, error) {
	var l models.Look
	snap, err := r.col(uid).Doc(id).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return l, ErrNotFound
	}
	if err != nil {
		return l, fmt.Errorf("get look: %w", err)
	}
	if err := snap.DataTo(&l); err != nil {
		return l, err
	}
	if !l.ExpiresAt.After(now) {
		return l, ErrNotFound
	}
	l.ID = snap.Ref.ID
	return l, nil
}

func (r *lookRepository) List(ctx context.Context, uid string, now time.Time) ([]models.Look, error) {
	it := r.col(uid).OrderBy("createdAt", firestore.Desc).Limit(50).Documents(ctx)
	defer it.Stop()
	out := []models.Look{}
	for {
		snap, err := it.Next()
		if err == iterator.Done {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("list looks: %w", err)
		}
		var l models.Look
		if err := snap.DataTo(&l); err != nil {
			return nil, err
		}
		if !l.ExpiresAt.After(now) {
			continue
		}
		l.ID = snap.Ref.ID
		out = append(out, l)
	}
}

func (r *lookRepository) MarkRender(ctx context.Context, uid, id string) error {
	_, err := r.col(uid).Doc(id).Update(ctx, []firestore.Update{{Path: "hasRender", Value: true}})
	return err
}

func (r *lookRepository) Delete(ctx context.Context, uid, id string) error {
	_, err := r.col(uid).Doc(id).Delete(ctx)
	return err
}

// DeleteAll returns the ids it removed, so the caller can remove their images.
func (r *lookRepository) DeleteAll(ctx context.Context, uid string) ([]string, error) {
	it := r.col(uid).Documents(ctx)
	defer it.Stop()
	var ids []string
	for {
		snap, err := it.Next()
		if err == iterator.Done {
			return ids, nil
		}
		if err != nil {
			return nil, fmt.Errorf("list for delete: %w", err)
		}
		if _, err := snap.Ref.Delete(ctx); err != nil {
			return ids, err
		}
		ids = append(ids, snap.Ref.ID)
	}
}
