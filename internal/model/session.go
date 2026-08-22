package model

import "time"

type ReviewSession struct {
	ID          string       `json:"id"`
	SlideID     string       `json:"slide_id"`
	Reviewer    string       `json:"reviewer"`
	State       SessionState `json:"state"`
	Frames      []Frame      `json:"frames"`
	Findings    []Finding    `json:"findings"`
	Summary     Summary      `json:"summary"`
	OpenedAt    time.Time    `json:"opened_at"`
	FinalizedAt *time.Time   `json:"finalized_at,omitempty"`
}

type Summary struct {
	FrameCount   int            `json:"frame_count"`
	FindingCount int            `json:"finding_count"`
	MeanQuality  float64        `json:"mean_quality"`
	Categories   map[string]int `json:"categories"`
}

func (s ReviewSession) IsOpen() bool      { return s.State == SessionOpen }
func (s ReviewSession) FrameCount() int   { return len(s.Frames) }
func (s ReviewSession) FindingCount() int { return len(s.Findings) }
func (s ReviewSession) HasFrames() bool   { return len(s.Frames) > 0 }

// AppendFrame applies the timeline sequence and returns any duplicate conflict.
// The caller owns the surrounding repository transaction.
func (s *ReviewSession) AppendFrame(frame Frame) (Frame, error) {
	frame.Sequence = len(s.Frames) + 1
	s.Frames = append(s.Frames, CloneFrame(frame))
	for _, existing := range s.Frames[:len(s.Frames)-1] {
		if existing.ID == frame.ID {
			return Frame{}, ErrConflict
		}
	}
	return frame, nil
}
