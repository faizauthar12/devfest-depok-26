package models

import "time"

// User is the document users/{uid}.
type User struct {
	ConsentAt time.Time `firestore:"consentAt"`
	Renders   int64     `firestore:"renders"`
}
