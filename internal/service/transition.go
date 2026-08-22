package service

import (
	"example.com/microscopy-review-service/internal/model"
	"fmt"
)

type Transition struct {
	From   model.SessionState
	To     model.SessionState
	Reason string
}

func AllowedTransition(from, to model.SessionState) bool {
	return from == model.SessionOpen && to == model.SessionFinalized
}
func TransitionMessage(change Transition) string {
	if !AllowedTransition(change.From, change.To) {
		return fmt.Sprintf("transition %s -> %s is not allowed", change.From, change.To)
	}
	return change.Reason
}
func CanAppend(session model.ReviewSession) bool { return session.State == model.SessionOpen }
func CanRecord(session model.ReviewSession) bool { return session.State == model.SessionOpen }
