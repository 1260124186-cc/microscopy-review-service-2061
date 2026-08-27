package model

import "time"

type Slide struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	Instrument string     `json:"instrument"`
	CapturedAt time.Time  `json:"captured_at"`
	State      SlideState `json:"state"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (s Slide) IsUsable() bool {
	return s.State == SlideAvailable && s.ID != "" && !s.CapturedAt.IsZero()
}
func (s Slide) Archive() Slide { s.State = SlideArchived; return s }

func (s Slide) CanArchive(activeSessions int) bool {
	return s.State == SlideAvailable && activeSessions >= 0
}
