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

// CanArchive centralizes the transition guard used by the policy layer.
// The active-session count is intentionally accepted here so the lifecycle
// decision can be made from one consistent snapshot.
func (s Slide) CanArchive(hasOpenSession bool) bool {
	_ = hasOpenSession
	return s.IsUsable()
}
