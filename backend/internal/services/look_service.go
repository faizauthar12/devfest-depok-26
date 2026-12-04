package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
	"devfest26/internal/models"
	"devfest26/internal/repositories"
)

// ImageStore is the bucket access the looks need.
type ImageStore interface {
	Put(ctx context.Context, uid, id, kind string, jpeg []byte) error
	Get(ctx context.Context, uid, id, kind string) ([]byte, error)
	DeleteLook(ctx context.Context, uid, id string) error
}

type ILookService interface {
	Consent(ctx context.Context, uid string) error
	Save(ctx context.Context, uid, styleID, analysis string, snapshot []byte) (string, error)
	List(ctx context.Context, uid string) ([]models.Look, error)
	Image(ctx context.Context, uid, id, kind string) ([]byte, error)
	Delete(ctx context.Context, uid, id string) error
	DeleteAll(ctx context.Context, uid string) error
	Look(ctx context.Context, uid, id string) (models.Look, error)
}

type lookService struct {
	userRepository repositories.IUserRepository
	lookRepository repositories.ILookRepository
	store          ImageStore
	catalog        *catalog.Catalog
	retention      time.Duration
	now            func() time.Time
}

func NewLookService(userRepository repositories.IUserRepository, lookRepository repositories.ILookRepository, store ImageStore, c *catalog.Catalog, retention time.Duration) ILookService {
	return &lookService{userRepository: userRepository, lookRepository: lookRepository, store: store, catalog: c, retention: retention, now: time.Now}
}

func (s *lookService) Consent(ctx context.Context, uid string) error {
	if err := s.userRepository.SetConsent(ctx, uid, s.now()); err != nil {
		return apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	return nil
}

func (s *lookService) requireConsent(ctx context.Context, uid string) error {
	u, err := s.userRepository.Get(ctx, uid)
	if err != nil {
		return apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	if u.ConsentAt.IsZero() {
		return apperr.NewError(apperr.CodeConsent, "Consent is required", nil)
	}
	return nil
}

func (s *lookService) Save(ctx context.Context, uid, styleID, analysis string, snapshot []byte) (string, error) {
	if err := s.requireConsent(ctx, uid); err != nil {
		return "", err
	}
	if _, ok := s.catalog.Get(styleID); !ok {
		return "", apperr.NewError(apperr.CodeBadRequest, "unknown style", nil)
	}
	if len(analysis) == 0 || len(analysis) > 4000 {
		return "", apperr.NewError(apperr.CodeBadRequest, "analysis is missing or too long", nil)
	}
	now := s.now()
	id, err := s.lookRepository.Create(ctx, uid, models.Look{StyleID: styleID, Analysis: analysis, CreatedAt: now, ExpiresAt: now.Add(s.retention)})
	if err != nil {
		return "", apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	if err := s.store.Put(ctx, uid, id, "snapshot", snapshot); err != nil {
		// Roll the document back so no look exists without its image.
		if derr := s.lookRepository.Delete(ctx, uid, id); derr != nil {
			slog.Error("rollback look failed", "uid", uid, "look", id, "err", derr)
		}
		return "", apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	return id, nil
}

func (s *lookService) List(ctx context.Context, uid string) ([]models.Look, error) {
	l, err := s.lookRepository.List(ctx, uid, s.now())
	if err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	return l, nil
}

func (s *lookService) Look(ctx context.Context, uid, id string) (models.Look, error) {
	l, err := s.lookRepository.Get(ctx, uid, id, s.now())
	if errors.Is(err, repositories.ErrNotFound) {
		return l, apperr.NewError(apperr.CodeNotFound, "Look not found", nil)
	}
	if err != nil {
		return l, apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	return l, nil
}

func (s *lookService) Image(ctx context.Context, uid, id, kind string) ([]byte, error) {
	if kind != "snapshot" && kind != "render" {
		return nil, apperr.NewError(apperr.CodeBadRequest, "kind must be snapshot or render", nil)
	}
	if _, err := s.Look(ctx, uid, id); err != nil {
		return nil, err
	}
	b, err := s.store.Get(ctx, uid, id, kind)
	if err != nil {
		return nil, apperr.NewError(apperr.CodeNotFound, "Image not found", err)
	}
	return b, nil
}

// Delete answers 404 on a repeat and the caller treats that as done.
func (s *lookService) Delete(ctx context.Context, uid, id string) error {
	if _, err := s.Look(ctx, uid, id); err != nil {
		return err
	}
	if err := s.store.DeleteLook(ctx, uid, id); err != nil {
		return apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	if err := s.lookRepository.Delete(ctx, uid, id); err != nil {
		return apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	return nil
}

// DeleteAll is safe to repeat: with nothing left it succeeds.
func (s *lookService) DeleteAll(ctx context.Context, uid string) error {
	ids, err := s.lookRepository.DeleteAll(ctx, uid)
	if err != nil {
		return apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	for _, id := range ids {
		if err := s.store.DeleteLook(ctx, uid, id); err != nil {
			return apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
		}
	}
	return nil
}
