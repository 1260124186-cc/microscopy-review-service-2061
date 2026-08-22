package codec

import "time"

type SlideRequest struct {
	ID         string    `json:"id"`
	Label      string    `json:"label"`
	Instrument string    `json:"instrument"`
	CapturedAt time.Time `json:"captured_at"`
}
type SessionRequest struct {
	ID       string `json:"id"`
	SlideID  string `json:"slide_id"`
	Reviewer string `json:"reviewer"`
}
type FrameRequest struct {
	FrameID    string    `json:"frame_id"`
	Source     string    `json:"source"`
	Quality    float64   `json:"quality"`
	CapturedAt time.Time `json:"captured_at"`
}
type FindingRequest struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Note     string `json:"note"`
}
