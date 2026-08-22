package analysis

import "example.com/microscopy-review-service/internal/model"

type QualityWindow struct {
	Start int     `json:"start"`
	End   int     `json:"end"`
	Mean  float64 `json:"mean"`
	Count int     `json:"count"`
}

func Windows(frames []model.Frame, size int) []QualityWindow {
	if size <= 0 || len(frames) == 0 {
		return []QualityWindow{}
	}
	result := make([]QualityWindow, 0)
	for start := 0; start < len(frames); start += size {
		end := start + size
		if end > len(frames) {
			end = len(frames)
		}
		var total float64
		for _, frame := range frames[start:end] {
			total += frame.Quality
		}
		result = append(result, QualityWindow{Start: start + 1, End: end, Mean: total / float64(end-start), Count: end - start})
	}
	return result
}
func Stable(frames []model.Frame, threshold float64) bool {
	if len(frames) < 2 {
		return true
	}
	for _, window := range Windows(frames, 2) {
		if window.Mean < threshold {
			return false
		}
	}
	return true
}
func Trend(frames []model.Frame) string {
	if len(frames) < 2 {
		return "flat"
	}
	first := frames[0].Quality
	last := frames[len(frames)-1].Quality
	if last-first > .05 {
		return "up"
	}
	if first-last > .05 {
		return "down"
	}
	return "flat"
}
func WeightedQuality(frames []model.Frame) float64 {
	var total, weight float64
	for index, frame := range frames {
		w := float64(index + 1)
		total += frame.Quality * w
		weight += w
	}
	if weight == 0 {
		return 0
	}
	return total / weight
}
func QualitySpread(frames []model.Frame) float64 {
	if len(frames) == 0 {
		return 0
	}
	stats := DescribeFrames(frames)
	return stats.Maximum - stats.Minimum
}
