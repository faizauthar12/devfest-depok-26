package utils

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/genai"
)

// ErrNoImage is returned when the image model answered without an image.
var ErrNoImage = errors.New("model returned no image")

// Model calls Gemini and Gemma through Vertex AI with the runtime service account.
type Model struct{ client *genai.Client }

// NewModel opens a Vertex client in the global location.
func NewModel(ctx context.Context, project string) (*Model, error) {
	c, err := genai.NewClient(ctx, &genai.ClientConfig{Backend: genai.BackendVertexAI, Project: project, Location: "global"})
	if err != nil {
		return nil, fmt.Errorf("genai client: %w", err)
	}
	return &Model{client: c}, nil
}

// Text sends one JPEG and a prompt, and returns the visible text.
func (m *Model) Text(ctx context.Context, model, prompt string, jpeg []byte) (string, error) {
	parts := []*genai.Part{{InlineData: &genai.Blob{Data: jpeg, MIMEType: "image/jpeg"}}, {Text: prompt}}
	res, err := m.client.Models.GenerateContent(ctx, model, []*genai.Content{{Role: "user", Parts: parts}},
		&genai.GenerateContentConfig{ResponseMIMEType: "application/json"})
	if err != nil {
		return "", err
	}
	var out string
	for _, c := range res.Candidates {
		if c.Content == nil {
			continue
		}
		for _, p := range c.Content.Parts {
			if !p.Thought {
				out += p.Text
			}
		}
	}
	return out, nil
}

// Image sends one JPEG and an edit prompt, and returns the first image bytes.
func (m *Model) Image(ctx context.Context, model, prompt string, jpeg []byte) ([]byte, error) {
	parts := []*genai.Part{{InlineData: &genai.Blob{Data: jpeg, MIMEType: "image/jpeg"}}, {Text: prompt}}
	res, err := m.client.Models.GenerateContent(ctx, model, []*genai.Content{{Role: "user", Parts: parts}},
		&genai.GenerateContentConfig{ResponseModalities: []string{"IMAGE"}})
	if err != nil {
		return nil, err
	}
	for _, c := range res.Candidates {
		if c.Content == nil {
			continue
		}
		for _, p := range c.Content.Parts {
			if p.InlineData != nil && len(p.InlineData.Data) > 0 {
				return p.InlineData.Data, nil
			}
		}
	}
	return nil, ErrNoImage
}
