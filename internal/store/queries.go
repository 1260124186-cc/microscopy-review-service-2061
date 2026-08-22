package store

import "example.com/microscopy-review-service/internal/model"

type SessionQuery struct {
	SlideID  string
	State    model.SessionState
	Reviewer string
}

func (r *MemoryRepository) FindSessions(query SessionQuery) []model.ReviewSession {
	r.readLock()
	defer r.readUnlock()
	result := make([]model.ReviewSession, 0)
	for _, session := range r.sessions {
		if query.SlideID != "" && session.SlideID != query.SlideID {
			continue
		}
		if query.State != "" && session.State != query.State {
			continue
		}
		if query.Reviewer != "" && session.Reviewer != query.Reviewer {
			continue
		}
		result = append(result, model.CloneSession(session))
	}
	return result
}
func (r *MemoryRepository) FindFrames(sessionID string, minimumQuality float64) []model.Frame {
	r.readLock()
	defer r.readUnlock()
	session, ok := r.sessions[sessionID]
	if !ok {
		return []model.Frame{}
	}
	result := make([]model.Frame, 0, len(session.Frames))
	for _, frame := range session.Frames {
		if frame.Quality >= minimumQuality {
			result = append(result, model.CloneFrame(frame))
		}
	}
	return result
}
func (r *MemoryRepository) FindFindings(sessionID, category string) []model.Finding {
	r.readLock()
	defer r.readUnlock()
	session, ok := r.sessions[sessionID]
	if !ok {
		return []model.Finding{}
	}
	result := make([]model.Finding, 0, len(session.Findings))
	for _, finding := range session.Findings {
		if category == "" || finding.Category == category {
			result = append(result, model.CloneFinding(finding))
		}
	}
	return result
}

// HasOpenSession reports whether a slide still owns an unfinished review.
func (r *MemoryRepository) HasOpenSession(slideID string) bool {
	return r.CountOpenSessions(slideID) > 0
}
