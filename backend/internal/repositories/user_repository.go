package repositories

import (
	"context"
	"errors"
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
	TakeRender(ctx context.Context, uid, day string, limit, dailyLimit int64) (left int64, err error)
	GiveBackRender(ctx context.Context, uid, day string) error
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

func (r *userRepository) dayRef(day string) *firestore.DocumentRef {
	return r.db.Collection("renderDays").Doc(day)
}

// get reads a document into v inside a transaction. A missing document leaves v at its zero value.
func get(tx *firestore.Transaction, ref *firestore.DocumentRef, v any) error {
	snap, err := tx.Get(ref)
	if status.Code(err) == codes.NotFound {
		return nil
	}
	if err != nil {
		return err
	}
	return snap.DataTo(v)
}

// TakeRender counts one render for the user and for the day in one transaction.
// It returns ErrCap at the user's limit and ErrDailyCap at the limit shared by every user.
func (r *userRepository) TakeRender(ctx context.Context, uid, day string, limit, dailyLimit int64) (int64, error) {
	var left int64
	err := r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		var u models.User
		if err := get(tx, r.ref(uid), &u); err != nil {
			return err
		}
		var d models.RenderDay
		if err := get(tx, r.dayRef(day), &d); err != nil {
			return err
		}
		if u.Renders >= limit {
			return ErrCap
		}
		if d.Count >= dailyLimit {
			return ErrDailyCap
		}
		left = limit - u.Renders - 1
		return errors.Join(
			tx.Set(r.ref(uid), map[string]any{"renders": u.Renders + 1}, firestore.MergeAll),
			tx.Set(r.dayRef(day), map[string]any{"count": d.Count + 1}, firestore.MergeAll),
		)
	})
	return left, err
}

// GiveBackRender undoes one TakeRender for the same day. Neither count goes below zero.
// It fails for a user who has no document: nothing was taken, so nothing is given back.
func (r *userRepository) GiveBackRender(ctx context.Context, uid, day string) error {
	return r.db.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		snap, err := tx.Get(r.ref(uid))
		if err != nil {
			return err
		}
		var u models.User
		if err := snap.DataTo(&u); err != nil {
			return err
		}
		var d models.RenderDay
		if err := get(tx, r.dayRef(day), &d); err != nil {
			return err
		}
		return errors.Join(
			tx.Set(r.ref(uid), map[string]any{"renders": max(u.Renders-1, 0)}, firestore.MergeAll),
			tx.Set(r.dayRef(day), map[string]any{"count": max(d.Count-1, 0)}, firestore.MergeAll),
		)
	})
}
