package analysis

import (
	"example.com/microscopy-review-service/internal/model"
	"sort"
)

type FrameStats struct {
	Count   int            `json:"count"`
	Minimum float64        `json:"minimum"`
	Maximum float64        `json:"maximum"`
	Mean    float64        `json:"mean"`
	Median  float64        `json:"median"`
	Bands   map[string]int `json:"bands"`
}

func DescribeFrames(frames []model.Frame) FrameStats {
	result := FrameStats{Count: len(frames), Bands: map[string]int{}}
	if len(frames) == 0 {
		return result
	}
	values := make([]float64, 0, len(frames))
	result.Minimum = frames[0].Quality
	result.Maximum = frames[0].Quality
	var total float64
	for _, frame := range frames {
		values = append(values, frame.Quality)
		total += frame.Quality
		if frame.Quality < result.Minimum {
			result.Minimum = frame.Quality
		}
		if frame.Quality > result.Maximum {
			result.Maximum = frame.Quality
		}
		result.Bands[QualityBand(frame.Quality)]++
	}
	sort.Float64s(values)
	result.Mean = total / float64(len(values))
	if len(values)%2 == 0 {
		result.Median = (values[len(values)/2-1] + values[len(values)/2]) / 2
	} else {
		result.Median = values[len(values)/2]
	}
	return result
}
func QualityBand(value float64) string {
	if value >= .9 {
		return "excellent"
	}
	if value >= .7 {
		return "usable"
	}
	if value >= .4 {
		return "review"
	}
	return "poor"
}
func BestFrame(frames []model.Frame) (model.Frame, bool) {
	if len(frames) == 0 {
		return model.Frame{}, false
	}
	best := frames[0]
	for _, frame := range frames[1:] {
		if frame.Quality > best.Quality {
			best = frame
		}
	}
	return best, true
}
func WorstFrame(frames []model.Frame) (model.Frame, bool) {
	if len(frames) == 0 {
		return model.Frame{}, false
	}
	worst := frames[0]
	for _, frame := range frames[1:] {
		if frame.Quality < worst.Quality {
			worst = frame
		}
	}
	return worst, true
}
func CountAbove(frames []model.Frame, threshold float64) int {
	count := 0
	for _, frame := range frames {
		if frame.Quality >= threshold {
			count++
		}
	}
	return count
}
func CountBelow(frames []model.Frame, threshold float64) int {
	count := 0
	for _, frame := range frames {
		if frame.Quality < threshold {
			count++
		}
	}
	return count
}
