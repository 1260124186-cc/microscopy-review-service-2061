package audit

import "strings"

func Filter(events []Event, kind string) []Event {
	result := make([]Event, 0, len(events))
	for _, event := range events {
		if kind == "" || event.Kind == kind {
			result = append(result, event)
		}
	}
	return result
}
func Describe(event Event) string {
	detail := strings.TrimSpace(event.Detail)
	if detail == "" {
		return event.Kind + "/" + event.EntityID
	}
	return event.Kind + "/" + event.EntityID + ":" + detail
}
func Kinds(events []Event) map[string]int {
	result := map[string]int{}
	for _, event := range events {
		result[event.Kind]++
	}
	return result
}
