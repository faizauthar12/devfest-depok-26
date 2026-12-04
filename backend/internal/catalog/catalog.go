package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed catalog.json
var raw []byte

type Style struct {
	ID         string               `json:"id"`
	Name       string               `json:"name"`
	Gender     string               `json:"gender"`
	FaceShapes []string             `json:"faceShapes"`
	HairTypes  []string             `json:"hairTypes"`
	Anchors    map[string][]float64 `json:"anchors"`
}

type Catalog struct {
	Styles []Style `json:"styles"`
	byID   map[string]Style
}

// Load parses the embedded catalog once at start-up.
func Load() (*Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	c.byID = make(map[string]Style, len(c.Styles))
	for _, s := range c.Styles {
		c.byID[s.ID] = s
	}
	return &c, nil
}

func (c *Catalog) Get(id string) (Style, bool) {
	s, ok := c.byID[id]
	return s, ok
}

// Filter returns the styles for "men", "women" or "all".
func (c *Catalog) Filter(gender string) []Style {
	if gender == "all" {
		return c.Styles
	}
	var out []Style
	for _, s := range c.Styles {
		if s.Gender == gender {
			out = append(out, s)
		}
	}
	return out
}

// Prompt lists the allowed styles for the model.
func Prompt(styles []Style) string {
	var b strings.Builder
	for _, s := range styles {
		fmt.Fprintf(&b, "- %s (%s): suits %s faces, %s hair\n", s.ID, s.Name, strings.Join(s.FaceShapes, "/"), strings.Join(s.HairTypes, "/"))
	}
	return b.String()
}
