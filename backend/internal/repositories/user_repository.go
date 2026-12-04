package repositories

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"devfest26/internal/models"
)

type IUserRepository interface {
	Get(ctx context.Context, uid string) (models.User, error)
	SetConsent(ctx context.Context, uid string, at time.Time) error
	// TakeRender adds one render in a transaction and returns ErrCap at the limit.
	TakeRender(ctx context.Context, uid string, limit int64) (left int64, err error)
	// GiveBackRender undoes one TakeRender, never below zero.
	GiveBackRender(ctx context.Context, uid string) error
}

type userRepository struct{ db *firestore.Client }

func NewUserRepository(db *firestore.Client) IUserRepository { return &userRepository{db: db} }

func (r *userRepository) ref(uid string) *firestore.DocumentRef {
	return r.db.Collection("users").Doc(uid)
}

func (r *userRepository) Get(ctx context.Context, uid string) (models.User, error) {
	var u models.User
	snap, err := r.ref(uid).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return u, nil
	}
	if err != nil {
		return u, fmt.Errorf("get user: %w", err)
	}
	return u, snap.DataTo(&u)
}

func (r *userRepository) SetConsent(ctx context.Context, uid string, at time.Time) error {
	_, err := r.ref(uid).Set(ctx, map[string]any{"consentAt": at}, firestore.MergeAll)
	return err
}

func (r *userRepository) TakeRender(ctx context.Context, uid string, limit int64) (int64, error) {
	var left int64
	err := r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		var u models.User
		snap, err := tx.Get(r.ref(uid))
		if err != nil && status.Code(err) != codes.NotFound {
			return err
		}
		if err == nil {
			if err := snap.DataTo(&u); err != nil {
				return err
			}
		}
		if u.Renders >= limit {
			return ErrCap
		}
		left = limit - u.Renders - 1
		return tx.Set(r.ref(uid), map[string]any{"renders": u.Renders + 1}, firestore.MergeAll)
	})
	return left, err
}

func (r *userRepository) GiveBackRender(ctx context.Context, uid string) error {
	return r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		snap, err := tx.Get(r.ref(uid))
		if err != nil {
			return err
		}
		var u models.User
		if err := snap.DataTo(&u); err != nil {
			return err
		}
		if u.Renders <= 0 {
			return nil
		}
		return tx.Set(r.ref(uid), map[string]any{"renders": u.Renders - 1}, firestore.MergeAll)
	})
}
