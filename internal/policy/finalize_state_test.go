package policy

import (
	"testing"

	"example.com/microscopy-review-service/internal/model"
)

func TestFinalizedSessionFinalizeDecisionClosed(t *testing.T) {
	session := model.ReviewSession{
		ID:    "s1",
		State: model.SessionFinalized,
		Frames: []model.Frame{{
			ID: "f1", Source: "scope", Quality: 0.8, Sequence: 1,
		}},
	}
	decision := DecideFinalize(session)
	if decision.Allowed || decision.Code != "session_closed" {
		t.Fatalf("finalized session decision = %#v, want session_closed denial", decision)
	}
}
