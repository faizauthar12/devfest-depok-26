package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
	"devfest26/internal/requests"
	"devfest26/internal/responses"
	"devfest26/internal/utils"
)

// TextModel is the model call the analysis needs.
type TextModel interface {
	Text(ctx context.Context, model, prompt string, jpeg []byte) (string, error)
}

type IAnalyzeService interface {
	Analyze(ctx context.Context, uid, gender string, jpeg []byte, m requests.Measure) (*responses.Analysis, error)
}

type analyzeService struct {
	model    TextModel
	catalog  *catalog.Catalog
	limiter  *Limiter
	primary  string
	fallback string
	backoff  time.Duration
}

func NewAnalyzeService(model TextModel, c *catalog.Catalog, l *Limiter, primary, fallback string) IAnalyzeService {
	return &analyzeService{model: model, catalog: c, limiter: l, primary: primary, fallback: fallback, backoff: 2 * time.Second}
}

var (
	faceShapes = set("oval", "round", "square", "heart", "oblong", "diamond")
	hairTypes  = set("straight", "wavy", "curly", "coily")
	textures   = set("fine", "medium", "coarse")
	densities  = set("thin", "medium", "thick")
)

func set(v ...string) map[string]bool {
	m := make(map[string]bool, len(v))
	for _, s := range v {
		m[s] = true
	}
	return m
}

func (s *analyzeService) Analyze(ctx context.Context, uid, gender string, jpeg []byte, m requests.Measure) (*responses.Analysis, error) {
	if gender != "men" && gender != "women" && gender != "all" {
		return nil, apperr.NewError(apperr.CodeBadRequest, "filter must be men, women or all", nil)
	}
	if !utils.IsJPEG(jpeg) {
		return nil, apperr.NewError(apperr.CodeBadRequest, "image must be a JPEG", nil)
	}
	if !validRatio(m.FaceRatio) || !validRatio(m.JawRatio) || (m.ForeheadRatio != nil && !validRatio(*m.ForeheadRatio)) {
		return nil, apperr.NewError(apperr.CodeBadRequest, "measurement out of range", nil)
	}
	if !s.limiter.Allow(uid) {
		return nil, apperr.NewError(apperr.CodeTooSoon, "Please wait a moment", nil)
	}
	allowed := s.catalog.Filter(gender)
	prompt := buildPrompt(allowed, m)
	// Try the primary model, then one retry, then the fallback once.
	for _, model := range []string{s.primary, s.primary, s.fallback} {
		out, err := s.model.Text(ctx, model, prompt, jpeg)
		if err != nil {
			slog.Warn("analyze model call failed", "model", model, "err", err)
			if ctx.Err() != nil {
				return nil, apperr.NewError(apperr.CodeModelFailed, "Could not analyse, try again", ctx.Err())
			}
			sleep(ctx, s.backoff)
			continue
		}
		if a, ok := parse(out, allowed); ok {
			return a, nil
		}
		slog.Warn("analyze model answer rejected", "model", model)
	}
	return nil, apperr.NewError(apperr.CodeModelFailed, "Could not analyse, try again", errors.New("no valid answer"))
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

func validRatio(v float64) bool { return v > 0.2 && v < 2.0 }

func buildPrompt(allowed []catalog.Style, m requests.Measure) string {
	fh := "unknown"
	if m.ForeheadRatio != nil {
		fh = strings.TrimRight(strings.TrimRight(formatFloat(*m.ForeheadRatio), "0"), ".")
	}
	return "Describe only visible hair and face. Never state gender, age or ethnicity. " +
		"Measured ratios: width/height " + formatFloat(m.FaceRatio) + ", jaw/cheek " + formatFloat(m.JawRatio) + ", forehead/face " + fh + ". " +
		"Pick up to 3 styles that suit this face, best first, only from this list:\n" + catalog.Prompt(allowed) +
		`Reply with JSON only, exactly this shape: {"faceShape":"oval|round|square|heart|oblong|diamond","hairType":"straight|wavy|curly|coily","hairTexture":"fine|medium|coarse","hairDensity":"thin|medium|thick","picks":[{"styleId":"<id>","reason":"<one sentence>"}]}`
}

func formatFloat(f float64) string {
	b, _ := json.Marshal(float64(int(f*100+0.5)) / 100)
	return string(b)
}

// parse trusts nothing: enums are checked and unknown style ids are dropped.
func parse(text string, allowed []catalog.Style) (*responses.Analysis, bool) {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimSuffix(strings.TrimPrefix(text, "```"), "```")
	var a responses.Analysis
	if err := json.Unmarshal([]byte(strings.TrimSpace(text)), &a); err != nil {
		return nil, false
	}
	if !faceShapes[a.FaceShape] || !hairTypes[a.HairType] || !textures[a.HairTexture] || !densities[a.HairDensity] {
		return nil, false
	}
	ok := make(map[string]bool, len(allowed))
	for _, s := range allowed {
		ok[s.ID] = true
	}
	seen := map[string]bool{}
	var picks []responses.Pick
	for _, p := range a.Picks {
		if !ok[p.StyleID] || seen[p.StyleID] {
			continue
		}
		seen[p.StyleID] = true
		if r := []rune(p.Reason); len(r) > 200 {
			p.Reason = string(r[:200])
		}
		picks = append(picks, p)
		if len(picks) == 3 {
			break
		}
	}
	if len(picks) == 0 {
		return nil, false
	}
	a.Picks = picks
	return &a, true
}
