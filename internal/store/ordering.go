package store

import (
	"example.com/microscopy-review-service/internal/model"
	"sort"
)

func SortSlidesByCapture(items []model.Slide) []model.Slide {
	sort.SliceStable(items, func(i, j int) bool { return items[i].CapturedAt.Before(items[j].CapturedAt) })
	return items
}
func SortSessionsByOpen(items []model.ReviewSession) []model.ReviewSession {
	sort.SliceStable(items, func(i, j int) bool { return items[i].OpenedAt.Before(items[j].OpenedAt) })
	return items
}
func SortFramesBySequence(items []model.Frame) []model.Frame {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Sequence < items[j].Sequence })
	return items
}
