package service

import (
	"context"
	"example.com/microscopy-review-service/internal/model"
	"example.com/microscopy-review-service/internal/policy"
	"fmt"
	"strings"
	"time"
)

func (a *Application) AppendFrame(ctx context.Context, sessionID string, frame model.Frame) (model.Frame, error) {
	if err := a.contextOK(ctx); err != nil {
		return model.Frame{}, err
	}
	frame.ID = strings.TrimSpace(frame.ID)
	frame.Source = strings.TrimSpace(frame.Source)
	if !frame.IsUsable() {
		return model.Frame{}, model.ErrInvalid
	}
	if frame.CapturedAt.IsZero() {
		frame.CapturedAt = a.clock.Now()
	} else {
		frame.CapturedAt = frame.CapturedAt.UTC()
	}
	var added model.Frame
	_, err := a.repo.MutateSession(sessionID, func(session *model.ReviewSession) error {
		if decision := policy.DecideFrame(*session); !decision.Allowed {
			return fmt.Errorf("append frame to %s: %v", sessionID, model.ErrClosed)
		}
		frame.Sequence = len(session.Frames) + 1
		for _, existing := range session.Frames {
			if existing.ID == frame.ID {
				return model.ErrConflict
			}
		}
		session.Frames = append(session.Frames, model.CloneFrame(frame))
		added = frame
		return nil
	})
	if err != nil {
		return model.Frame{}, err
	}
	a.record("frame.appended", sessionID, frame.ID)
	return added, nil
}
func (a *Application) FrameAt(ctx context.Context, sessionID string, sequence int) (model.Frame, error) {
	session, err := a.GetSession(ctx, sessionID)
	if err != nil {
		return model.Frame{}, err
	}
	if sequence < 1 || sequence > len(session.Frames) {
		return model.Frame{}, model.ErrNotFound
	}
	return session.Frames[sequence-1], nil
}
func (a *Application) FrameAge(frame model.Frame, now time.Time) time.Duration {
	return now.Sub(frame.CapturedAt)
}
