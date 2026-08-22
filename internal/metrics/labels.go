package metrics

import "strings"

func NormalizeMetricName(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func Merge(left, right map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(left)+len(right))
	for key, value := range left {
		out[key] = value
	}
	for key, value := range right {
		out[key] += value
	}
	return out
}
func Positive(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}
