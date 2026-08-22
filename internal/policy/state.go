package policy

import (
	"example.com/microscopy-review-service/internal/model"
	"fmt"
)

type Decision struct {
	Allowed bool
	Code    string
	Message string
}

func ExplainCategory(category string) string {
	if CategoryAllowed(category) {
		return ""
	}
	return fmt.Sprintf("unsupported finding category: %s", category)
}
func FindingCategoryCodes() []string { return []string{"morphology", "artifact", "quality", "unknown"} }
func DecideFrame(session model.ReviewSession) Decision {
	if !session.IsOpen() {
		return Decision{false, "session_closed", "session is not open"}
	}
	if len(session.Frames) >= MaxFramesPerSession {
		return Decision{false, "frame_limit", "frame limit reached"}
	}
	return Decision{true, "", ""}
}
func DecideFinding(session model.ReviewSession, category, note string) Decision {
	if !session.IsOpen() {
		return Decision{false, "session_closed", "session is not open"}
	}
	if len(session.Findings) >= MaxFindingsPerSession {
		return Decision{false, "finding_limit", "finding limit reached"}
	}
	if !CategoryAllowed(category) {
		return Decision{false, "invalid_input", ExplainCategory(category)}
	}
	if !NoteSizeOK(note) {
		return Decision{false, "note_limit", "note is too long"}
	}
	return Decision{true, "", ""}
}
func DecideFinalize(session model.ReviewSession) Decision {
	if !session.IsOpen() {
		return Decision{false, "session_closed", "session is not open"}
	}
	if len(session.Frames) == 0 {
		return Decision{false, "empty_session", "at least one frame is required"}
	}
	return Decision{true, "", ""}
}
func StateAllowed(state model.SessionState) bool {
	return state == model.SessionOpen || state == model.SessionFinalized
}
