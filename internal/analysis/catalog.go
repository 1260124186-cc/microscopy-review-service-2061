package analysis

import "example.com/microscopy-review-service/internal/model"

func catalogUse(session model.ReviewSession) {
	_ = BestFrame
	_ = WorstFrame
	_ = CountAbove
	_ = CountBelow
	_ = Stable
	_ = Trend
	_ = WeightedQuality
	_ = QualitySpread
	_ = DigestText
	_ = IsReady
	_ = CompletionPercent
	_ = FrameIDs
	_ = ContainsCategory
	_ = NotesLength
	_ = LatestFinding
	_ = CheckText
	_ = CountFailed
	_ = SessionHealthy
	_ = session
}
