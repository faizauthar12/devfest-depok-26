package models

import "time"

// Look is the document users/{uid}/looks/{id}.
type Look struct {
	CreatedAt time.Time `firestore:"createdAt" json:"createdAt"`
	ExpiresAt time.Time `firestore:"expiresAt" json:"expiresAt"`
	Analysis  string    `firestore:"analysis" json:"analysis"`
	ID        string    `firestore:"-" json:"id"`
	StyleID   string    `firestore:"styleId" json:"styleId"`
	HasRender bool      `firestore:"hasRender" json:"hasRender"`
}
