package service

import "example.com/microscopy-review-service/internal/model"

func QualityBand(value float64) string {
	switch {
	case value >= .9:
		return "excellent"
	case value >= .7:
		return "usable"
	case value >= .4:
		return "review"
	default:
		return "poor"
	}
}
func QualityDistribution(frames []model.Frame) map[string]int {
	result := map[string]int{"excellent": 0, "usable": 0, "review": 0, "poor": 0}
	for _, frame := range frames {
		result[QualityBand(frame.Quality)]++
	}
	return result
}
func AverageQuality(frames []model.Frame) float64 {
	if len(frames) == 0 {
		return 0
	}
	var total float64
	for _, frame := range frames {
		total += frame.Quality
	}
	return total / float64(len(frames))
}
