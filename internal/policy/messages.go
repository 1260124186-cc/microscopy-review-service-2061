package policy

import "fmt"

type Message struct {
	Code      string `json:"code"`
	Text      string `json:"text"`
	Retryable bool   `json:"retryable"`
}

func Explain(code string) Message {
	switch code {
	case "session_closed":
		return Message{code, "session is already finalized", false}
	case "frame_limit":
		return Message{code, "too many frames for this session", false}
	case "finding_limit":
		return Message{code, "too many findings for this session", false}
	case "empty_session":
		return Message{code, "a session needs at least one frame", true}
	case "note_limit":
		return Message{code, "finding note exceeds the allowed length", false}
	case "finding_category":
		return Message{code, "finding category is not supported", false}
	default:
		return Message{code, fmt.Sprintf("unknown policy code: %s", code), false}
	}
}
func Codes() []string {
	return []string{"session_closed", "frame_limit", "finding_limit", "empty_session", "note_limit", "finding_category"}
}
func Retryable(code string) bool  { return Explain(code).Retryable }
func UserText(code string) string { return Explain(code).Text }
func IsKnown(code string) bool {
	for _, candidate := range Codes() {
		if code == candidate {
			return true
		}
	}
	return false
}
