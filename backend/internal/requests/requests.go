package requests

// Measure holds the client side face ratios sent with an analysis.
type Measure struct {
	FaceRatio     float64  `json:"faceRatio"`
	JawRatio      float64  `json:"jawRatio"`
	ForeheadRatio *float64 `json:"foreheadRatio"`
}
