package store

func catalogUse(r *MemoryRepository) {
	_ = (*MemoryRepository).UpdateSession
	_ = (*MemoryRepository).UpdateSlide
	_ = (*MemoryRepository).SessionExists
	_ = Snapshot.SlideCount
	_ = Snapshot.SessionCount
	_ = SortSlidesByCapture
	_ = SortSessionsByOpen
	_ = SortFramesBySequence
	_ = r
}
