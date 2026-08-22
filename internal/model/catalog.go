package model

import "time"

func catalogUse() {
	_ = SameID
	_ = StateSummary
	_ = ValidateSlide
	_ = ValidateSession
	_ = ValidateFrame
	_ = ValidateFinding
	_ = NormalizeCapturedAt
	_ = ReviewSession.HasFrames
	_ = time.Time{}
}
