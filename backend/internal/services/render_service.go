package services

import (
	"context"
	"errors"
	"log/slog"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
	"devfest26/internal/repositories"
	"devfest26/internal/utils"
)

// ImageModel is the image edit call.
type ImageModel interface {
	Image(ctx context.Context, model, prompt string, jpeg []byte) ([]byte, error)
}

type IRenderService interface {
	Render(ctx context.Context, uid, id string, frame []byte) (rendersLeft int64, err error)
}

type renderService struct {
	userRepository repositories.IUserRepository
	lookRepository repositories.ILookRepository
	looks          ILookService
	store          ImageStore
	model          ImageModel
	catalog        *catalog.Catalog
	imageModel     string
	limit          int64
	maxBytes       int
}

func NewRenderService(userRepository repositories.IUserRepository, lookRepository repositories.ILookRepository, looks ILookService, store ImageStore, model ImageModel, c *catalog.Catalog, imageModel string, limit int64) IRenderService {
	return &renderService{userRepository: userRepository, lookRepository: lookRepository, looks: looks, store: store, model: model, catalog: c, imageModel: imageModel, limit: limit, maxBytes: 400 << 10}
}

// Render takes the counter first so parallel clicks cannot pass the cap, and gives it back on failure.
func (s *renderService) Render(ctx context.Context, uid, id string, frame []byte) (int64, error) {
	if !utils.IsJPEG(frame) {
		return 0, apperr.NewError(apperr.CodeBadRequest, "frame must be a JPEG", nil)
	}
	look, err := s.looks.Look(ctx, uid, id)
	if err != nil {
		return 0, err
	}
	if look.HasRender {
		return 0, apperr.NewError(apperr.CodeBadRequest, "this look already has a render", nil)
	}
	style, ok := s.catalog.Get(look.StyleID)
	if !ok {
		return 0, apperr.NewError(apperr.CodeBadRequest, "unknown style", nil)
	}
	left, err := s.userRepository.TakeRender(ctx, uid, s.limit)
	if errors.Is(err, repositories.ErrCap) {
		return 0, apperr.NewError(apperr.CodeRenderCap, "Live preview only", err)
	}
	if err != nil {
		return 0, apperr.NewError(apperr.CodeInternal, "Something Went Wrong", err)
	}
	if err := s.generate(ctx, uid, id, style, frame); err != nil {
		if gerr := s.userRepository.GiveBackRender(context.WithoutCancel(ctx), uid); gerr != nil {
			slog.Error("give back render failed", "uid", uid, "err", gerr)
		}
		slog.Warn("render failed", "uid", uid, "err", err)
		return 0, apperr.NewError(apperr.CodeRenderFailed, "Render failed, live preview still works", err)
	}
	return left, nil
}

func (s *renderService) generate(ctx context.Context, uid, id string, style catalog.Style, frame []byte) error {
	// The identity lines come first: the model must change the hair and nothing else.
	prompt := "Edit this photo of a real person. Change only their hair, to " + style.Description + ". " +
		"Keep exactly the same person: same face, skin tone, expression, age, clothing, pose, lighting, camera angle and background. " +
		"Keep the hair colour unless the style needs otherwise. Blend the hairline into the forehead and ears the way a real haircut does. " +
		"The result must look like an unedited photograph, with natural strands, volume and shadows, not an illustration. Return one photo."
	raw, err := s.model.Image(ctx, s.imageModel, prompt, frame)
	if err != nil {
		return err
	}
	jpg, err := utils.Recompress(raw, s.maxBytes)
	if err != nil {
		return err
	}
	if err := s.store.Put(ctx, uid, id, "render", jpg); err != nil {
		return err
	}
	if err := s.lookRepository.MarkRender(ctx, uid, id); err != nil {
		return err
	}
	return nil
}
