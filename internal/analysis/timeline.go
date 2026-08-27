package analysis

import (
	"example.com/microscopy-review-service/internal/model"
	"sort"
	"time"
)

type TimelineItem struct {
	Sequence int       `json:"sequence"`
	FrameID  string    `json:"frame_id"`
	At       time.Time `json:"at"`
	Quality  float64   `json:"quality"`
}

func Timeline(frames []model.Frame) []TimelineItem {
	result := make([]TimelineItem, 0, len(frames))
	for _, frame := range frames {
		result = append(result, TimelineItem{Sequence: frame.Sequence, FrameID: frame.ID, At: frame.CapturedAt, Quality: frame.Quality})
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].Sequence < result[j].Sequence })
	return result
}
func Continuous(frames []model.Frame) bool {
	if len(frames) == 0 {
		return true
	}
	ordered := Timeline(frames)
	for index, item := range ordered {
		if item.Sequence != index+1 {
			return false
		}
	}
	return true
}
func FirstAt(frames []model.Frame) (time.Time, bool) {
	if len(frames) == 0 {
		return time.Time{}, false
	}
	first := frames[0]
	for _, frame := range frames[1:] {
		if frame.CapturedAt.Before(first.CapturedAt) {
			first = frame
		}
	}
	return first.CapturedAt, true
}
func LastAt(frames []model.Frame) (time.Time, bool) {
	if len(frames) == 0 {
		return time.Time{}, false
	}
	last := frames[0]
	for _, frame := range frames[1:] {
		if frame.CapturedAt.After(last.CapturedAt) {
			last = frame
		}
	}
	return last.CapturedAt, true
}
func Duration(frames []model.Frame) time.Duration {
	first, ok := FirstAt(frames)
	if !ok {
		return 0
	}
	last, _ := LastAt(frames)
	return last.Sub(first)
}
