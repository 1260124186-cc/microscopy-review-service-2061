package service

func catalogUse(a *Application) {
	_ = (*Application).Repository
	_ = (*Application).Metrics
	_ = (*Application).Events
	_ = (*Application).validateSessionState
	_ = (*Application).FindingsByCategory
	_ = (*Application).FrameAt
	_ = (*Application).FrameAge
	_ = QualityDistribution
	_ = AverageQuality
	_ = (*Application).SearchSessions
	_ = (*Application).SearchFindings
	_ = (*Application).QualityFrames
	_ = (*Application).ArchiveSlide
	_ = SessionProgress
	_ = SessionLabel
	_ = TransitionMessage
	_ = CanAppend
	_ = CanRecord
	_ = (*MemoryRepositoryShim).noop
	_ = a
}

type MemoryRepositoryShim struct{}

func (*MemoryRepositoryShim) noop() {}
