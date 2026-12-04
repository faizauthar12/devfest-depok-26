package responses

// Pick is one ranked style.
type Pick struct {
	StyleID string `json:"styleId"`
	Reason  string `json:"reason"`
}

// Analysis is the validated model answer.
type Analysis struct {
	FaceShape   string `json:"faceShape"`
	HairType    string `json:"hairType"`
	HairTexture string `json:"hairTexture"`
	HairDensity string `json:"hairDensity"`
	Picks       []Pick `json:"picks"`
}

// ErrorBody is the failure envelope. Success bodies are flat JSON.
type ErrorBody struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}
